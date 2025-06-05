package databus

import (
	"crypto/tls"
	"fmt"
	"os"
	"strings"
	"time"
)

type options struct {
	observer Observer
	metrics  Metrics

	url                   string
	clientID              string
	sendBatchSize         int64
	sendConnections       int64
	receiveBatchSize      int64
	receiveBatchTimeout   time.Duration
	receiveInitialOffset  int
	receiveOnPanicFunc    OnPanicFunc
	receiveProcessTimeout time.Duration
	supportsAppRegions    []string

	route  string
	source string

	scaleConsumers bool

	reconnectDelay    DelayFunc
	tlsCertificate    *tls.Certificate
	tlsCertificateErr error

	handshakeTimeout time.Duration
}

type Option func(*options)

// WithDefaultOptions sets all options of client to default values
func WithDefaultOptions() Option {
	return func(o *options) {
		o.metrics = nullMetrics

		o.url = os.Getenv(envServiceDataBusURL)
		if env := os.Getenv(envDataBusClientID); env != "" {
			o.clientID = env
		}
		if o.clientID == "" {
			o.clientID = os.Getenv(envAppName)
		}
		if o.source == "" {
			o.source = os.Getenv(envAppName)
		}
		o.route = os.Getenv(envDataBusRoute)

		o.sendBatchSize = defaultSendBatchSize
		o.sendConnections = defaultSendConnections
		o.receiveBatchSize = defaultReceiveBatchSize
		o.receiveInitialOffset = 0
		o.receiveOnPanicFunc = func(_ []any, _ []any, panicErr any) (acks int, err error) {
			return 0, fmt.Errorf("panic in handler: %v", panicErr)
		}
		o.reconnectDelay = ExponentialDelay(DefaultInitialDelay, DefaultMaxDelay, DefaultMultiplier, DefaultRandomizationFactor)
		o.handshakeTimeout = defaultHandshakeTimeout

		certFile, keyFile := os.Getenv(envTLSClientCert), os.Getenv(envTLSClientKey)
		if certFile != "" && keyFile != "" {
			WithTLSCertificateFiles(certFile, keyFile)(o)
		}

		regionsEnv := os.Getenv(envSupportsAppRegions)
		if regionsEnv != "" {
			o.supportsAppRegions = strings.Split(regionsEnv, ",")
		}
	}
}

// WithSupportsAppRegions sets regions of messages client going to consume
func WithSupportsAppRegions(regions ...string) Option {
	return func(o *options) {
		o.supportsAppRegions = regions
	}
}

// WithURL sets URL of service Queues. Usually you do not need to use it.
func WithURL(url string) Option {
	return func(o *options) {
		o.url = url
	}
}

// WithHandshakeTimeout defines databus connection timeout.
func WithHandshakeTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.handshakeTimeout = timeout
	}
}

// WithClientID allows changing client ID used to connect to Queues. Usually you do not need to use it.
func WithClientID(id string) Option {
	return func(o *options) {
		o.clientID = id
	}
}

// WithSource allows to set custom X-Source header for the client. By default, the client uses env APP_NAME
// This option only affects the local environment, for the rest X-Source will be overwritten by the mesh
func WithSource(name string) Option {
	return func(o *options) {
		o.source = name
	}
}

// WithOffset allows to set offset from which queues will be read: OffsetNewest or OffsetOldest
func WithOffset(offset int) Option {
	return func(o *options) {
		o.receiveInitialOffset = offset
	}
}

// WithReconnectDelay sets algorithm of reconnection to Queues.
func WithReconnectDelay(reconnectDelay DelayFunc) Option {
	return func(o *options) {
		o.reconnectDelay = reconnectDelay
	}
}

// WithObserver must be used to set and get message context based on current request
func WithObserver(observer Observer) Option {
	return func(o *options) {
		o.observer = observer
	}
}

// WithMetrics enables sending client Data Bus metrics such as latency, batch size and so on.
// For the full list of metrics that will be sent, see README.md
func WithMetrics(metrics Metrics) Option {
	return func(o *options) {
		o.metrics = metrics
	}
}

// WithProduceBatchSize defines number of messages that will be send.
// By default, messages will be sent in batches of 2 messages.
func WithProduceBatchSize(batchSize int64) Option {
	return func(o *options) {
		o.sendBatchSize = batchSize
	}
}

// WithProduceConnections defines number of connections that this client will open
// to the DataBus for messages producing. Default value is 1, maximum: 5.
// You should try to increase this value if your service has a lot of messages published
func WithProduceConnections(connections int64) Option {
	return func(o *options) {
		o.sendConnections = connections
	}
}

