package databus

import (
	"context"
	"time"
)

// MessageMeta is an interface for Meta structure that is used in Handler.
// Meta gives access to the different message details.
type MessageMeta interface {
	// Context returns context.Context for the current message
	Context() context.Context
	// Timestamp returns time.Time when message was published to DataBus
	Timestamp() time.Time
	// Payload returns raw payload (content) of the message
	Payload() []byte
	// UnmarshalError return error if message payload was unable to be unmarshaled into message
	UnmarshalError() error
	// Source returns X-Source of the service that published current message
	Source() string
	// Schema returns name of the topic from which this message is consumed
	Schema() string
}

// Handler is the generic handler interface for the batch of the messages of type M.
// It receives list of messages and their metas.
//
// Handler returns number of acks and fatalErr.
//
// Number of acks means how much messages from the beginning of the batch must be marked as acked.
// All other messages will be threatened as nacked and will be received again.
//
// If fatalErr != nil, then consumer will stop it's consuming and return. All messages received
// in the current batch will be threatened as nacked.
//
// Usually you do not want to return fatalErr even in case of your handler errors: just return zero acks.
// Return fatalErr as non-nil ONLY if you want to stop consuming.
//
// See types HandlerSingleFunc, HandlerBatchFunc and other if you want to use just functions as a handlers
type Handler[M consumerMessage] interface {
	Handle(messages []M, metas []MessageMeta) (acks int, fatalErr error)
}
