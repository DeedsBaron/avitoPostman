// Code generated - DO NOT EDIT.
package api_composition_storage

import (
	"context"

	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

const Name = "api-composition-storage"

type Server struct{}

func (Server) Name__() string                       { return Name }
func (Server) Client__(c rpcprotocol.Client) Client { return New(c) }

const (
	RPC_GetServiceSchema = "getServiceSchema"
)

type Client interface {
	GetServiceSchema(context.Context, *GetServiceSchemaIn) (*GetServiceSchemaOut, error)
}

type client struct {
	getServiceSchema func(ctx context.Context, in interface{}) (out interface{}, err error)
}

func New(c rpcprotocol.Client) Client {
	return &client{
		getServiceSchema: c.Method("getServiceSchema", true, (*GetServiceSchemaOut)(nil), nil, nil),
	}
}

// GetServiceSchema get raw service schema files
func (c *client) GetServiceSchema(ctx context.Context, in *GetServiceSchemaIn) (*GetServiceSchemaOut, error) {
	o, err := c.getServiceSchema(ctx, in)
	out, _ := o.(*GetServiceSchemaOut)
	return out, err
}
