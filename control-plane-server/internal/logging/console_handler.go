package logging

import (
	"context"
	"fmt"
	"io"
	"log/slog"
	"os"
	"runtime"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const (
	loggerNameWidth = 40
	StackKey        = "stack"
	HttpKey         = "http"
)

const (
	reset   = "\x1b[0m"
	faint   = "\x1b[2m"
	red     = "\x1b[31m"
	green   = "\x1b[32m"
	yellow  = "\x1b[33m"
	magenta = "\x1b[35m"
	cyan    = "\x1b[36m"
)

type ConsoleHandler struct {
	w      io.Writer
	mu     *sync.Mutex
	level  slog.Leveler
	color  bool
	header string
	attrs  string
	groups string
	names  *sync.Map
}

func NewConsoleHandler(w io.Writer, appName string, level slog.Leveler, color bool) *ConsoleHandler {
	h := &ConsoleHandler{w: w, mu: &sync.Mutex{}, level: level, color: color, names: &sync.Map{}}
	h.header = h.paint(magenta, strconv.Itoa(os.Getpid())) + " " + h.paint(faint, "--- ["+appName+"]")
	return h
}

func (h *ConsoleHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *ConsoleHandler) Handle(_ context.Context, r slog.Record) error {
	message := r.Message
	var attrs strings.Builder
	attrs.WriteString(h.attrs)
	var stack string
	r.Attrs(func(a slog.Attr) bool {
		switch {
		case h.groups == "" && a.Key == StackKey:
			stack = a.Value.String()
		case h.groups == "" && a.Key == HttpKey && a.Value.Kind() == slog.KindGroup:
			message = h.requestSummary(a.Value.Group())
		default:
			h.appendAttr(&attrs, h.groups, a)
		}
		return true
	})

	var b strings.Builder
	b.WriteString(h.paint(faint, r.Time.Format("2006-01-02T15:04:05.000Z07:00")))
	b.WriteByte(' ')
	b.WriteString(h.paint(levelColor(r.Level), fmt.Sprintf("%5s", r.Level.String())))
	b.WriteByte(' ')
	b.WriteString(h.header)
	b.WriteByte(' ')
	b.WriteString(h.paint(cyan, h.loggerName(r.PC)))
	b.WriteString(h.paint(faint, " :"))
	b.WriteByte(' ')
	b.WriteString(message)
	b.WriteString(attrs.String())
	b.WriteByte('\n')
	if stack != "" {
		b.WriteString(strings.TrimRight(stack, "\n"))
		b.WriteByte('\n')
	}

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *ConsoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var b strings.Builder
	b.WriteString(h.attrs)
	for _, a := range attrs {
		h.appendAttr(&b, h.groups, a)
	}
	clone := *h
	clone.attrs = b.String()
	return &clone
}

func (h *ConsoleHandler) requestSummary(attrs []slog.Attr) string {
	var method, uri, status, latency slog.Value
	for _, a := range attrs {
		switch a.Key {
		case "method":
			method = a.Value
		case "uri":
			uri = a.Value
		case "status":
			status = a.Value
		case "latency":
			latency = a.Value
		}
	}
	statusColor := ""
	if status.Kind() == slog.KindInt64 {
		statusColor = statusClassColor(status.Int64())
	}
	return fmt.Sprintf("%s %s → %s %s", method, uri, h.paint(statusColor, status.String()), latency)
}

func (h *ConsoleHandler) paint(color string, s string) string {
	if !h.color || color == "" {
		return s
	}
	return color + s + reset
}

func levelColor(level slog.Level) string {
	switch {
	case level >= slog.LevelError:
		return red
	case level >= slog.LevelWarn:
		return yellow
	case level >= slog.LevelInfo:
		return green
	}
	return faint
}

func statusClassColor(status int64) string {
	switch {
	case status >= 500:
		return red
	case status >= 400:
		return yellow
	case status >= 300:
		return cyan
	}
	return green
}

func (h *ConsoleHandler) WithGroup(name string) slog.Handler {
	if name == "" {
		return h
	}
	clone := *h
	clone.groups = h.groups + name + "."
	return &clone
}

func (h *ConsoleHandler) loggerName(pc uintptr) string {
	if name, ok := h.names.Load(pc); ok {
		return name.(string)
	}
	function := "main"
	if pc != 0 {
		frame, _ := runtime.CallersFrames([]uintptr{pc}).Next()
		function = frame.Function
	}
	name := fitLoggerName(abbreviateFunction(function))
	h.names.Store(pc, name)
	return name
}

func abbreviateFunction(function string) string {
	if function == "" {
		return "main"
	}
	dir, last := "", function
	if i := strings.LastIndex(function, "/"); i >= 0 {
		dir, last = function[:i], function[i+1:]
	}

	parts := strings.Split(last, ".")
	for len(parts) > 2 && isGeneratedName(parts[len(parts)-1]) {
		parts = parts[:len(parts)-1]
	}
	for i, p := range parts {
		parts[i] = strings.Trim(p, "(*)")
	}

	var b strings.Builder
	for segment := range strings.SplitSeq(dir, "/") {
		if segment != "" {
			b.WriteByte(segment[0])
			b.WriteByte('.')
		}
	}
	b.WriteString(strings.Join(parts, "."))
	return b.String()
}

func isGeneratedName(s string) bool {
	for _, prefix := range []string{"func", "gowrap"} {
		if rest, ok := strings.CutPrefix(s, prefix); ok && rest != "" {
			if _, err := strconv.Atoi(rest); err == nil {
				return true
			}
		}
	}
	_, err := strconv.Atoi(s)
	return err == nil
}

func fitLoggerName(name string) string {
	if len(name) > loggerNameWidth {
		return name[len(name)-loggerNameWidth:]
	}
	return name + strings.Repeat(" ", loggerNameWidth-len(name))
}

func (h *ConsoleHandler) appendAttr(b *strings.Builder, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			prefix += a.Key + "."
		}
		for _, ga := range a.Value.Group() {
			h.appendAttr(b, prefix, ga)
		}
		return
	}

	keyColor := faint
	if a.Key == "error" {
		keyColor = red
	}
	b.WriteByte(' ')
	b.WriteString(h.paint(keyColor, prefix+a.Key+"="))

	var value string
	if a.Value.Kind() == slog.KindTime {
		value = a.Value.Time().Format(time.RFC3339Nano)
	} else {
		value = a.Value.String()
	}
	if needsQuoting(value) {
		value = strconv.Quote(value)
	}
	b.WriteString(value)
}

func needsQuoting(s string) bool {
	if s == "" {
		return true
	}
	for _, r := range s {
		if r == '=' || r == '"' || unicode.IsSpace(r) || !unicode.IsPrint(r) {
			return true
		}
	}
	return false
}
