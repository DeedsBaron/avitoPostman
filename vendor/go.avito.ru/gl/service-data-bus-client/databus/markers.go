package databus

// consumerMessage is a marker interface for structures that should be threatened as
// data bus events suitable for consuming
type consumerMessage interface {
	ConsumeSchema__() string
}

// producerMessage is a marker interface for structures that should be threatened as
// data bus events suitable for consuming
type producerMessage interface {
	ProduceSchema__() string
}

func instance[T any]() T {
	var def T
	return def
}

func consumerSchema[M consumerMessage]() string {
	return instance[M]().ConsumeSchema__()
}

func producerSchema[M producerMessage]() string {
	return instance[M]().ProduceSchema__()
}
