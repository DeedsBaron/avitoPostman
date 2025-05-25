package observability

import (
	"context"
	"net/http"
	"time"

	"github.com/opentracing/opentracing-go"
	"go.avito.ru/gl/observability/v2/locale"
	"go.avito.ru/gl/observability/v2/tracing"
	"go.avito.ru/gl/tracingapi"
)

type key int

const (
	keySourceID key = iota
	keyRequestID
	keyEndpoint
	keySpanContext
	keyRoute
	keyAbc
	keyUberTraceID
	keyJaegerDebugID
	keyDeadline
	keySpan
	keyLocale
	keyRegion
)

var observer = &Observer{}

type Option func(o *Observer)

type Observer struct {
	log Logger
}

func New(opts ...Option) *Observer {
	for _, opt := range opts {
		opt(observer)
	}
	return observer // observer is always singleton
}

// WithLogger sets logger for observer
func WithLogger(log Logger) Option {
	return func(o *Observer) {
		o.log = log
	}
}

// SourceID returns API caller name (service name).
func (o *Observer) SourceID(ctx context.Context) string {
	v, _ := ctx.Value(keySourceID).(string)
	return v
}

// WithSourceID returns context with added SourceID.
func (o *Observer) WithSourceID(ctx context.Context, sourceID string) context.Context {
	return context.WithValue(ctx, keySourceID, sourceID)
}

// RequestID returns API call request ID.
func (o *Observer) RequestID(ctx context.Context) string {
	v, _ := ctx.Value(keyRequestID).(string)
	return v
}

// WithRequestID returns context with RequestID.
func (o *Observer) WithRequestID(ctx context.Context, requestID string) context.Context {
	return context.WithValue(ctx, keyRequestID, requestID)
}

// Endpoint returns API endpoint (RPC method name, REST unified URL path).
func (o *Observer) Endpoint(ctx context.Context) string {
	v, _ := ctx.Value(keyEndpoint).(string)
	return v
}

// WithEndpoint creates new context with endpoint name.
// For HTTP REST API use unified URL path:
//
//	"/some/id/path" instead of actual "/some/123/path"
func (o *Observer) WithEndpoint(ctx context.Context, endpoint string) context.Context {
	return context.WithValue(ctx, keyEndpoint, endpoint)
}

// SpanContext returns cross-cutting span context.
func (o *Observer) SpanContext(ctx context.Context) opentracing.SpanContext {
	if v, ok := ctx.Value(keySpanContext).(opentracing.SpanContext); ok {
		return v
	}
	return nil
}

// WithSpanContext creates context with cross-cutting span context.
func (o *Observer) WithSpanContext(ctx context.Context, sc opentracing.SpanContext) context.Context {
	return context.WithValue(ctx, keySpanContext, sc)
}

// Span returns OpenTracing span.
func (o *Observer) Span(ctx context.Context) opentracing.Span {
	if v, ok := ctx.Value(keySpan).(opentracing.Span); ok {
		return v
	}
	s, _ := tracing.StartSpanFromContext(ctx)
	return s
}

// WithSpan creates context with OpenTracing span.
func (o *Observer) WithSpan(ctx context.Context, s opentracing.Span) context.Context {
	if debugID := o.JaegerDebugID(ctx); debugID != "" {
		s = tracing.SetConstantSampling(s, debugID)
	}
	return context.WithValue(ctx, keySpan, s)
}

// Route returns API call X-Route.
func (o *Observer) Route(ctx context.Context) string {
	v, _ := ctx.Value(keyRoute).(string)
	return v
}

// WithRoute returns context with X-Route.
func (o *Observer) WithRoute(ctx context.Context, route string) context.Context {
	return context.WithValue(ctx, keyRoute, route)
}

// WithoutRoute returns context without X-Route.
func (o *Observer) WithoutRoute(ctx context.Context) context.Context {
	return context.WithValue(ctx, keyRoute, nil)
}

// Abc returns AB context
func (o *Observer) Abc(ctx context.Context) string {
	v, _ := ctx.Value(keyAbc).(string)
	return v
}

// WithAbc returns context with AB context
func (o *Observer) WithAbc(ctx context.Context, abc string) context.Context {
	return context.WithValue(ctx, keyAbc, abc)
}

// Locale returns X-Locale context
//
// To check if given locale is valid, use locale.Validate(loc)
func (o *Observer) Locale(ctx context.Context) string {
	v, _ := ctx.Value(keyLocale).(string)
	return v
}

// IsLocaleValid validate X-Locale value
func (o *Observer) IsLocaleValid(ctx context.Context) bool {
	return locale.Validate(o.Locale(ctx)) == nil
}

// WithLocale returns context with X-Locale context
func (o *Observer) WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, keyLocale, locale)
}

// Region returns X-Region context
func (o *Observer) Region(ctx context.Context) string {
	v, _ := ctx.Value(keyRegion).(string)
	return v
}

