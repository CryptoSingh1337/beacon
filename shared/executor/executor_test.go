package executor

import (
	"bytes"
	"context"
	"errors"
	"log/slog"
	"runtime"
	"strings"
	"sync/atomic"
	"testing"
	"time"
)

func newExecutor(t *testing.T, cfg Config) *Executor {
	t.Helper()
	e, err := New(cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return e
}

func captureLogs(t *testing.T) *bytes.Buffer {
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logs, nil)))
	t.Cleanup(func() { slog.SetDefault(previous) })
	return &logs
}

func submit(t *testing.T, e *Executor, task Task) {
	t.Helper()
	if err := e.Submit(t.Context(), task); err != nil {
		t.Fatalf("Submit: %v", err)
	}
}

func shutdown(t *testing.T, e *Executor) {
	t.Helper()
	if err := e.Shutdown(t.Context()); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
}

func TestNew_RejectsConfigsThatCannotRunTasks(t *testing.T) {
	tests := []struct {
		name string
		cfg  Config
	}{
		{"empty", Config{}},
		{"no workers", Config{QueueSize: 1, TaskTimeout: time.Second}},
		{"negative workers", Config{NoOfWorkers: -1, QueueSize: 1, TaskTimeout: time.Second}},
		{"no queue", Config{NoOfWorkers: 1, TaskTimeout: time.Second}},
		{"no task timeout", Config{NoOfWorkers: 1, QueueSize: 1}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if _, err := New(tt.cfg); err == nil {
				t.Error("New returned nil, want an error")
			}
		})
	}
}

func TestExecutor_NotCreatedWithNewReturnsErrNotCreated(t *testing.T) {
	var e Executor
	if err := e.Submit(t.Context(), func(context.Context) {}); !errors.Is(err, ErrNotCreated) {
		t.Errorf("Submit = %v, want ErrNotCreated", err)
	}
	if err := e.Shutdown(t.Context()); !errors.Is(err, ErrNotCreated) {
		t.Errorf("Shutdown = %v, want ErrNotCreated", err)
	}
}

func TestSubmit_RunsEveryTask(t *testing.T) {
	e := newExecutor(t, Config{NoOfWorkers: 4, QueueSize: 100, TaskTimeout: time.Minute})
	var sum atomic.Int64
	for n := range int64(100) {
		submit(t, e, func(context.Context) { sum.Add(n + 1) })
	}
	shutdown(t, e)
	if got := sum.Load(); got != 5050 {
		t.Errorf("sum = %d, want 5050", got)
	}
}

func TestSubmit_RejectsANilTask(t *testing.T) {
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 1, TaskTimeout: time.Minute})
	defer shutdown(t, e)
	if err := e.Submit(t.Context(), nil); !errors.Is(err, ErrNilTask) {
		t.Errorf("Submit(nil) = %v, want ErrNilTask", err)
	}
}

func TestSubmit_ReturnsErrQueueFullInsteadOfWaiting(t *testing.T) {
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 1, TaskTimeout: time.Minute})
	started := make(chan struct{})
	release := make(chan struct{})
	submit(t, e, func(context.Context) { close(started); <-release })
	<-started
	submit(t, e, func(context.Context) {})
	if err := e.Submit(t.Context(), func(context.Context) {}); !errors.Is(err, ErrQueueFull) {
		t.Errorf("Submit on a full queue = %v, want ErrQueueFull", err)
	}
	close(release)
	shutdown(t, e)
}

func TestSubmit_GivesTasksTheValuesButNotTheCancellationOfItsContext(t *testing.T) {
	type key struct{}
	ctx, cancel := context.WithCancel(context.WithValue(t.Context(), key{}, "request-1"))
	cancel()
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 1, TaskTimeout: time.Minute})
	var value any
	var err error
	if err := e.Submit(ctx, func(ctx context.Context) { value, err = ctx.Value(key{}), ctx.Err() }); err != nil {
		t.Fatalf("Submit: %v", err)
	}
	shutdown(t, e)
	if value != "request-1" {
		t.Errorf("value = %v, want request-1", value)
	}
	if err != nil {
		t.Errorf("task ctx.Err() = %v, want nil", err)
	}
}

func TestSubmit_CancelsATaskAfterTheTaskTimeout(t *testing.T) {
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 1, TaskTimeout: 10 * time.Millisecond})
	var err error
	submit(t, e, func(ctx context.Context) { <-ctx.Done(); err = ctx.Err() })
	shutdown(t, e)
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("task ctx.Err() = %v, want context.DeadlineExceeded", err)
	}
}

func TestSubmit_LogsAPanicAndKeepsWorking(t *testing.T) {
	logs := captureLogs(t)
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 2, TaskTimeout: time.Minute})
	var ran atomic.Bool
	submit(t, e, func(context.Context) { panic("boom") })
	submit(t, e, func(context.Context) { ran.Store(true) })
	shutdown(t, e)
	if !ran.Load() {
		t.Error("the task after the panic did not run")
	}
	for _, want := range []string{"Task panicked", "TestSubmit_LogsAPanicAndKeepsWorking.func1", "boom"} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("logs miss %q:\n%s", want, logs)
		}
	}
}

func TestShutdown_RunsQueuedTasksThenRefusesNewOnes(t *testing.T) {
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 5, TaskTimeout: time.Minute})
	started := make(chan struct{})
	release := make(chan struct{})
	var ran atomic.Int32
	submit(t, e, func(context.Context) { close(started); <-release; ran.Add(1) })
	<-started
	for range 5 {
		submit(t, e, func(context.Context) { ran.Add(1) })
	}
	result := make(chan error)
	go func() { result <- e.Shutdown(t.Context()) }()
	for !errors.Is(e.Submit(t.Context(), func(context.Context) {}), ErrClosed) {
		runtime.Gosched()
	}
	close(release)
	if err := <-result; err != nil {
		t.Fatalf("Shutdown: %v", err)
	}
	if got := ran.Load(); got != 6 {
		t.Errorf("ran %d tasks, want 6", got)
	}
	if err := e.Shutdown(t.Context()); err != nil {
		t.Errorf("second Shutdown: %v", err)
	}
}

func TestShutdown_CancelsRunningTasksAndDropsQueuedOnesWhenItsContextEnds(t *testing.T) {
	logs := captureLogs(t)
	e := newExecutor(t, Config{NoOfWorkers: 1, QueueSize: 2, TaskTimeout: time.Minute})
	started := make(chan struct{})
	var runningErr error
	var queuedRan atomic.Int32
	submit(t, e, func(ctx context.Context) { close(started); <-ctx.Done(); runningErr = ctx.Err() })
	<-started
	for range 2 {
		submit(t, e, func(context.Context) { queuedRan.Add(1) })
	}
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Millisecond)
	defer cancel()
	if err := e.Shutdown(ctx); !errors.Is(err, context.DeadlineExceeded) {
		t.Errorf("Shutdown = %v, want context.DeadlineExceeded", err)
	}
	<-e.drained
	if !errors.Is(runningErr, context.Canceled) {
		t.Errorf("running task ctx.Err() = %v, want context.Canceled", runningErr)
	}
	if got := queuedRan.Load(); got != 0 {
		t.Errorf("ran %d queued tasks, want 0", got)
	}
	if got := strings.Count(logs.String(), "Dropped task at shutdown"); got != 2 {
		t.Errorf("logged %d dropped tasks, want 2:\n%s", got, logs)
	}
}
