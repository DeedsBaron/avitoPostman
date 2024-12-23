package rpcprotocol

import "context"

// Protocol определяет интерфейс протоколов передачи данных
type Protocol interface {
	// Do does RPC call.
	//	name - method name.
	//	in - input DTO.
	//	outNil - typed nil of output DTO.
	//	errNil - typed nil of error DTO or untyped nil.
	// Returns output dto and error as a ValidationError, ServerError, error DTO or a transport error.
	Do(ctx context.Context, name string, in, outNil, errNil interface{}) (out interface{}, err error)
}

type Client interface {
	// Method creates client's method.
	//	name - method name.
	//	idempotency - idempotent behavior flag.
	//	outNil - typed nil of output DTO
	//	errNil - typed nil of error DTO or untyped nil
	//	nfr - non-functional requirements.
	// Returned function returns output dto and error as a ValidationError, ServerError, error DTO or a transport error.
	Method(name string, idempotent bool, outNil, errNil, nfr interface{},
	) func(ctx context.Context, in interface{}) (out interface{}, err error)
}

type Server interface {
	// Register registers a method handler for method.
	//	name - method name.
	//	inNil - typed nil of input DTO.
	//	outNil - typed nil of output DTO.
	//	errNil - typed nil of error DTO or untyped nil.
	//	handle - handler function.
	// Handler function accepts input and output DTO, returns ValidationError, ServerError, error DTO or any other error
	// that will be interpreted as ServerError.
	Register(
		name string,
		inNil interface{},
		outNil interface{},
		errNil error,
		handler func(ctx context.Context, in, out interface{}) error,
	)
}
