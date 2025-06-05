package observability

import (
	"context"
)

type Logger interface {
	Error(ctx context.Context, args ...interface{})

	WithError(ctx context.Context, err error) context.Context
}
