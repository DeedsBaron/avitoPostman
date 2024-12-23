package briefrpc

import (
	"go.avito.ru/gl/json-http-protocol/v3/client"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
	"go.avito.ru/gl/transport-http/v2"
	"go.avito.ru/gl/transport-http/v2/zstd"
)

type service[C any] interface {
	Name__() string
	Client__(c rpcprotocol.Client) C
}

// ClientFor returns an instance of brief client for the given service.
func ClientFor[S service[C], C any](opts ...ClientOption) (C, error) {
	var srv S

	o := newClientOptions(opts...)

	var transportOptions []transport.Option
	{ // transport options
		{ // middlewares
			transportOptions = append(transportOptions, transport.WithMW(zstd.ClientMW()))
			if o.observer != nil {
				transportOptions = append(transportOptions, transport.WithMW(o.observer.ClientMW()))
			}
		}

		transportOptions = append(transportOptions, transport.WithDestinationServiceOptions(srv.Name__(), o.methodOptions...))
		transportOptions = append(transportOptions, o.appendTransportOptions...)
	}

	var rpcClientOptions []client.Option
	{ // client options
		if o.metrics != nil {
			rpcClientOptions = append(rpcClientOptions, client.WithMetrics(o.metrics))
		}

		rpcClientOptions = append(rpcClientOptions, client.WithTransportCreator(transport.New(transportOptions...)))
		rpcClientOptions = append(rpcClientOptions, o.appendClientOptions...)
	}

	rpcClient := client.New(srv.Name__(), rpcClientOptions...)

	return srv.Client__(rpcClient), nil
}
