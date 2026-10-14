package utils

import (
	"log/slog"
	"os"
	"time"

	"github.com/labstack/echo/v4"
)

var Logger *slog.Logger

func NewLogger(debug bool) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}
	Logger = slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{Level: level}))
	slog.SetDefault(Logger)
	return Logger
}

func LoggingMiddleware(next echo.HandlerFunc) echo.HandlerFunc {
	return func(c echo.Context) error {
		start := time.Now()
		err := next(c)
		if err != nil {
			// Let echo write the error response so the logged status is the real one.
			c.Error(err)
		}
		attrs := []any{
			slog.String("method", c.Request().Method),
			slog.String("uri", c.Request().URL.Path),
			slog.Int("status", c.Response().Status),
			slog.Duration("latency", time.Since(start)),
		}
		if c.Request().URL.RawQuery != "" {
			attrs = append(attrs, slog.String("query", c.Request().URL.RawQuery))
		}
		if err != nil {
			Logger.Error("Request", append(attrs, slog.String("error", err.Error()))...)
			return nil
		}
		Logger.Info("Request", attrs...)
		return nil
	}
}
