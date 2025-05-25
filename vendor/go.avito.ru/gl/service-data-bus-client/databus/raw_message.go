package databus

import (
	"go.avito.ru/gl/service-data-bus-client/databus/internal/protocol/produce"
)

// RawMessage can be used to send key, payload and other fields directly to databus without requirement
// of creation DTO model. It can be used in several low level cases, like in the PGK sidecar container.
// Use this message ONLY if you clearly understand why you need it
type RawMessage struct {
	Key     []byte
	Payload []byte
	Context RawContext
}

type RawContext struct {
	RequestID string
	Route     string
	Trace     string
	Abc       string
	Locale    string
	Region    string
}

func (r *RawMessage) toPublishMessage() produce.Message {
	return produce.Message{
		Key:     r.Key,
		Payload: r.Payload,
		Context: produce.Context{
			RequestID: r.Context.RequestID,
			Route:     r.Context.Route,
			Trace:     r.Context.Trace,
			Abc:       r.Context.Abc,
			Locale:    r.Context.Locale,
			Region:    r.Context.Region,
		},
	}
}
