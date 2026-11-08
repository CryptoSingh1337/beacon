package domain

import "context"

type apiKeyIdKey struct{}

type mcpKey struct{}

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

func WithMcp(ctx context.Context, mcp AuditMcp) context.Context {
	return context.WithValue(ctx, mcpKey{}, mcp)
}

func McpFrom(ctx context.Context) *AuditMcp {
	mcp, ok := ctx.Value(mcpKey{}).(AuditMcp)
	if !ok {
		return nil
	}
	return &mcp
}
