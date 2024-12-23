package briefrpc

import (
	"context"
	"net/http"
	"time"
)

type Logger interface {
	Error(ctx context.Context, args ...any)
}

type Metrics interface {
	Count(string, any)
	Increment(string)
	Duration(string, time.Duration)
	Timing(string, any)
}

type Observer interface {
	SourceID(ctx context.Context) string
	WithEndpoint(ctx context.Context, endpoint string) context.Context
	ClientMW() func(rt http.RoundTripper) http.RoundTripper
}

type NFR interface {
	AfterCallbackRPC() func(pattern string) func(duration time.Duration, err error)
}
