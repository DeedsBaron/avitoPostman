package tracing

import (
	"context"
	"fmt"

	jaeger "github.com/uber/jaeger-client-go"
)

// emptyLogger is required when provided go.avito.ru/gl/logger/v3 Logger is nil
type emptyLogger struct{}

func (l *emptyLogger) Debug(context.Context, ...interface{}) {}
func (l *emptyLogger) Error(context.Context, ...interface{}) {}

type jaegerLogger struct {
	ctx context.Context
	log Logger
}

// Error implements jaeger.Logger
func (l jaegerLogger) Error(msg string) {
	l.log.Error(l.ctx, msg)
}

// Infof implements jaeger.Logger
func (l jaegerLogger) Infof(msg string, args ...interface{}) {
	l.log.Debug(l.ctx, fmt.Sprintf(msg, args...))
}

// WrapLogger wraps provided go.avito.ru/gl/logger/v3.Logger as jaeger.Logger
func WrapLogger(ctx context.Context, log Logger) jaeger.Logger {
	if log == nil {
		log = &emptyLogger{}
	}
	if ctx == nil {
		ctx = context.TODO()
	}
	return &jaegerLogger{ctx: ctx, log: log}
}
