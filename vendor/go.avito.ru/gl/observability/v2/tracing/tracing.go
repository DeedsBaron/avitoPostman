package tracing

import (
	"io"

	"go.avito.ru/gl/tracingsdk/tracewrap"
)

// Init creates new Jaeger tracer and registers it as opentracing's global tracer
func Init(opts ...Option) (io.Closer, error) {
	return tracewrap.Init(opts...)
}
