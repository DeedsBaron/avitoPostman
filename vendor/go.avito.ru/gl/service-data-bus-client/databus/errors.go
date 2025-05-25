package databus

import "errors"

var (
	ErrClientClosed = errors.New("client is closed")
	ErrDataBusError = errors.New("error from databus received")

	// Deprecated: ErrQueuesError was added by mistake, use ErrDataBusError
	ErrQueuesError = ErrDataBusError
)
