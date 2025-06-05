package tracewrap

import (
	"time"

	jaegermetrics "github.com/uber/jaeger-lib/metrics"
)

const (
	metricPrefix   = "jaeger"
	tagSeparator   = "|"
	tagKVSeparator = ","
)

type metricsFactory struct {
	metrics Metrics
}

// wrapMetrics wraps provided Metrics as a Jaeger metrics.Factory
func wrapMetrics(metrics Metrics) jaegermetrics.Factory {
	if metrics == nil {
		return jaegermetrics.NullFactory
	}
	return &metricsFactory{metrics: metrics}
}

// Counter implements metrics.Factory
func (mf *metricsFactory) Counter(options jaegermetrics.Options) jaegermetrics.Counter {
	return &metricsCounter{metrics: mf.metrics, key: jaegermetrics.GetKey(buildMetric(options.Name), options.Tags, tagSeparator, tagKVSeparator)}
}

// Timer implements metrics.Factory
func (mf *metricsFactory) Timer(options jaegermetrics.TimerOptions) jaegermetrics.Timer {
	return &metricsTimer{metrics: mf.metrics, key: jaegermetrics.GetKey(buildMetric(options.Name), options.Tags, tagSeparator, tagKVSeparator)}
}

// Gauge implements metrics.Factory
func (mf *metricsFactory) Gauge(options jaegermetrics.Options) jaegermetrics.Gauge {
	return &metricsGauge{metrics: mf.metrics, key: jaegermetrics.GetKey(buildMetric(options.Name), options.Tags, tagSeparator, tagKVSeparator)}
}

// Histogram implements metrics.Factory
func (mf *metricsFactory) Histogram(options jaegermetrics.HistogramOptions) jaegermetrics.Histogram {
	return &metricsHistogram{metrics: mf.metrics, key: jaegermetrics.GetKey(buildMetric(options.Name), options.Tags, tagSeparator, tagKVSeparator)}
}

// Namespace implements metrics.Factory
func (mf *metricsFactory) Namespace(_ jaegermetrics.NSOptions) jaegermetrics.Factory {
	return mf
}

type metricsCounter struct {
	metrics Metrics
	key     string
}

// Inc implements metrics.Counter
func (mc *metricsCounter) Inc(i int64) { mc.metrics.Count(mc.key, i) }

type metricsTimer struct {
	metrics Metrics
	key     string
}

// Record implements metrics.Timer
func (mt *metricsTimer) Record(d time.Duration) { mt.metrics.Duration(mt.key, d) }

type metricsGauge struct {
	metrics Metrics
	key     string
}

// Update implements metrics.Gauge
func (mg *metricsGauge) Update(i int64) { mg.metrics.Gauge(mg.key, i) }

type metricsHistogram struct {
	metrics Metrics
	key     string
}

// Record implements metrics.Histogram
func (mh *metricsHistogram) Record(f float64) { mh.metrics.Histogram(mh.key, f) }

func buildMetric(name string) string {
	return metricPrefix + "." + name
}
