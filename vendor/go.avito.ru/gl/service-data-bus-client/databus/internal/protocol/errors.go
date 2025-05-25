package protocol

import "errors"

var ErrFatal = errors.New("fatal (non recoverable) error happened during exchange with data-bus")
