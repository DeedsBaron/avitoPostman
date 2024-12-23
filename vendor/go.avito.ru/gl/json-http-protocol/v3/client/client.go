package client

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"io/ioutil"
	"net/http"
	"net/url"
	"os"
	"reflect"
	"strconv"
	"strings"
	"sync"
	"time"

	jsondto "go.avito.ru/gl/json-dto/v2"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

type Client struct {
	options
	mu          sync.RWMutex
	methods     map[string]func(context.Context, interface{}) (interface{}, error)
	destination string
}

type options struct {
	transportCreator TransportCreator
	transport        http.RoundTripper
	metrics          Metrics
	jsonDecoder      JsonDecoder
	url              string
}

type Option func(*options)

// New creates a protocol client to particular destination service.
func New(destination string, opts ...Option) *Client {
	env := fmt.Sprintf(envServiceURL, strings.ToUpper(strings.Replace(destination, "-", "_", -1)))

	o := options{
		url:         os.Getenv(env),
		transport:   http.DefaultTransport,
		jsonDecoder: defaultDecoder,
	}

	for _, opt := range opts {
		opt(&o)
	}

	return &Client{
		options:     o,
		methods:     map[string]func(context.Context, interface{}) (interface{}, error){},
		destination: destination,
	}
}

// Do perform service method. Backward compatible
func (c *Client) Do(ctx context.Context, name string, in, outNil, errNil interface{}) (interface{}, error) {
	c.mu.RLock()
	method, ok := c.methods[name]
	c.mu.RUnlock()

	if !ok {
		method = c.Method(name, false, outNil, errNil, nil)
		c.mu.Lock()
		c.methods[name] = method
		c.mu.Unlock()
	}

	return method(ctx, in)
}

func (c *Client) Method(
	name string,
	idem bool,
	outNil interface{},
	errNil interface{},
	nfr interface{},
) func(context.Context, interface{}) (interface{}, error) {
	uri, err := methodURI(c.url, name)
	if err != nil {
		return func(context.Context, interface{}) (interface{}, error) {
			return nil, fmt.Errorf("protocol: %q destination URL: %w", c.destination, err)
		}
	}

	transport := c.transport
	if c.transportCreator != nil {
		transport = c.transportCreator.CreateTransport(name, nfr)
	}

	outType := reflect.TypeOf(outNil).Elem()
	errType := reflect.TypeOf(errNil)
	if errType != nil {
		errType = errType.Elem()
	}

	retryNeededFn := func(*http.Response, error) bool { return false }
	if idem {
		retryNeededFn = func(res *http.Response, err error) bool {
			if err == nil {
				// 500, 502, 503
				if res.StatusCode == http.StatusInternalServerError ||
					res.StatusCode == http.StatusServiceUnavailable ||
					res.StatusCode == http.StatusBadGateway {
					return true
				}
			} else if !errors.Is(err, context.Canceled) && !errors.Is(err, context.DeadlineExceeded) {
				return true
			}

			return false
		}
	}

	metricsStartedFn := func() time.Time { return time.Time{} }
	metricsDurationFn := func(time.Time, error) {}
	metricsRetryFn := func() {}

	if c.metrics != nil {
		slugDestination := slug(c.destination)
		slugName := slug(name)

		metricsStartedFn = func() time.Time { return time.Now() }

		keyOk := fmt.Sprintf(metricsKey, slugDestination, slugName, metricsOk)
		keyInvalid := fmt.Sprintf(metricsKey, slugDestination, slugName, metricsInvalid)
		keyError := fmt.Sprintf(metricsKey, slugDestination, slugName, metricsError)
		keyCanceled := fmt.Sprintf(metricsKey, slugDestination, slugName, metricsCanceled)

		metricsDurationFn = func(started time.Time, err error) {
			key := keyOk
			if err != nil {
				switch err.(type) {
				case *rpcprotocol.ValidationError:
					key = keyInvalid
				default:
					if errors.Is(err, context.Canceled) {
						key = keyCanceled
					} else {
						key = keyError
					}
				}
			}
			c.metrics.Duration(key, time.Since(started))
		}

		if idem {
			keyRetry := fmt.Sprintf(metricsKey, slugDestination, slugName, metricsRetry)
			metricsRetryFn = func() {
				c.metrics.Count(keyRetry, 1)
			}
		}
	}

	m := method{
		transport:         transport,
		methodURI:         uri,
		outType:           outType,
		errType:           errType,
		jsonDecoder:       c.jsonDecoder,
		retryNeededFn:     retryNeededFn,
		metricsStartedFn:  metricsStartedFn,
		metricsDurationFn: metricsDurationFn,
		metricsRetryFn:    metricsRetryFn,
	}

	return m.do
}

