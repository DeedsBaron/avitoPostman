package databus

// HandlerBatchFunc is an adapter to allow the use of
// ordinary functions as Handler type.
//
// See description for the Handler type for the definition of the parameters
type HandlerBatchFunc[M consumerMessage] func(messages []M, metas []MessageMeta) (acks int, fatalErr error)

func (h HandlerBatchFunc[M]) Handle(messages []M, metas []MessageMeta) (acks int, fatalErr error) {
	return h(messages, metas)
}
