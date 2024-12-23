package server

import (
	"context"
	"errors"
	"fmt"
	"io/ioutil"
	"net/http"
	"reflect"
	"strings"
	"time"

	jsondto "go.avito.ru/gl/json-dto/v2"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

type options struct {
	mux              Mux
	observer         Observer
	metrics          Metrics
	sourceIDRequired bool
	afterCallbacks   []func(string) func(time.Duration, error)
	errorCallbacks   []func(ctx context.Context, arg ...interface{})
}

type Server struct {
	options
}

func New(opts ...Option) *Server {
	o := options{
		mux:              http.DefaultServeMux,
		observer:         nil,
		metrics:          nil,
		sourceIDRequired: true,
	}

	for _, opt := range opts {
		opt(&o)
	}

	return &Server{options: o}
}

func (s *Server) Register(
	name string,
	inNil interface{},
	outNil interface{},
	errNil error,
	method func(ctx context.Context, in, out interface{}) error,
) {
	inType := reflect.TypeOf(inNil).Elem()
	outType := reflect.TypeOf(outNil).Elem()
	errType := reflect.TypeOf(errNil)
	if errType != nil {
		errType = errType.Elem()
	}

	observerEndpointFn := func(ctx context.Context) context.Context { return ctx }
	sourceIsValidFn := func(context.Context) bool { return true }
	metricsSourceFn := func(context.Context) string { return metricsEmpty }

	if s.observer != nil {
		observerEndpointFn = func(ctx context.Context) context.Context {
			return s.observer.WithEndpoint(ctx, name)
		}

		if s.sourceIDRequired {
			sourceIsValidFn = func(ctx context.Context) bool {
				return s.observer.SourceID(ctx) != ""
			}
		}

		metricsSourceFn = func(ctx context.Context) string {
			return slug(s.observer.SourceID(ctx))
		}
	}

	startedFn := func() time.Time { return time.Time{} }
	if s.metrics != nil || len(s.afterCallbacks) > 0 {
		startedFn = func() time.Time { return time.Now() }
	}

	metricsDurationFn := func(context.Context, time.Time, error) {}
	metricsCancelFn := func(context.Context) {}

	if s.metrics != nil {
		slugName := slug(name)
		suffixOk := fmt.Sprintf(metricsSuffix, slugName, metricsOk)
		suffixInvalid := fmt.Sprintf(metricsSuffix, slugName, metricsInvalid)
		suffixError := fmt.Sprintf(metricsSuffix, slugName, metricsError)
		suffixCancel := fmt.Sprintf(metricsSuffix, slugName, metricsCancel)

		metricsDurationFn = func(ctx context.Context, started time.Time, err error) {
			source := metricsSourceFn(ctx)
			suffix := suffixOk
			if err != nil {
				switch err.(type) {
				case *rpcprotocol.ValidationError:
					suffix = suffixInvalid
				default:
					suffix = suffixError
				}
			}
			s.metrics.Duration(metricsPrefix+source+suffix, time.Since(started))
		}

		metricsCancelFn = func(ctx context.Context) {
			if errors.Is(ctx.Err(), context.Canceled) {
				source := metricsSourceFn(ctx)
				s.metrics.Count(metricsPrefix+source+suffixCancel, 1)
			}
		}
	}

	afterFn := func(time.Time, error) {}

	if len(s.afterCallbacks) > 0 {
		after := make([]func(time.Duration, error), 0, len(s.afterCallbacks))
		for _, v := range s.afterCallbacks {
			after = append(after, v(name))
		}

		afterFn = func(t time.Time, err error) {
			d := time.Since(t)
			for _, cb := range after {
				cb(d, err)
			}
		}
	}

	errorCallbackFn := func(context.Context, error) {}
	if len(s.errorCallbacks) > 0 {
		errorCallbackFn = func(ctx context.Context, err error) {
			for _, cb := range s.errorCallbacks {
				cb(ctx, err)
			}
		}
	}

	h := handler{
		method:             method,
		name:               name,
		inPool:             newPool(inType),
		outPool:            newPool(outType),
		errType:            errType,
		observerEndpointFn: observerEndpointFn,
		sourceIsValidFn:    sourceIsValidFn,
		startedFn:          startedFn,
		metricsDurationFn:  metricsDurationFn,
		metricsCancelFn:    metricsCancelFn,
		afterCallbackFn:    afterFn,
		errorCallbackFn:    errorCallbackFn,
	}

	s.mux.Handle(methodPath(name), &h)
}

func methodPath(name string) string {
	const slash = "/"

	path := slash + strings.Trim(name, slash) + slash

	// legacy path is used as is
	if strings.HasPrefix(name, slash) {
		path = name
	}

	return path
}

type handler struct {
	method             func(ctx context.Context, in, out interface{}) error
	name               string
	inPool             *pool
	outPool            *pool
	errType            reflect.Type
	sourceIsValidFn    func(context.Context) bool
	observerEndpointFn func(context.Context) context.Context
	startedFn          func() time.Time
	metricsDurationFn  func(context.Context, time.Time, error)
	metricsCancelFn    func(context.Context)
	afterCallbackFn    func(time.Time, error)
	errorCallbackFn    func(context.Context, error)
}

var (
	errorRequestIsNotPost = rpcprotocol.NewValidationError("POST method expected")
	errorSourceIsRequired = rpcprotocol.NewValidationError("SourceID is required (X-Source)")
)

func (h *handler) ServeHTTP(res http.ResponseWriter, req *http.Request) {
	var err error

	if req.Method == http.MethodOptions {
		return
	}

	ctx := h.observerEndpointFn(req.Context())
	started := h.startedFn()
	defer func() {
		h.afterCallbackFn(started, err)
		h.metricsCancelFn(ctx)
		h.metricsDurationFn(ctx, started, err)
	}()

	if req.Method != http.MethodPost {
		err = errorRequestIsNotPost
		h.response(res, req, nil, errorRequestIsNotPost)
		return
	}

	if !h.sourceIsValidFn(ctx) {
		err = errorSourceIsRequired
		h.response(res, req, nil, errorSourceIsRequired)
		return
	}

	payload, err := ioutil.ReadAll(req.Body)
	if err != nil {
		err = fmt.Errorf("read request: %w", err)
		h.response(res, req, nil, err)
		return
	}

	inDTO := h.inPool.getValue()
	defer h.inPool.Put(inDTO)

	err = jsondto.DecodeDTO(payload, inDTO.value)
	if err != nil {
		err = rpcprotocol.NewValidationError("decode input DTO: " + err.Error())
		h.response(res, req, nil, err)
		return
	}

	outDTO := h.outPool.getValue()
	defer h.outPool.Put(outDTO)

	defer func() {
		if err := recover(); err != nil {
			// we 'repanic' because transport-http counts metrics for panics,
			// and it is possible that other middlewares are processing panics themselves

			// do not show panic details here, because it can contain sensitive data
			h.response(res, req, outDTO.value, errors.New("rpc method panic, details are in server logs"))

			panic(err)
		}
	}()

	err = h.method(ctx, inDTO.value, outDTO.value)
	h.response(res, req, outDTO.value, err)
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
