package rest

import (
	"log/slog"
	"time"

	"github.com/labstack/echo/v5"
)

func LoggingMiddleware(logger *slog.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			start := time.Now()
			err := next(c)
			if err != nil {
				// Let echo write the error response so the logged status is the real one.
				return err
			}
			response, err := echo.UnwrapResponse(c.Response())
			if err != nil {
				return err
			}
			attrs := []any{
				slog.String("method", c.Request().Method),
				slog.String("uri", c.Request().URL.Path),
				slog.Int("status", response.Status),
				slog.Duration("latency", time.Since(start)),
			}
			if c.Request().URL.RawQuery != "" {
				attrs = append(attrs, slog.String("query", c.Request().URL.RawQuery))
			}
			if err != nil {
				logger.Error("Request", append(attrs, slog.String("error", err.Error()))...)
				return nil
			}
			logger.Info("Request", attrs...)
			return nil
		}
	}
}
