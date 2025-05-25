package databus

import (
	"context"

	"go.avito.ru/gl/service-data-bus-client/internal"
)

type Producer[M producerMessage] struct {
	client ProducerClient
}

// ProducerFor returns typed version of producer for the message
//
// NOTICE: this method and Producer implementation now is EXPERIMENTAL. That means it can be changed in the
// future releases in backward incompatible form. Be ready for that. Still we are not going to change
// it without strict needs
func ProducerFor[M producerMessage](client ProducerClient) *Producer[M] {
	return &Producer[M]{
		client: client,
	}
}

// Produce messages to Data Bus
func (c *Producer[M]) Produce(ctx context.Context, messages ...M) error {
	return c.client.Produce(ctx, producerSchema[M](), internal.CastSlice[any](messages))
}