// WithConsumeBatchSize defines number of messages that will be received at once.
//
// If this option is not set, batch size will be 1.
// If this option is set to 0, batch size will be determined on the Data Bus side
// Received batch size can be less than requested one if not messages are available for consuming
// or for other reasons.
//
// You can also use WithConsumeBatchTimeout option to set maximum timeout of waiting for the requested
// batch size
func WithConsumeBatchSize(batchSize int64) Option {
	return func(o *options) {
		o.receiveBatchSize = batchSize
	}
}

// WithConsumeBatchTimeout defines batch waiting timeout. Value will be rounded down to the closest second.
//
// When this option is set, Data Bus will wait for the requested timeout or requested batch size before
// send it to the client.
//
// Examples:
//
//   - WithConsumeBatchSize(0), WithConsumeBatchTimeout(0) - batch will have size up to the limit
//     defined on the Data Bus side.
//   - WithConsumeBatchSize(10), WithConsumeBatchTimeout(0) - batch will have size up to 10 elements.
//     If no messages exist in the topic, batch will return earlier than it will reach 10 elements.
//   - WithConsumeBatchSize(0), WithConsumeBatchTimeout(15) - batch will have size up to the limit defined
//     on the Data Bus side, data bus will try to gather required number.
//     DataBus will wait for up to 15 seconds before sending a batch to the client
//   - WithConsumeBatchSize(10), WithConsumeBatchTimeout(15) - batch will have size up to 10 elements,
//     DataBus will wait for up to 15 seconds or 10 messages (what will happen earlier)
//     in batch before sending it to the client
func WithConsumeBatchTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.receiveBatchTimeout = timeout
	}
}

// WithConsumeOnPanic defined callback that will be called when panic in handler happens.
// By default, we recover panic and transform it into error. This option can be turned off
// if you pass nil as a parameter.
func WithConsumeOnPanic(onPanic OnPanicFunc) Option {
	return func(o *options) {
		o.receiveOnPanicFunc = onPanic
	}
}

// WithProcessTimeout defines maximum timeout that data-bus should wait for every consumed message
// to be processed. If this timeout exceeds, then connection will be closed and message will be redelived
// By default, timeout is defined on the data-bus side and is around 1h
// By default, messages will be sent in batches of 2 messages and received one by one.
func WithProcessTimeout(timeout time.Duration) Option {
	return func(o *options) {
		o.receiveProcessTimeout = timeout
	}
}

// WithRoute allows to set custom x-route destination for the client
// Usually you DO NOT NEED to define this setting yourself
// For details see https://docs.k.avito.ru/service-paas-docs/paas/service_mesh/xroute/
func WithRoute(route string) Option {
	return func(o *options) {
		o.route = route
	}
}

// WithTLSCertificate sets client TLS certificate used by transport
func WithTLSCertificate(cert *tls.Certificate) Option {
	return func(o *options) {
		o.tlsCertificate = cert
	}
}

// WithTLSCertificateFiles loads certificate and key from specified files.
// Note: this option only needs if used ingress url
func WithTLSCertificateFiles(certFile, keyFile string) Option {
	return func(o *options) {
		if cert, err := tls.LoadX509KeyPair(certFile, keyFile); err == nil {
			WithTLSCertificate(&cert)(o)
		} else {
			o.tlsCertificateErr = err
		}
	}
}

// WithConsumerScaling will allow databus
// to scale consumers regardless of topic partitions count
func WithConsumerScaling(v bool) Option {
	return func(o *options) {
		o.scaleConsumers = v
	}
}

func (o *options) normalize() error {
	if o.url == "" {
		return fmt.Errorf("url of databus is not defined. Use WithURL option or fill env variable %s", envServiceDataBusURL)
	}

	if o.clientID == "" {
		return fmt.Errorf("clientID is empty. Use WithClientID option or fill env variable %s or %s", envAppName, envDataBusClientID)
	}

	if o.sendBatchSize < 1 {
		o.sendBatchSize = defaultSendBatchSize
	}

	if o.sendBatchSize > maxSendBatchSize {
		o.sendBatchSize = maxSendBatchSize
	}

	if o.sendConnections < 1 {
		o.sendConnections = defaultSendConnections
	}

	if o.sendConnections > maxSendConnections {
		o.sendConnections = maxSendConnections
	}

	if o.receiveBatchSize < 0 { // 0 means it is controlled on the server side
		o.receiveBatchSize = defaultReceiveBatchSize
	}

	if o.receiveProcessTimeout < 0 {
		o.receiveProcessTimeout = 0
	}
	if o.receiveProcessTimeout > 0 && o.receiveProcessTimeout < time.Second {
		o.receiveProcessTimeout = time.Second // minimum resolution time in databus
	}

	if o.tlsCertificateErr != nil {
		return fmt.Errorf("bad certificate data: %v", o.tlsCertificateErr)
	}

	return nil
}
