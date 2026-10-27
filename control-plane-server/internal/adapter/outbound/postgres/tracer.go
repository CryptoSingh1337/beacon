package postgres

import (
	"context"
	"log/slog"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
)

const slowQueryThreshold = 500 * time.Millisecond

type queryKey struct{}

type tracedQuery struct {
	sql   string
	start time.Time
}

type queryTracer struct{}

func (queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	return context.WithValue(ctx, queryKey{}, tracedQuery{sql: data.SQL, start: time.Now()})
}

func (queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	query, ok := ctx.Value(queryKey{}).(tracedQuery)
	if !ok {
		return
	}
	duration := time.Since(query.start)
	level := slog.LevelDebug
	message := "Query"
	if duration >= slowQueryThreshold {
		level = slog.LevelWarn
		message = "Slow query"
	}
	if !slog.Default().Enabled(ctx, level) {
		return
	}
	attrs := []slog.Attr{
		slog.String("sql", strings.Join(strings.Fields(query.sql), " ")),
		slog.Duration("duration", duration),
		slog.Int64("rows", data.CommandTag.RowsAffected()),
	}
	if data.Err != nil {
		attrs = append(attrs, slog.String("error", data.Err.Error()))
	}
	slog.LogAttrs(ctx, level, message, attrs...)
}
