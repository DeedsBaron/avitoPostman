package rpcprotocol

import "errors"

// ValidationError определяет пользовательскую ошибку валидации
type ValidationError struct {
	message string
}

func (e *ValidationError) Error() string {
	return e.message
}

func NewValidationError(message string) *ValidationError {
	return &ValidationError{
		message: message,
	}
}

// ServerError определяет пользовательскую ошибку сервера
type ServerError struct {
	message string
}

func (e *ServerError) Error() string {
	return e.message
}

func NewServerError(message string) *ServerError {
	return &ServerError{
		message: message,
	}
}

// IsTimeout определяет причину ошибки как таймаут.
// Примеры типов: context.DeadlineExceeded, net.Error и любые другие, с методом Timeout() bool.
func IsTimeout(err error) bool {
	var e interface {
		error
		Timeout() bool
	}
	return errors.As(err, &e) && e.Timeout()
}
