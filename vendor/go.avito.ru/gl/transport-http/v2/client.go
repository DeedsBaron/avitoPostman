package transport

import (
	"context"
	"crypto/tls"
	"net/http"
	"net/textproto"
)

// HTTPClient implements http.RoundTripper interface.
type HTTPClient struct {
	client  doer
	header  http.Header
	options options
}

type doer interface {
	Do(*http.Request) (*http.Response, error)
}

// New returns HTTP client with circuit breaker by default.
func New(opts ...Option) *HTTPClient {
	o := defaultOptions()

	for _, opt := range opts {
		opt.ApplyOption(&o)
	}

	return newClient(o)
}

func newClient(o options) *HTTPClient {
	var transport http.RoundTripper = &http.Transport{
		DialContext:         newDialer(&o),
		MaxIdleConns:        o.maxIdleConnections,
		MaxIdleConnsPerHost: o.maxIdleConnections,
		IdleConnTimeout:     o.keepAliveTimeout,
		TLSHandshakeTimeout: o.tlsHandshakeTimeout,
		TLSClientConfig:     newTLSConfig(&o),
		Proxy:               http.ProxyFromEnvironment,
	}

	for _, mw := range o.mw {
		transport = mw(transport)
	}

	var client doer = &http.Client{
		Timeout:   o.timeout,
		Transport: transport,
	}

	if o.breakerEnabled {
		breakerObserverInst := breakerObserver(&breakerNoopObserver{})
		if o.metrics != nil {
			breakerObserverInst = newBreakerMetricsObserver(o.destination, o.metrics)
		}
		client = newBreaker(&o, client, breakerObserverInst)
	}

	return &HTTPClient{
		client: client,
		header: http.Header{
			textproto.CanonicalMIMEHeaderKey(headerUserAgent): []string{o.appName},
			textproto.CanonicalMIMEHeaderKey(headerXSource):   []string{o.appName},
		},
		options: o,
	}
}

// CreateTransport creates a new instance.
// Transport should be reused across multiple requests
func (c *HTTPClient) CreateTransport(methodName string, _ interface{}) http.RoundTripper {
	var opts = c.options
	if opts.destination != "" && methodName != "" {
		opts.destinationMethod = methodName

		if opts.methodOptionsFromEnv {
			enrichMethodOptionsFromEnv(opts.destination, methodName, &opts)
		}

		if methodOptions, ok := opts.customMethodOptions[methodName]; ok {
			for _, o := range methodOptions {
				o.ApplyMethodOption(&opts)
			}
		}
	}
	// nfr would be depended on generated code
	return newClient(opts)
}

// Do performs HTTP request.
func (c *HTTPClient) Do(ctx context.Context, request *http.Request) (*http.Response, error) {
	return c.RoundTrip(request.WithContext(ctx))
}

// RoundTrip performs HTTP request.
func (c *HTTPClient) RoundTrip(request *http.Request) (*http.Response, error) {
	for k, v := range c.header {
		if _, ok := request.Header[k]; !ok {
			request.Header[k] = v
		}
	}

	return c.client.Do(request)
}

func newTLSConfig(o *options) *tls.Config {
	if o.tlsCertificate == nil {
		return nil
	}

	return &tls.Config{
		Certificates: []tls.Certificate{*o.tlsCertificate},
	}
}
