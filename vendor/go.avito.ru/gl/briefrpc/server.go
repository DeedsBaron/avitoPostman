package briefrpc

import (
	"go.avito.ru/gl/json-http-protocol/v3/server"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
	"net/http"
)

type Server struct {
	options serverOptions
}

func NewServer(opts ...ServerOption) (*Server, error) {
	o := newServerOptions(opts...)

	return &Server{
		options: o,
	}, nil
}

func (s *Server) Register(handle func(pattern string, handler http.Handler)) error {
	var srvOptions []server.Option
	{ // options
		if s.options.observer != nil {
			// Observer используется для получения SourceID
			// и добавления в контекст Endpoint.
			srvOptions = append(srvOptions, server.WithObserver(s.options.observer))
		}

		if s.options.metrics != nil {
			// Метрики RPC сервера.
			srvOptions = append(srvOptions, server.WithMetrics(s.options.metrics))
		}

		if s.options.nfr != nil {
			// Регистрация brief-паттернов для NFR
			srvOptions = append(srvOptions, server.WithAfterCallback(s.options.nfr.AfterCallbackRPC()))
		}

		{ // Регистрация mux
			mux := handleFunc(handle)

			if s.options.enableServerMetrics && s.options.metrics != nil {
				mux = handleWithMetricsMW(s.options.metrics, mux) // method metrics
			}

			srvOptions = append(srvOptions, server.WithMux(mux))
		}

		// Все user-defined опции
		srvOptions = append(srvOptions, s.options.appendServerOptions...)
	}

	var srv rpcprotocol.Server = server.New(srvOptions...)

	{ // enrich srv with middlewares
		for _, mw := range s.options.briefMethodMWs {
			srv = serverMWWrapper{inner: srv, mw: mw}
		}
	}

	// register methods on server
	for _, method := range s.options.briefMethods {
		method(srv)
	}

	return nil
}

type handleFunc func(pattern string, handler http.Handler)

func (m handleFunc) Handle(pattern string, handler http.Handler) {
	m(pattern, handler)
}
