// Code generated - DO NOT EDIT.
package service_schema

import (
	"context"

	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

const Name = "service-schema"

type Server struct{}

func (Server) Name__() string                       { return Name }
func (Server) Client__(c rpcprotocol.Client) Client { return New(c) }

const (
	RPC_Docs = "docs"
)

type Client interface {
	Docs(context.Context, *ServiceName) (*DocsOut, error)
}

type client struct {
	docs func(ctx context.Context, in interface{}) (out interface{}, err error)
}

func New(c rpcprotocol.Client) Client {
	return &client{
		docs: c.Method("docs", true, (*DocsOut)(nil), nil, nil),
	}
}

// Docs Returns service documents by service name
func (c *client) Docs(ctx context.Context, in *ServiceName) (*DocsOut, error) {
	o, err := c.docs(ctx, in)
	out, _ := o.(*DocsOut)
	return out, err
}
