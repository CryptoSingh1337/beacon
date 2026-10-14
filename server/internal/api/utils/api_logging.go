package utils

import (
	"log"
	"log/slog"
	"os"
	"path/filepath"
	"time"

	"github.com/labstack/echo/v4"
)

const appName = "beacon-server"

var Logger *slog.Logger

func NewLogger(debug bool, logFile string) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}

	var handler slog.Handler = NewConsoleHandler(os.Stdout, appName, level)
	if logFile != "" {
		if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
			log.Fatalf("Failed to create log directory: %v", err)
		}
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			log.Fatalf("Failed to open log file: %v", err)
		}
		fileHandler := slog.NewJSONHandler(file, &slog.HandlerOptions{Level: level}).
			WithAttrs([]slog.Attr{slog.String("app", appName), slog.Int("pid", os.Getpid())})
		handler = slog.NewMultiHandler(handler, fileHandler)
	}

	Logger = slog.New(handler)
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
