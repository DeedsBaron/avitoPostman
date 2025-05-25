package observability

import (
	"context"
)

type xAffinityContextKey struct{}

func ContextWithAffinity(ctx context.Context, affinity string) context.Context {
	return context.WithValue(ctx, xAffinityContextKey{}, affinity)
}

func getXAffinity(ctx context.Context) string {
	if value := ctx.Value(xAffinityContextKey{}); value != nil {
		return value.(string)
	}

	return ""
}
