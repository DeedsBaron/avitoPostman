package tracewrap

import (
	"context"
	"net/http"
	"runtime"
	"strings"

	"go.avito.ru/gl/tracingapi"
	"go.avito.ru/gl/tracingapi/ext"
	"go.avito.ru/gl/tracingsdk"
)

const (
	tagDebugID = tracingsdk.JaegerDebugHeader

	samplingPriorityConstant = 1

	defaultSpanNamePrefix = "HTTP "
)

// StartSpanFromContext creates new span from context.
// It accepts a number of span name components as a variadic input,
// combining them into a correct span name.
func StartSpanFromContext(ctx context.Context, nameComponents ...string) (tracingapi.Span, context.Context) {
	if ctx == nil {
		ctx = context.TODO()
	}
	span, ctx := tracingapi.StartSpanFromContext(ctx, buildSpanName(nameComponents...))
	return span, ctx
}

// StartSpanFromHTTPRequest creates new span from request with trace ID and context info.
func StartSpanFromHTTPRequest(ctx context.Context, r *http.Request) (tracingapi.Span, context.Context) {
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
func SetConstantSampling(span tracingapi.Span, debugID string) tracingapi.Span {
	if debugID != "" {
		span.SetTag(tagDebugID, debugID)
		ext.SamplingPriority.Set(span, samplingPriorityConstant)
	}
	return span
}

// buildSpanName is a helper which creates a span name out of string elements.
// If no components were provided, it tries to make a span name
// out of the runtime by using caller name.
func buildSpanName(components ...string) string {
	var spanName string
	for i := range components {
		spanName += strings.ReplaceAll(strings.ReplaceAll(components[i], ".", "_"), " ", "_")
		if i < len(components)-1 {
			spanName += "."
		}
	}
	if spanName == "" {
		spanName = buildSpanNameByCaller(3)
	}
	return spanName
}

// buildSpanNameByCaller is a helper which creates a span name from runtime.
func buildSpanNameByCaller(skip int) string {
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
