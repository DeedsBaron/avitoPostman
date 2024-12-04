package client_factory

import (
	"fmt"
	"log"

	"go.avito.ru/gl/briefrpc"
	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

type client[C any] interface {
	Name__() string
	Client__(c rpcprotocol.Client) C
}

func New[S client[C], C any](opts ...briefrpc.ClientOption) C {
	srv := new(S)

	cli, err := briefrpc.ClientFor[S](
		opts...,
	)
	if err != nil {
		log.Fatal(fmt.Sprintf("can not create %s client", (*srv).Name__()))
	}

	return cli
}
