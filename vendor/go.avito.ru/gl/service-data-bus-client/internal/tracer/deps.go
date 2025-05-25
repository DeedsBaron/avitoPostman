package tracer

import (
	"context"

	"github.com/opentracing/opentracing-go"
)

type Observer interface {
	RequestID(ctx context.Context) string
	SpanContext(ctx context.Context) opentracing.SpanContext
}
