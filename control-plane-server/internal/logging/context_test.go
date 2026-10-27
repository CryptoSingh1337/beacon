package logging

import (
	"bytes"
	"context"
	"log/slog"
	"strings"
	"testing"
)

func TestWith(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(ContextHandler{Handler: NewConsoleHandler(&buf, "app", slog.LevelInfo, false)})

	ctx := With(context.Background(), "request_id", "abc")
	logger.InfoContext(With(ctx, "user_id", 7), "Created flag", "flag_id", 3)
	logger.InfoContext(ctx, "Sent email")
	logger.Info("Starting server")

	lines := strings.Split(strings.TrimSuffix(buf.String(), "\n"), "\n")
	wants := []string{
		" : Created flag flag_id=3 request_id=abc user_id=7",
		" : Sent email request_id=abc",
		" : Starting server",
	}
	for i, want := range wants {
		if !strings.HasSuffix(lines[i], want) {
			t.Fatalf("line %q does not end with %q", lines[i], want)
		}
	}
}
