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
	RPC_ListServices    = "listServices"
	RPC_ListBriefEvents = "listBriefEvents"
	RPC_GetBriefEvent   = "getBriefEvent"
)

type Client interface {
	GetServiceBrief(context.Context, *GetServiceBriefIn) (*GetServiceBriefOut, error)
	ListServices(context.Context, *ListServicesIn) (*ListServicesOut, error)
	ListBriefEvents(context.Context, *ListBriefEventsIn) (*ListBriefEventsOut, error)
	GetBriefEvent(context.Context, *GetBriefEventIn) (*GetBriefEventOut, error)
}

type client struct {
	getServiceBrief func(ctx context.Context, in interface{}) (out interface{}, err error)
	listServices    func(ctx context.Context, in interface{}) (out interface{}, err error)
	listBriefEvents func(ctx context.Context, in interface{}) (out interface{}, err error)
	getBriefEvent   func(ctx context.Context, in interface{}) (out interface{}, err error)
}

func New(c rpcprotocol.Client) Client {
	return &client{
		getServiceBrief: c.Method("getServiceBrief", true, (*GetServiceBriefOut)(nil), nil, nil),
		listServices:    c.Method("listServices", true, (*ListServicesOut)(nil), nil, nil),
		listBriefEvents: c.Method("listBriefEvents", true, (*ListBriefEventsOut)(nil), nil, nil),
		getBriefEvent:   c.Method("getBriefEvent", true, (*GetBriefEventOut)(nil), nil, nil),
	}
}

// GetServiceBrief Возвращает информацию о brief сервиса
func (c *client) GetServiceBrief(ctx context.Context, in *GetServiceBriefIn) (*GetServiceBriefOut, error) {
	o, err := c.getServiceBrief(ctx, in)
	out, _ := o.(*GetServiceBriefOut)
	return out, err
}

// ListServices Выдает список сервисов
func (c *client) ListServices(ctx context.Context, in *ListServicesIn) (*ListServicesOut, error) {
	o, err := c.listServices(ctx, in)
	out, _ := o.(*ListServicesOut)
	return out, err
}

// ListBriefEvents Возвращает список событий databus
func (c *client) ListBriefEvents(ctx context.Context, in *ListBriefEventsIn) (*ListBriefEventsOut, error) {
	o, err := c.listBriefEvents(ctx, in)
	out, _ := o.(*ListBriefEventsOut)
	return out, err
}

// GetBriefEvent Возвращает информацию о событии databus
func (c *client) GetBriefEvent(ctx context.Context, in *GetBriefEventIn) (*GetBriefEventOut, error) {
	o, err := c.getBriefEvent(ctx, in)
	out, _ := o.(*GetBriefEventOut)
	return out, err
}
