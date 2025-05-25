package tracingapi

import "github.com/opentracing/opentracing-go"

type registeredTracer struct {
	tracer       Tracer
	isRegistered bool
}

var (
	globalTracer = registeredTracer{NoopTracer{}, false}
)

// SetGlobalTracer sets the [singleton] tracingapi.Tracer returned by
// GlobalTracer(). Those who use GlobalTracer (rather than directly manage an
// tracingapi.Tracer instance) should call SetGlobalTracer as early as
// possible in main(), prior to calling the `StartSpan` global func below.
// Prior to calling `SetGlobalTracer`, any Spans started via the `StartSpan`
// (etc) globals are noops.
func SetGlobalTracer(tracer Tracer) {
	globalTracer = registeredTracer{tracer, true}

	// We also register opentracing GlobalTracer for better backward compatibility.
	// Read more in tracer_backward_compatibility.go
	opentracing.SetGlobalTracer(newOpentracingTracer(tracer))
}

// GlobalTracer returns the global singleton `Tracer` implementation.
// Before `SetGlobalTracer()` is called, the `GlobalTracer()` is a noop
// implementation that drops all data handed to it.
func GlobalTracer() Tracer {
	if globalTracer.isRegistered {
		return globalTracer.tracer
	}

	// If there is no registered tracer, we can try to fetch opentracing tracer.
	return &thisTracer{opentracing: opentracing.GlobalTracer()}
}

// StartSpan defers to `Tracer.StartSpan`. See `GlobalTracer()`.
func StartSpan(operationName string, opts ...StartSpanOption) Span {
	return globalTracer.tracer.StartSpan(operationName, opts...)
}

// InitGlobalTracer is deprecated. Please use SetGlobalTracer.
func InitGlobalTracer(tracer Tracer) {
	SetGlobalTracer(tracer)
}

// IsGlobalTracerRegistered returns a `bool` to indicate if a tracer has been globally registered
func IsGlobalTracerRegistered() bool {
	return globalTracer.isRegistered || opentracing.IsGlobalTracerRegistered()
}

// Tests_RemoveGlobalTracer must only be used in tests.
func Tests_RemoveGlobalTracer() {
	globalTracer = registeredTracer{NoopTracer{}, false}
}
