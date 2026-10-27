package logging

import (
	"bytes"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestConsoleHandler_Format(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewConsoleHandler(&buf, "control-plane-server", slog.LevelDebug, false))

	logger.Info("Request", "method", "POST", "status", 200)

	pattern := fmt.Sprintf(
		`^\d{4}-\d{2}-\d{2}T\d{2}:\d{2}:\d{2}\.\d{3}(Z|[+-]\d{2}:\d{2})  INFO %d --- \[control-plane-server\] (.{40}) : Request method=POST status=200\n$`,
		os.Getpid(),
	)
	m := regexp.MustCompile(pattern).FindStringSubmatch(buf.String())
	if m == nil {
		t.Fatalf("line %q does not match %s", buf.String(), pattern)
	}
	if name := m[2]; name != ".b.c.i.logging.TestConsoleHandler_Format" {
		t.Fatalf("logger name = %q, want the last 40 characters of g.C.b.c.i.logging.TestConsoleHandler_Format", name)
	}
}

func TestConsoleHandler_Levels(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewConsoleHandler(&buf, "app", slog.LevelInfo, false))

	logger.Debug("hidden")
	logger.Warn("careful")
	logger.Error("failed")

	out := buf.String()
	if strings.Contains(out, "hidden") {
		t.Fatalf("debug record written below info level: %q", out)
	}
	for _, want := range []string{"  WARN ", " ERROR "} {
		if !strings.Contains(out, want) {
			t.Fatalf("output %q missing level %q", out, want)
		}
	}
}

func TestConsoleHandler_Attrs(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewConsoleHandler(&buf, "app", slog.LevelInfo, false)).
		With("request_id", "abc").
		WithGroup("rule")

	logger.Info("evaluated",
		"expression", `Rider.age > 20`,
		"error", errors.New("type mismatch"),
		slog.Group("data", "city", "Bangalore"),
		"empty", "",
	)

	want := ` : evaluated request_id=abc rule.expression="Rider.age > 20" rule.error="type mismatch" rule.data.city=Bangalore rule.empty=""` + "\n"
	if !strings.HasSuffix(buf.String(), want) {
		t.Fatalf("line %q does not end with %q", buf.String(), want)
	}
}

func TestConsoleHandler_Stack(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewConsoleHandler(&buf, "app", slog.LevelInfo, false))

	logger.Error("Request", "status", 500, StackKey, "goroutine 1 [running]:\nmain.main()\n")

	out := buf.String()
	if !strings.Contains(out, " : Request status=500\ngoroutine 1 [running]:\nmain.main()\n") || strings.HasSuffix(out, "\n\n") {
		t.Fatalf("stack not written below the line: %q", out)
	}
}

func TestConsoleHandler_Request(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewConsoleHandler(&buf, "app", slog.LevelInfo, false))

	logger.Info("Request",
		slog.Group(HttpKey, "method", "GET", "uri", "/projects?cursor=0", "status", 200, "latency", 9200*time.Microsecond),
		"remote_ip", "::1",
	)

	want := " : GET /projects?cursor=0 → 200 9.2ms remote_ip=::1\n"
	if !strings.HasSuffix(buf.String(), want) {
		t.Fatalf("line %q does not end with %q", buf.String(), want)
	}
}

func TestConsoleHandler_Color(t *testing.T) {
	var buf bytes.Buffer
	logger := slog.New(NewConsoleHandler(&buf, "app", slog.LevelInfo, true))

	logger.Warn("Request",
		slog.Group(HttpKey, "method", "GET", "uri", "/me", "status", 404, "latency", time.Millisecond),
		"error", "not found",
	)

	out := buf.String()
	for _, want := range []string{
		yellow + " WARN" + reset,
		magenta + strconv.Itoa(os.Getpid()) + reset,
		"GET /me → " + yellow + "404" + reset + " 1ms",
		red + "error=" + reset + `"not found"`,
	} {
		if !strings.Contains(out, want) {
			t.Fatalf("line %q missing %q", out, want)
		}
	}
}

func TestAbbreviateFunction(t *testing.T) {
	tests := []struct {
		function string
		want     string
	}{
		{"main.main", "main.main"},
		{"github.com/CryptoSingh1337/beacon/control-plane-server/cmd.(*App).Start.func1", "g.C.b.c.cmd.App.Start"},
		{"github.com/CryptoSingh1337/beacon/control-plane-server/internal/api/utils.LoggingMiddleware.func1", "g.C.b.c.i.a.utils.LoggingMiddleware"},
		{"github.com/CryptoSingh1337/beacon/evaluation-engine/rules.(*Rule).Evaluate", "g.C.b.e.rules.Rule.Evaluate"},
		{"github.com/CryptoSingh1337/beacon/evaluation-engine/rules.(*evaluator).VisitNumberComparison", "g.C.b.e.rules.evaluator.VisitNumberComparison"},
		{"", "main"},
	}
	for _, tt := range tests {
		t.Run(tt.function, func(t *testing.T) {
			if got := abbreviateFunction(tt.function); got != tt.want {
				t.Fatalf("abbreviateFunction(%q) = %q, want %q", tt.function, got, tt.want)
			}
		})
	}
}

func TestFitLoggerName(t *testing.T) {
	if got := fitLoggerName("short"); len(got) != loggerNameWidth || !strings.HasPrefix(got, "short ") {
		t.Fatalf("fitLoggerName(short) = %q", got)
	}
	long := strings.Repeat("a", 30) + "." + strings.Repeat("b", 20)
	if got := fitLoggerName(long); got != long[len(long)-loggerNameWidth:] {
		t.Fatalf("fitLoggerName(long) = %q", got)
	}
}
