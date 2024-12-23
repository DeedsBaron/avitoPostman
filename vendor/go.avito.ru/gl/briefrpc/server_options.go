package briefrpc

import (
	"context"

	"go.avito.ru/gl/json-http-protocol/v3/server"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

type serverOptions struct {
	appendServerOptions []server.Option

	observer Observer
	metrics  Metrics
	nfr      NFR

	briefMethods   []func(rpcprotocol.Server)
	briefMethodMWs []ServerBriefMethodMW

	enableServerMetrics bool
}

type ServerOption interface {
	server(*serverOptions)
}

func newServerOptions(opts ...ServerOption) serverOptions {
	o := serverOptions{
		enableServerMetrics: true,
	}

	for _, opt := range opts {
		opt.server(&o)
	}

	return o
}

// RecommendedServerSettings содержит набор полей, описывающих рекомендуемые зависимости
// для передачи в метод WithRecommendedServerSettings.
//
// Рекомендуется передавать все поля данной структуры: таким образом появляется возможность корректно
// настроить работу сервера.
type RecommendedServerSettings struct {
	Logger   Logger
	Metrics  Metrics
	Observer Observer
	Nfr      NFR
}

// WithRecommendedServerSettings позволяет задать настройки для сервера в соответствии
// с рекомендациями платформы PaaS. Данная опция описывает набор обязательных зависимостей
// и настраивает сервер для оптимального использования в PaaS.
func WithRecommendedServerSettings(settings RecommendedServerSettings) ServerOption {
	return serverOptionFunc(func(o *serverOptions) {
		if settings.Metrics != nil {
			WithMetrics(settings.Metrics).server(o)
		}
		if settings.Observer != nil {
			WithObserver(settings.Observer).server(o)
		}
		if settings.Nfr != nil {
			WithNFR(settings.Nfr).server(o)
		}
	})
}

// WithNFR позволяет задать экземпляр NFR, который будет использоваться инстансом сервера.
func WithNFR(nfr NFR) ServerOption {
	return serverOptionFunc(func(o *serverOptions) {
		o.nfr = nfr
	})
}

// WithBriefMethod регистрирует Brief метод и хэндлер для него. Эту функцию следует вызвать для
// всех методов сервера, используемых в вашем сервисе
func WithBriefMethod[IN, OUT any](
	method func(func(ctx context.Context, in IN, out OUT) error) func(rpcprotocol.Server),
	handler func(ctx context.Context, in IN, out OUT) error,
) ServerOption {
	return serverOptionFunc(func(o *serverOptions) {
		o.briefMethods = append(o.briefMethods, method(handler))
	})
}

// WithAppendServerOptions позволяет задать список дополнительных server.Option.
// Все данные опции будут добавлены в конце инициализации server.Server.
func WithAppendServerOptions(options ...server.Option) ServerOption {
	return serverOptionFunc(func(o *serverOptions) {
		o.appendServerOptions = append(o.appendServerOptions, options...)
	})
}

// WithBriefMethodMW позволяет добавить общие для всех методов Brief миддлвейры
func WithBriefMethodMW(mw ...ServerBriefMethodMW) ServerOption {
	return serverOptionFunc(func(o *serverOptions) {
		o.briefMethodMWs = append(o.briefMethodMWs, mw...)
	})
}

// WithServerMetricsEnabled включает или отключает отправку серверных метрик (вида server.api.<method_name>...).
// Также нужно передать инстанс метрик через WithMetrics или WithRecommendedServerSettings.
// По-умолчанию: true
func WithServerMetricsEnabled(enabled bool) ServerOption {
	return serverOptionFunc(func(o *serverOptions) {
		o.enableServerMetrics = enabled
	})
}
