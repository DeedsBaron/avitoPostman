// Code generated - DO NOT EDIT.
package service_releases

import (
	"context"

	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

const Name = "service-releases"

type Server struct{}

func (Server) Name__() string                       { return Name }
func (Server) Client__(c rpcprotocol.Client) Client { return New(c) }

const (
	RPC_Find = "find"
)

type Client interface {
	Find(context.Context, *FindIn) (*Releases, error)
}

type client struct {
	find func(ctx context.Context, in interface{}) (out interface{}, err error)
}

func New(c rpcprotocol.Client) Client {
	return &client{
		find: c.Method("find", false, (*Releases)(nil), nil, nil),
	}
}

func (c *client) Find(ctx context.Context, in *FindIn) (*Releases, error) {
	o, err := c.find(ctx, in)
	out, _ := o.(*Releases)
	return out, err
}
