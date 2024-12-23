package client

import (
	"net/http"
)

// WithURL sets a base URL. The default is in SERVICE_{DESTINATION}_URL env.
func WithURL(url string) Option {
	return func(o *options) { o.url = url }
}

// WithMetrics sets a metrics client.
func WithMetrics(m Metrics) Option {
	return func(o *options) { o.metrics = m }
}

// WithTransport sets a HTTP transport. The default is http.DefaultTransport.
func WithTransport(t http.RoundTripper) Option {
	return func(o *options) { o.transport = t }
}

// WithTransportCreator sets methods transport factory. Will be used instead of other transport.
func WithTransportCreator(tc TransportCreator) Option {
	return func(o *options) { o.transportCreator = tc }
}

// WithJsonDecoder sets decoder for json DTOs. The default one is gl/json-dto.
func WithJsonDecoder(jd JsonDecoder) Option {
	return func(o *options) { o.jsonDecoder = jd }
}
