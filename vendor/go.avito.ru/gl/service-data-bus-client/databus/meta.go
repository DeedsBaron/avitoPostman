package databus

import (
	"context"
	"time"
)

type Meta struct {
	context      context.Context
	timestamp    time.Time
	key          []byte
	payload      []byte
	unmarshalErr error
	source       string
	schema       string
}

func (m *Meta) Context() context.Context {
	return m.context
}

func (m *Meta) Timestamp() time.Time {
	return m.timestamp
}

func (m *Meta) Payload() []byte {
	return m.payload
}

func (m *Meta) UnmarshalError() error {
	return m.unmarshalErr
}

func (m *Meta) Source() string {
	return m.source
}

func (m *Meta) Schema() string {
	return m.schema
}

// Key returns original key of the message. Used only for backward compatibility with client version before 1.12
func (m *Meta) Key() []byte {
	return m.key
}
