package transport

import (
	"sync/atomic"

	"github.com/sony/gobreaker"
)

type breakerNoopObserver struct{}

func (b *breakerNoopObserver) setCurrentOperation(string, string)                     {}
func (b *breakerNoopObserver) onStateChange(string, gobreaker.State, gobreaker.State) {}

type breakerMetricsObserver struct {
	operationMethod atomic.Value
	operationName   atomic.Value

	metrics     Metrics
	destination string
}

func newBreakerMetricsObserver(destination string, metrics Metrics) *breakerMetricsObserver {
	return &breakerMetricsObserver{
		metrics:     metrics,
		destination: slug(destination),
	}
}

func (b *breakerMetricsObserver) setCurrentOperation(method, name string) {
	b.operationMethod.Store(method)
	b.operationName.Store(name)
}

var stateToPrefix = map[gobreaker.State]string{
	gobreaker.StateOpen:     metricsBreakerOpen,
	gobreaker.StateClosed:   metricsBreakerClose,
	gobreaker.StateHalfOpen: metricsBreakerHalfOpen,
}

func (b *breakerMetricsObserver) onStateChange(_ string, _, to gobreaker.State) {
	prefix, ok := stateToPrefix[to]
	if !ok {
		return
	}
	method, ok := b.operationMethod.Load().(string)
	if !ok {
		return
	}
	name, ok := b.operationName.Load().(string)
	if !ok {
		return
	}

	b.metrics.Count(prefix+"."+b.destination+"."+name+"."+method, 1)
}
