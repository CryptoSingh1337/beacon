package logging

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/CryptoSingh1337/beacon/server/internal/util"
)

const appName = "beacon-server"

// NewLogger builds the application logger and installs it as the slog default,
// which the evaluation engine logs through.
func NewLogger(debug bool, logFile string) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}

	var handler slog.Handler = NewConsoleHandler(os.Stdout, appName, level)
	if logFile != "" {
		if err := os.MkdirAll(filepath.Dir(logFile), 0o755); err != nil {
			util.MustFatal(err)
		}
		file, err := os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644)
		if err != nil {
			util.MustFatal(err)
		}
		fileHandler := slog.NewJSONHandler(file, &slog.HandlerOptions{Level: level}).
			WithAttrs([]slog.Attr{slog.String("app", appName), slog.Int("pid", os.Getpid())})
		handler = slog.NewMultiHandler(handler, fileHandler)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)
	return logger
}
