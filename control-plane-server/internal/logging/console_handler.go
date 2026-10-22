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

const loggerNameWidth = 40

type ConsoleHandler struct {
	w      io.Writer
	mu     *sync.Mutex
	level  slog.Leveler
	header string
	attrs  string
	groups string
	names  *sync.Map
}

func NewConsoleHandler(w io.Writer, appName string, level slog.Leveler) *ConsoleHandler {
	return &ConsoleHandler{
		w:      w,
		mu:     &sync.Mutex{},
		level:  level,
		header: fmt.Sprintf("%d --- [%s]", os.Getpid(), appName),
		names:  &sync.Map{},
	}
}

func (h *ConsoleHandler) Enabled(_ context.Context, level slog.Level) bool {
	return level >= h.level.Level()
}

func (h *ConsoleHandler) Handle(_ context.Context, r slog.Record) error {
	var b strings.Builder
	b.WriteString(r.Time.Format("2006-01-02T15:04:05.000Z07:00"))
	fmt.Fprintf(&b, " %5s ", r.Level.String())
	b.WriteString(h.header)
	b.WriteByte(' ')
	b.WriteString(h.loggerName(r.PC))
	b.WriteString(" : ")
	b.WriteString(r.Message)
	b.WriteString(h.attrs)
	r.Attrs(func(a slog.Attr) bool {
		appendAttr(&b, h.groups, a)
		return true
	})
	b.WriteByte('\n')

	h.mu.Lock()
	defer h.mu.Unlock()
	_, err := io.WriteString(h.w, b.String())
	return err
}

func (h *ConsoleHandler) WithAttrs(attrs []slog.Attr) slog.Handler {
	var b strings.Builder
	b.WriteString(h.attrs)
	for _, a := range attrs {
		appendAttr(&b, h.groups, a)
	}
	clone := *h
	clone.attrs = b.String()
	return &clone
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

func appendAttr(b *strings.Builder, prefix string, a slog.Attr) {
	a.Value = a.Value.Resolve()
	if a.Equal(slog.Attr{}) {
		return
	}
	if a.Value.Kind() == slog.KindGroup {
		if a.Key != "" {
			prefix += a.Key + "."
		}
		for _, ga := range a.Value.Group() {
			appendAttr(b, prefix, ga)
		}
		return
	}

	b.WriteByte(' ')
	b.WriteString(prefix)
	b.WriteString(a.Key)
	b.WriteByte('=')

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
