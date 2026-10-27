package logging

import (
	"log/slog"
	"os"
	"path/filepath"

	"github.com/CryptoSingh1337/beacon/control-plane-server/internal/util"
)

const appName = "control-plane-server"

// NewLogger builds the application logger and installs it as the slog default,
// which the evaluation engine logs through.
func NewLogger(debug bool, logFile string) *slog.Logger {
	level := slog.LevelInfo
	if debug {
		level = slog.LevelDebug
	}

	var handler slog.Handler = NewConsoleHandler(os.Stdout, appName, level, useColor(os.Stdout))
	if logFile != "" {
		util.MustFatal(os.MkdirAll(filepath.Dir(logFile), 0o755))
		file := util.MustFatalWithReturn(os.OpenFile(logFile, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0o644))
		fileHandler := slog.NewJSONHandler(file, &slog.HandlerOptions{Level: level}).
			WithAttrs([]slog.Attr{slog.String("app", appName), slog.Int("pid", os.Getpid())})
		handler = slog.NewMultiHandler(handler, fileHandler)
	}

	logger := slog.New(ContextHandler{Handler: handler})
	slog.SetDefault(logger)
	return logger
}
