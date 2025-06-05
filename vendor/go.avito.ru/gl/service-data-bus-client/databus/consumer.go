package databus

import (
	"context"

	"go.avito.ru/gl/service-data-bus-client/internal"
)

type Consumer[M consumerMessage] struct {
	client  ConsumerClient
	handler Handler[M]
}

// ConsumerOf returns an instance of Consumer for the given message. Message must implement consumerMessage
// marking interface. Generally that are messages generated from Brief using `avito codegen` command.
//
// NOTICE: this method and Consumer implementation now is EXPERIMENTAL. That means it can be changed in the
// future releases in backward incompatible form. Be ready for that. Still we are not going to change
// it without strict needs
func ConsumerOf[M consumerMessage](client ConsumerClient, handler Handler[M]) *Consumer[M] {
	return &Consumer[M]{
		client:  client,
		handler: handler,
	}
}

// Run starts consuming of the events.
//
// This method is blocking: it will not return until given context.Context won't be canceled
// or inner Handler won't return an error.
func (c *Consumer[M]) Run(ctx context.Context) error {
	return c.client.Consume(ctx, consumerSchema[M](), instance[M](), func(messages []any, metas []any) (int, error) {
		return c.handler.Handle(internal.CastSlice[M](messages), internal.CastSlice[MessageMeta](metas))
	})
}

// RunAsync starts consuming of the events.
//
// This method is not blocking: it will return immediately, while running consumption in the background.
// Consuming will stop if you cancel given context or if Handler returns an error.
//
// Method returns channel, that will receive error (or nil) when consumption will stop.
//
// To wait for the consumption use the following pattern:
//
//	wait := ConsumerOf[*MyEvent](client, handler).RunAsync(ctx)
//	err := <-wait
func (c *Consumer[M]) RunAsync(ctx context.Context) <-chan error {
	waitCh := make(chan error, 1)

	go func() {
		defer close(waitCh)

		waitCh <- c.Run(ctx)
	}()

	return waitCh
}

// Func returns function that later could be used to perform consumption of the events.
//
// Usually this method is useful if you want to use something like errgroup.Group to handle multiple
// consumers at once
func (c *Consumer[M]) Func(ctx context.Context) func() error {
	return func() error {
		return c.Run(ctx)
	}
}
