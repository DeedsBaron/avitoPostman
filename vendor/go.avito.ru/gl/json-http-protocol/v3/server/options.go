package server

import (
	"context"
	"time"
)

type Option func(*options)

// WithServerMux sets multiplexer. Default is http.DefaultServeMux.
func WithMux(mux Mux) Option {
	return func(o *options) { o.mux = mux }
}

// WithObserver sets an Observer to set Endpoint and to get SourceID.
func WithObserver(observer Observer) Option {
	return func(o *options) { o.observer = observer }
}

// WithRequiredSourceID sets a SourceID context obligation. Option depends on Observer option. Default is true.
func WithRequiredSourceID(required bool) Option {
	return func(o *options) { o.sourceIDRequired = required }
}

// WithMetrics sets a metrics client.
func WithMetrics(metrics Metrics) Option {
	return func(o *options) { o.metrics = metrics }
}

// WithAfterCallback adds a callback that is called after the method.
func WithAfterCallback(cb ...func(method string) func(time.Duration, error)) Option {
	return func(o *options) { o.afterCallbacks = append(o.afterCallbacks, cb...) }
}

// WithErrorCallback adds a callback that is called in case of internal sever error
func WithErrorCallback(cb ...func(ctx context.Context, arg ...interface{})) Option {
	return func(o *options) { o.errorCallbacks = append(o.errorCallbacks, cb...) }
}
