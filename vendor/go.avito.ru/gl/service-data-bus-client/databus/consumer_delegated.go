package databus

import (
	"context"
)

type ConsumerDelegated[M consumerMessage] struct {
	client ConsumerClient
}

// ConsumerDelegatedOf returns an instance of ConsumerDelegated for the given message. Message must implement consumerMessage
// marking interface. Generally that are messages generated from Brief using `avito codegen` command.
//
// Difference of this consumer is that handler is passed later: when you call Run or RunAsync methods.
// That is why it is delegated: it delegates actual handler to the future user of returned instance.
//
// NOTICE: this method and Consumer implementation now is EXPERIMENTAL. That means it can be changed in the
// future releases in backward incompatible form. Be ready for that. Still we are not going to change
// it without strict needs
func ConsumerDelegatedOf[M consumerMessage](client ConsumerClient) *ConsumerDelegated[M] {
	return &ConsumerDelegated[M]{
		client: client,
	}
}

// Run starts consuming of the events.
//
// This method is blocking: it will not return until given context.Context won't be canceled
// or inner Handler won't return an error.
func (c *ConsumerDelegated[M]) Run(ctx context.Context, handler Handler[M]) error {
	return ConsumerOf[M](c.client, handler).Run(ctx)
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
func (c *ConsumerDelegated[M]) RunAsync(ctx context.Context, handler Handler[M]) <-chan error {
	return ConsumerOf[M](c.client, handler).RunAsync(ctx)
}

// Func returns function that later could be used to perform consumption of the events.
//
// Usually this method is useful if you want to use something like errgroup.Group to handle multiple
// consumers at once
func (c *ConsumerDelegated[M]) Func(ctx context.Context, handler Handler[M]) func() error {
	return ConsumerOf[M](c.client, handler).Func(ctx)
}
