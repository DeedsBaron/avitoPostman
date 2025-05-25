package tracing

import (
	"context"
	"net/http"
	"runtime"
	"strings"

	opentracing "github.com/opentracing/opentracing-go"
	"github.com/opentracing/opentracing-go/ext"
	"github.com/uber/jaeger-client-go"
)

const (
	tagDebugID = jaeger.JaegerDebugHeader

	samplingPriorityConstant = 1

	defaultSpanNamePrefix = "HTTP "
)

// StartSpanFromContext creates new span from context.
// It accepts a number of span name components as a variadic input,
// combining them into a correct span name.
func StartSpanFromContext(ctx context.Context, nameComponents ...string) (opentracing.Span, context.Context) {
	if ctx == nil {
		ctx = context.TODO()
	}
	span, ctx := opentracing.StartSpanFromContext(ctx, BuildSpanName(nameComponents...))
	return span, ctx
}

// StartSpanFromHTTPRequest creates new span from request with trace ID and context info.
func StartSpanFromHTTPRequest(ctx context.Context, r *http.Request) (opentracing.Span, context.Context) {
	var spanName string
	if r.URL != nil {
		spanName = r.URL.Path
	} else {
		spanName = defaultSpanNamePrefix + r.Method
	}
	return StartSpanFromContext(ctx, spanName)
}

// SetConstantSampling sets the constant sampling priority
// in case user needs to guarantee this exact span's delivery.
// It does nothing if debugID isn't set.
func SetConstantSampling(span opentracing.Span, debugID string) opentracing.Span {
	if debugID != "" {
		span.SetTag(tagDebugID, debugID)
		ext.SamplingPriority.Set(span, samplingPriorityConstant)
	}
	return span
}

// BuildSpanName is a helper which creates a span name out of string elements.
// If no components were provided, it tries to make a span name
// out of the runtime by using caller name.
func BuildSpanName(components ...string) string {
	var spanName string
	for i := range components {
		spanName += strings.ReplaceAll(strings.ReplaceAll(components[i], ".", "_"), " ", "_")
		if i < len(components)-1 {
			spanName += "."
		}
	}
	if spanName == "" {
		spanName = BuildSpanNameByCaller(3)
	}
	return spanName
}

// BuildSpanNameByCaller is a helper which creates a span name from runtime.
func BuildSpanNameByCaller(skip int) string {
	caller := callerName(skip)
	callerParts := strings.Split(caller, "/")
	if len(callerParts) == 0 {
		return caller
	}
	return callerParts[len(callerParts)-1]
}

func callerName(skip int) string {
	pc, _, _, _ := runtime.Caller(skip)
	details := runtime.FuncForPC(pc)
	if details == nil {
		return ""
	}
	return details.Name()
}
