// Code generated - DO NOT EDIT.
package paas_api

import (
	"context"

	rpcprotocol "go.avito.ru/gl/rpc-protocol"
)

const Name = "paas-api"

type Server struct{}

func (Server) Name__() string                       { return Name }
func (Server) Client__(c rpcprotocol.Client) Client { return New(c) }

const (
	RPC_GetServiceBrief = "getServiceBrief"
)

type Client interface {
	GetServiceBrief(context.Context, *GetServiceBriefIn) (*GetServiceBriefOut, error)
}

type client struct {
	getServiceBrief func(ctx context.Context, in interface{}) (out interface{}, err error)
}

func New(c rpcprotocol.Client) Client {
	return &client{
		getServiceBrief: c.Method("getServiceBrief", true, (*GetServiceBriefOut)(nil), nil, nil),
	}
}

// GetServiceBrief Возвращает информацию о brief сервиса
func (c *client) GetServiceBrief(ctx context.Context, in *GetServiceBriefIn) (*GetServiceBriefOut, error) {
	o, err := c.getServiceBrief(ctx, in)
	out, _ := o.(*GetServiceBriefOut)
	return out, err
}
