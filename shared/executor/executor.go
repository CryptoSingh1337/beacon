package executor

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"reflect"
	"runtime"
	"runtime/debug"
	"sync"
	"time"
)

var (
	ErrClosed     = errors.New("executor is closed")
	ErrQueueFull  = errors.New("executor queue is full")
	ErrNilTask    = errors.New("task is nil")
	ErrNotCreated = errors.New("executor was not created with New")
)

type Task func(ctx context.Context)

type Config struct {
	NoOfWorkers int
	QueueSize   int
	TaskTimeout time.Duration
}

type Executor struct {
	queue       chan job
	taskTimeout time.Duration
	closeMu     sync.RWMutex
	closed      bool
	drained     chan struct{}
	tasksCtx    context.Context
	cancelTasks context.CancelFunc
}

type job struct {
	ctx  context.Context
	task Task
}

func New(cfg Config) (*Executor, error) {
	switch {
	case cfg.NoOfWorkers < 1:
		return nil, fmt.Errorf("executor needs at least 1 worker, got %d", cfg.NoOfWorkers)
	case cfg.QueueSize < 1:
		return nil, fmt.Errorf("executor queue size must be at least 1, got %d", cfg.QueueSize)
	case cfg.TaskTimeout <= 0:
		return nil, fmt.Errorf("executor task timeout must be positive, got %v", cfg.TaskTimeout)
	}
	tasksCtx, cancelTasks := context.WithCancel(context.Background())
	e := &Executor{
		queue:       make(chan job, cfg.QueueSize),
		taskTimeout: cfg.TaskTimeout,
		drained:     make(chan struct{}),
		tasksCtx:    tasksCtx,
		cancelTasks: cancelTasks,
	}
	var workers sync.WaitGroup
	for range cfg.NoOfWorkers {
		workers.Go(e.work)
	}
	go func() {
		workers.Wait()
		close(e.drained)
	}()
	return e, nil
}

func (e *Executor) Submit(ctx context.Context, task Task) error {
	if e.queue == nil {
		return ErrNotCreated
	}
	if task == nil {
		return ErrNilTask
	}
	e.closeMu.RLock()
	defer e.closeMu.RUnlock()
	if e.closed {
		return ErrClosed
	}
	select {
	case e.queue <- job{ctx: context.WithoutCancel(ctx), task: task}:
		return nil
	default:
		return ErrQueueFull
	}
}

func (e *Executor) Shutdown(ctx context.Context) error {
	if e.queue == nil {
		return ErrNotCreated
	}
	e.closeMu.Lock()
	if !e.closed {
		e.closed = true
		close(e.queue)
	}
	e.closeMu.Unlock()
	select {
	case <-e.drained:
		return nil
	case <-ctx.Done():
	}
	e.cancelTasks()
	for j := range e.queue {
		drop(j)
	}
	return ctx.Err()
}

func (e *Executor) work() {
	for j := range e.queue {
		if e.tasksCtx.Err() != nil {
			drop(j)
			continue
		}
		e.run(j)
	}
}

func (e *Executor) run(j job) {
	ctx, cancel := context.WithTimeout(j.ctx, e.taskTimeout)
	defer cancel()
	stop := context.AfterFunc(e.tasksCtx, cancel)
	defer stop()
	defer func() {
		if r := recover(); r != nil {
			slog.ErrorContext(j.ctx, "Task panicked", "task", taskName(j.task), "panic", r,
				"stack", string(debug.Stack()))
		}
	}()
	j.task(ctx)
}

func drop(j job) {
	slog.WarnContext(j.ctx, "Dropped task at shutdown", "task", taskName(j.task))
}

func taskName(task Task) string {
	return runtime.FuncForPC(reflect.ValueOf(task).Pointer()).Name()
}