// WithRegion returns context with X-Region context
func (o *Observer) WithRegion(ctx context.Context, region string) context.Context {
	return context.WithValue(ctx, keyRegion, region)
}

// Deadline returns deadline context. Deadline - timestamp from 1970 in milliseconds
func (o *Observer) Deadline(ctx context.Context) *time.Time {
	v := ctx.Value(keyDeadline)
	if v == nil {
		return nil
	}

	t, ok := v.(time.Time)

	if !ok {
		return nil
	}

	return &t
}

// WithDeadline returns context with deadline - timestamp from 1970 in milliseconds
func (o *Observer) WithDeadline(ctx context.Context, deadline time.Time) context.Context {
	return context.WithValue(ctx, keyDeadline, deadline)
}

// WithCancelOnDeadline returns context.Context with cancel function in case when original ctx was enriched contains deadline information from x-deadline header.
// Delta parameter specifies amount of time that must be substracted from original x-deadline value
// and this new value will be stored inside returned context
func (o *Observer) WithCancelOnDeadline(ctx context.Context, delta time.Duration) (context.Context, context.CancelFunc) {
	dl := o.Deadline(ctx)

	if dl == nil {
		return ctx, func() {}
	}

	newDl := dl.Add(-delta)

	ctx, cancel := context.WithDeadline(ctx, *dl)
	ctx = o.WithDeadline(ctx, newDl)

	return ctx, cancel
}

// UberTraceID returns API call uber trace ID.
func (o *Observer) UberTraceID(ctx context.Context) string {
	v, _ := ctx.Value(keyUberTraceID).(string)
	return v
}

// withUberTraceID returns context with UberTraceID.
func (o *Observer) withUberTraceID(ctx context.Context, uberTraceID string) context.Context {
	return context.WithValue(ctx, keyUberTraceID, uberTraceID)
}

// JaegerDebugID returns API call uber trace ID.
func (o *Observer) JaegerDebugID(ctx context.Context) string {
	v, _ := ctx.Value(keyJaegerDebugID).(string)
	return v
}

// withJaegerDebugID returns context with UberTraceID.
func (o *Observer) withJaegerDebugID(ctx context.Context, jaegerDebugID string) context.Context {
	return context.WithValue(ctx, keyJaegerDebugID, jaegerDebugID)
}

// InjectObservabilityHeaders injects required for observability HTTP headers from context
func (o *Observer) InjectObservabilityHeaders(ctx context.Context, header http.Header) {
	if header.Get(headerUberTraceID) == "" {
		if traceID := o.UberTraceID(ctx); traceID != "" {
			header[headerUberTraceID] = []string{traceID}
		}
	}
	if header.Get(headerJaegerDebugID) == "" {
		if debugID := o.JaegerDebugID(ctx); debugID != "" {
			header[headerJaegerDebugID] = []string{debugID}
		}
	}
}

// WithObservabilityHeaders enriches ctx with observability information from HTTP headers if any
func (o *Observer) WithObservabilityHeaders(ctx context.Context, header http.Header) context.Context {
	if traceID := header.Get(headerUberTraceID); traceID != "" {
		ctx = o.withUberTraceID(ctx, traceID)
	}
	if debugID := header.Get(headerJaegerDebugID); debugID != "" {
		ctx = o.withJaegerDebugID(ctx, debugID)
	}

	return ctx
}

// WithFields copy fields from source fields from observer context to dest
func (o *Observer) WithFields(dest, source context.Context) context.Context {
	dest = o.WithEndpoint(dest, o.Endpoint(source))
	dest = o.WithRequestID(dest, o.RequestID(source))
	dest = o.WithRoute(dest, o.Route(source))
	dest = o.WithSourceID(dest, o.SourceID(source))
	dest = o.WithAbc(dest, o.Abc(source))
	dest = o.WithLocale(dest, o.Locale(source))
	dest = o.WithRegion(dest, o.Region(source))
	dest = o.withUberTraceID(dest, o.UberTraceID(source))
	dest = o.withJaegerDebugID(dest, o.JaegerDebugID(source))
	dest = o.WithSpanContext(dest, o.SpanContext(source))
	return tracingapi.ContextWithSpan(dest, tracingapi.SpanFromContext(source))
}

// ServerMW returns middleware function that can be used with Brief RPC server or
// any other general http server to enrich request context.Context with data from request
func (o *Observer) ServerMW() func(h http.Handler) http.Handler {
	return func(h http.Handler) http.Handler {
		return serverMW{Handler: h, observer: New()}
	}
}

// ClientMW returns middleware function that can be used with Brief RPC client or
// any other general http client to enrich requests with data from request context
func (o *Observer) ClientMW() func(rt http.RoundTripper) http.RoundTripper {
	return func(rt http.RoundTripper) http.RoundTripper {
		return clientMW{RoundTripper: rt, observer: o}
	}
}
