// Code generated - DO NOT EDIT.
package atlas

import (
	"context"

	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

const Name = "atlas"

type Server struct{}

func (Server) Name__() string                       { return Name }
func (Server) Client__(c rpcprotocol.Client) Client { return New(c) }

const (
	RPC_FindServices = "findServices"
)

type Client interface {
	FindServices(context.Context, *ServicesSelector) (*Services, error)
}

type client struct {
	findServices func(ctx context.Context, in interface{}) (out interface{}, err error)
}

func New(c rpcprotocol.Client) Client {
	return &client{
		findServices: c.Method("findServices", true, (*Services)(nil), nil, nil),
	}
}

// FindServices поиск сервисов по селектору
func (c *client) FindServices(ctx context.Context, in *ServicesSelector) (*Services, error) {
	o, err := c.findServices(ctx, in)
	out, _ := o.(*Services)
	return out, err
}
