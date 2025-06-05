package tracewrap

import (
	"context"
	"time"
)

type Logger interface {
	Debug(ctx context.Context, args ...interface{})
	Error(ctx context.Context, args ...interface{})
}

type Metrics interface {
	Count(key string, n interface{})
	Gauge(key string, n interface{})
	Histogram(bucket string, v interface{})
	Duration(key string, d time.Duration)
}

type Observer interface {
	JaegerDebugID(ctx context.Context) string
}