type method struct {
	transport         http.RoundTripper
	methodURI         *url.URL
	outType           reflect.Type
	errType           reflect.Type
	jsonDecoder       JsonDecoder
	retryNeededFn     func(*http.Response, error) bool
	metricsStartedFn  func() time.Time
	metricsDurationFn func(time.Time, error)
	metricsRetryFn    func()
}

func (m *method) do(ctx context.Context, in interface{}) (interface{}, error) {
	payload, err := jsondto.EncodeDTO(in)
	if err != nil {
		return nil, fmt.Errorf("protocol: encode input DTO: %w", err)
	}

	started := m.metricsStartedFn()
	res, err := m.transport.RoundTrip(m.createRequest(ctx, payload))
	if m.retryNeededFn(res, err) {
		res, err = m.transport.RoundTrip(m.createRequest(ctx, payload))
		m.metricsRetryFn()
	}
	if err != nil {
		m.metricsDurationFn(started, err)
		return nil, fmt.Errorf("protocol: %w", err)
	}

	out, err := m.response(res, m.outType, m.errType)
	m.metricsDurationFn(started, err)

	_ = res.Body.Close()

	return out, err
}

func (m *method) createRequest(ctx context.Context, payload []byte) *http.Request {
	return (&http.Request{
		Method: http.MethodPost,
		URL:    m.methodURI,
		Header: map[string][]string{
			headerContentType:   {typeJSON},
			headerRPCVer:        {versionOne},
			headerContentLength: {strconv.Itoa(len(payload))},
		},
		Body:          payloadReader(payload),
		Host:          m.methodURI.Host,
		ContentLength: int64(len(payload)),
		GetBody: func() (io.ReadCloser, error) {
			return payloadReader(payload), nil
		},
	}).WithContext(ctx)
}

func payloadReader(payload []byte) io.ReadCloser {
	return ioutil.NopCloser(bytes.NewReader(payload))
}

func methodURI(location, method string) (*url.URL, error) {
	const slash = "/"

	if len(location) == 0 {
		return nil, errors.New("URL is empty")
	}

	if len(method) == 0 {
		return nil, fmt.Errorf("RPC method name is empty: %q", method)
	}

	uri, err := url.Parse(location)
	if err != nil {
		return nil, fmt.Errorf("RPC method's wrong URL %q: %w", uri, err)
	}

	if !strings.HasSuffix(uri.Path, slash) {
		uri.Path += slash
	}

	// legacy rest like path (/v1/ugly/path) - use it as is
	if strings.HasPrefix(method, slash) {
		uri.Path += method[1:]
	} else {
		uri.Path += method
		// buggy codegen could leave "/" at the end
		if !strings.HasSuffix(uri.Path, slash) {
			uri.Path += slash
		}
	}

	return uri, nil
}

var slugReplacer = strings.NewReplacer(
	":", metricsEmpty,
	".", metricsEmpty,
	" ", metricsEmpty,
	"\t", metricsEmpty,
)

func slug(rpc string) string {
	if rpc == "" {
		return metricsEmpty
	}
	return slugReplacer.Replace(rpc)
}
