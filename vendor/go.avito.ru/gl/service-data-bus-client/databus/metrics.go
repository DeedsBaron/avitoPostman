package databus

import (
	"strings"
	"time"
)

var (
	// default metrics and type check
	nullMetrics Metrics = &metricsNoop{}

	escape = strings.NewReplacer(".", "_").Replace
)

// connect metrics
var (
	metricConnectTime = func(c *Client, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".connect."+escape(c.clientID)+".time", d)
	}
)

// produce metrics
var (
	metricProduceTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".time", d)
	}
	metricProduceTimePerMessage = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".time_per_message", d)
	}
	metricProduceResult = func(c *Client, schema string, success bool) {
		result := "fail"
		if success {
			result = "success"
		}
		c.metrics.Count(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".produce."+result, 1)
	}
	metricProduceConnections = func(c *Client, schema string, v int) {
		c.metrics.Gauge(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".connections", v)
	}
	metricProduceChannelLen = func(c *Client, schema string, v int) {
		c.metrics.Gauge(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".channel_len", v)
	}
	metricProduceLen = func(c *Client, schema string, v int) {
		c.metrics.Gauge(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".len", v)
	}
	metricProduceRespondingTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".responding_time", d)
	}
	metricProduceBatchFillTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".batch_fill_time", d)
	}
	metricProduceBatchLen = func(c *Client, schema string, v int) {
		c.metrics.Gauge(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".batch_len", v)
	}
	metricProduceBatchSendingTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".produce."+escape(c.clientID)+"."+escape(schema)+".batch_sending_time", d)
	}
)

// consume metrics
var (
	metricConsumeConnectTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".connect_time", d)
	}
	metricConsumeBatchLen = func(c *Client, schema string, v int) {
		c.metrics.Gauge(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".batch_len", v)
	}
	metricConsumeBatchTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".batch_handling_time", d)
	}
	metricConsumeBatchProcessingTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".batch_processing_time", d)
	}
	metricConsumeBatchAcks = func(c *Client, schema string, v int) {
		c.metrics.Count(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".batch_acks", v)
	}
	metricConsumeBatchError = func(c *Client, schema string) {
		c.metrics.Count(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".batch_error", 1)
	}
	metricConsumeAckTime = func(c *Client, schema string, d time.Duration) {
		c.metrics.Duration(metricsPrefix+".consume."+escape(c.clientID)+"."+escape(schema)+".ack_sending_time", d)
	}
)

// metricsNoop is a stub implementation of Metrics interface used when no other Metrics implementation was given
type metricsNoop struct{}

func (n *metricsNoop) Count(string, interface{})      {}
func (n *metricsNoop) Duration(string, time.Duration) {}
func (n *metricsNoop) Gauge(string, interface{})      {}
