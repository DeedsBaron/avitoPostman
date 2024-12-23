package briefrpc

import (
	"time"

	"go.avito.ru/gl/json-http-protocol/v3/client"
	"go.avito.ru/gl/transport-http/v2"
)

type clientOptions struct {
	appendClientOptions    []client.Option
	appendTransportOptions []transport.Option
	methodOptions          []transport.MethodOptions

	observer Observer
	metrics  Metrics
}

type ClientOption interface {
	client(*clientOptions)
}

func newClientOptions(opts ...ClientOption) clientOptions {
	o := clientOptions{}

	for _, opt := range opts {
		opt.client(&o)
	}

	return o
}

// RecommendedClientSettings содержит набор полей, описывающих рекомендуемые зависимости
// для передачи в метод WithRecommendedClientSettings.
//
// Рекомендуется передавать все поля данной структуры: таким образом появляется возможность корректно
// настроить работу клиента.
type RecommendedClientSettings struct {
	Logger   Logger
	Metrics  Metrics
	Observer Observer
	Nfr      NFR
}

// WithRecommendedClientSettings позволяет задать настройки для клиентов в соответствии
// с рекомендациями платформы PaaS. Данная опция описывает набор обязательных зависимостей
// и настраивает клиент для оптимального использования в PaaS.
func WithRecommendedClientSettings(settings RecommendedClientSettings) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		if settings.Metrics != nil {
			WithMetrics(settings.Metrics).client(o)
		}
		if settings.Observer != nil {
			WithObserver(settings.Observer).client(o)
		}
	})
}

// WithAppendClientOptions позволяет добавить опции для создаваемого клиента в дополнение к тем,
// которые создаются по-умолчанию. Чаще всего, вам нет необходимости это делать, так как опции по-умолчанию
// выбраны как наиболее оптимальные для большинства случаев применения
func WithAppendClientOptions(opts ...client.Option) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		o.appendClientOptions = append(o.appendClientOptions, opts...)
	})
}

// WithAppendTransportOptions позволяет добавить опции транспорта для создаваемого клиента в дополнение к тем,
// которые создаются по-умолчанию. Чаще всего, вам нет необходимости это делать, так как опции по-умолчанию
// выбраны как наиболее оптимальные для большинства случаев применения
func WithAppendTransportOptions(opts ...transport.Option) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		o.appendTransportOptions = append(o.appendTransportOptions, opts...)
	})
}

// WithTimeout устанавливает общий timeout на все взаимодействие с сервером.
// Данный метод - это сокращенная форма для вызова
//
//	WithAppendTransportOptions(transport.WithTimeout(d))
func WithTimeout(d time.Duration) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		WithAppendTransportOptions(transport.WithTimeout(d)).client(o)
	})
}

// WithConnectionTimeout устанавливает timeout на установление соединения.
// Данный метод - это сокращенная форма для вызова
//
//	WithAppendTransportOptions(transport.WithConnectionTimeout(d))
func WithConnectionTimeout(d time.Duration) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		WithAppendTransportOptions(transport.WithConnectionTimeout(d)).client(o)
	})
}

// WithTLSHandshakeTimeout устанавливает timeout на TLS handshake.
// Данный метод - это сокращенная форма для вызова
//
//	WithAppendTransportOptions(transport.WithTLSHandshakeTimeout(d))
func WithTLSHandshakeTimeout(d time.Duration) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		WithAppendTransportOptions(transport.WithTLSHandshakeTimeout(d)).client(o)
	})
}

// WithKeepAliveTimeout устанавливает timeout на keep-alive соединения.
// Данный метод - это сокращенная форма для вызова
//
//	WithAppendTransportOptions(transport.WithKeepAliveTimeout(d))
func WithKeepAliveTimeout(d time.Duration) ClientOption {
	return clientOptionFunc(func(o *clientOptions) {
		WithAppendTransportOptions(transport.WithKeepAliveTimeout(d)).client(o)
	})
}

// WithMethodOptions позволяет указать таймауты для отдельных методов данного клиента.
// Например:
//
//	WithMethodOptions(
//	   wordcounter.RPC_Count,
//	   transport.WithConnectionTimeout(time.Second),
//	   transport.WithTimeout(time.Second * 10),
//	   transport.WithTLSHandshakeTimeout(time.Second * 2)
//	)
func WithMethodOptions(method string, opts ...transport.MethodOption) ClientOption {
	return clientOptionFunc(func(options *clientOptions) {
		options.methodOptions = append(options.methodOptions, transport.WithMethodOptions(method, opts...))
	})
}
