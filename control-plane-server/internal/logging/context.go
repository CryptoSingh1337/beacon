package logging

import (
	"context"
	"log/slog"
	"slices"
)

type argsKey struct{}

func With(ctx context.Context, args ...any) context.Context {
	existing, _ := ctx.Value(argsKey{}).([]any)
	return context.WithValue(ctx, argsKey{}, slices.Concat(existing, args))
}

type ContextHandler struct {
	slog.Handler
}

func (h ContextHandler) Handle(ctx context.Context, r slog.Record) error {
	if args, ok := ctx.Value(argsKey{}).([]any); ok {
		r = r.Clone()
		r.Add(args...)
	}
	return h.Handler.Handle(ctx, r)
}

func (h ContextHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	return ContextHandler{Handler: h.Handler.WithAttrs(attrs)}
}

func (h ContextHandler) WithGroup(name string) slog.Handler {
	return ContextHandler{Handler: h.Handler.WithGroup(name)}
}
