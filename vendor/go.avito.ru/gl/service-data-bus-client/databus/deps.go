package databus

import (
	"context"
	"time"

	"github.com/opentracing/opentracing-go"
)

type Observer interface {
	// Optional methods (if observer in service supports them):
	//
	// Region(ctx context.Context) string
	// WithRegion(ctx context.Context, region string) context.Context
	//
	// Abc(ctx context.Context) string
	// WithAbc(ctx context.Context, abc string) context.Context

	RequestID(ctx context.Context) string
	WithRequestID(ctx context.Context, requestID string) context.Context

	SpanContext(ctx context.Context) opentracing.SpanContext
	WithSpanContext(ctx context.Context, sc opentracing.SpanContext) context.Context

	Route(ctx context.Context) string
	WithRoute(ctx context.Context, route string) context.Context
}

// specific types of observer
type (
	observerWithAbc interface {
		Abc(ctx context.Context) string
		WithAbc(ctx context.Context, abc string) context.Context
	}
	observerWithLocale interface {
		Locale(ctx context.Context) string
		WithLocale(ctx context.Context, locale string) context.Context
	}
	observerWithRegion interface {
		Region(ctx context.Context) string
		WithRegion(ctx context.Context, region string) context.Context
	}
)

type Metrics interface {
	Count(key string, v interface{})
	Duration(key string, v time.Duration)
	Gauge(key string, v interface{})
}

type ConsumerClient interface {
	Consume(ctx context.Context, schema string, messageDTO interface{}, handler func(messages []interface{}, metas []interface{}) (int, error)) error
}

type ProducerClient interface {
	Produce(ctx context.Context, schema string, messages []interface{}) (result error)
}

// OnPanicFunc is called when consumer throws unhandled panic.
//
// Panic is passed as panicErr argument, along with messages and metas that are processed currently.
//
// Function returns acks and err. If you want to suppress panic - return 0, nil.
// If you want to convert panic into an error return 0, fmt.Errorf("%+v", panicErr)
//
// You can also rethrow panic using panic(panicErr).
//
// This method is useful if you want to log panic or suppress it and just retry execution.
type OnPanicFunc func(messages []any, metas []any, panicErr any) (acks int, err error)
