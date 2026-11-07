package domain

import "context"

type apiKeyIdKey struct{}

func WithApiKeyId(ctx context.Context, apiKeyId uint64) context.Context {
	return context.WithValue(ctx, apiKeyIdKey{}, apiKeyId)
}

func ApiKeyIdFrom(ctx context.Context) *uint64 {
	apiKeyId, ok := ctx.Value(apiKeyIdKey{}).(uint64)
	if !ok {
		return nil
	}
	return &apiKeyId
}
