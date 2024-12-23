package zstd

import (
	"github.com/DataDog/zstd"
)

type options struct {
	strategy  func() Strategy
	level     int
	minLength int64
}

type Option func(*options)

func newOptions(opts ...Option) options {
	o := options{
		strategy:  StrategyProbeHost,
		level:     defaultLevel,
		minLength: defaultMinimumLength,
	}

	for _, opt := range opts {
		opt(&o)
	}

	return o
}

// WithLevel sets level of compression from 1 to 20. Default is 1 (the fastest).
func WithLevel(n int) Option {
	return func(o *options) {
		if n >= zstd.BestSpeed && n <= zstd.BestCompression {
			o.level = n
		}
	}
}

// WithMinimumLength sets minimum message length to encode. 0 - any message. Default is 1400.
func WithMinimumLength(n int64) Option {
	return func(o *options) {
		if n >= 0 {
			o.minLength = n
		}
	}
}

// WithClientStrategy sets client state strategy. Default is StrategyProbeHost.
func WithClientStrategy(factory func() Strategy) Option {
	return func(o *options) { o.strategy = factory }
}
