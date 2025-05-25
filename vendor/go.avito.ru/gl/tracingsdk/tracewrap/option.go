package tracewrap

import (
	"context"

	tracingcfg "go.avito.ru/gl/tracingsdk/config"
)

// Option is an alias to the Jaeger config.Option
type Option = tracingcfg.Option

// WithLogger provides Option for Jaeger logging through go.avito.ru/gl/logger/v3
func WithLogger(ctx context.Context, log Logger) Option {
	return tracingcfg.Logger(wrapLogger(ctx, log))
}

// WithMetrics provides Option for Jaeger metrics through go.avito.ru/gl/metrics/v3
func WithMetrics(metrics Metrics) Option {
	return tracingcfg.Metrics(wrapMetrics(metrics))
}
