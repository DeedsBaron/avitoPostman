package databus

import (
	"context"
)

// HandlerSingleFunc allows you to consume messages from the received batch one by one.
// Consuming will be continued while you return ack = true, fatalErr = nil.
//
// If you return ack = false, then current message and all after it in the batch will threaten
// as nacked. All the previous messages will be acked.
//
// This handler can not return error: it returns just ack result (true or false) for the current message
type HandlerSingleFunc[M consumerMessage] func(ctx context.Context, message M, meta MessageMeta) (ack bool)

func (h HandlerSingleFunc[M]) Handle(messages []M, metas []MessageMeta) (acks int, fatalErr error) {
	for i := range messages {
		if !h(metas[i].Context(), messages[i], metas[i]) {
			return i, nil
		}
	}

	return len(messages), nil
}
