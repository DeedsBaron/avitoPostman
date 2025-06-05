package tracewrap

import (
	"context"
	"fmt"

	"go.avito.ru/gl/tracingsdk"
)

// emptyLogger is required when provided go.avito.ru/gl/logger/v3 Logger is nil
type emptyLogger struct{}

func (l *emptyLogger) Debug(context.Context, ...interface{}) {}
func (l *emptyLogger) Error(context.Context, ...interface{}) {}

type slogger struct {
	ctx context.Context
	log Logger
}

// Error implements tracingsdk.Logger
func (l slogger) Error(msg string) {
	l.log.Error(l.ctx, msg)
}

// Infof implements tracingsdk.Logger
func (l slogger) Infof(msg string, args ...interface{}) {
	l.log.Debug(l.ctx, fmt.Sprintf(msg, args...))
}

// wrapLogger wraps provided go.avito.ru/gl/logger/v3.Logger as tracingsdk.Logger
func wrapLogger(ctx context.Context, log Logger) tracingsdk.Logger {
	if log == nil {
		log = &emptyLogger{}
	}
	if ctx == nil {
		ctx = context.TODO()
	}
	return &slogger{ctx: ctx, log: log}
}
