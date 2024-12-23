package server

import (
	"context"
	"net/http"
	"time"
)

type Mux interface {
	Handle(pattern string, handler http.Handler)
}

type Metrics interface {
	Duration(string, time.Duration)
	Count(string, interface{})
}

type Observer interface {
	SourceID(ctx context.Context) string
	WithEndpoint(ctx context.Context, endpoint string) context.Context
}
