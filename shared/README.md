# Shared

Go packages that more than one Beacon module uses. The module is `github.com/CryptoSingh1337/beacon/shared`, and the
root `go.work` links it, so a change here is picked up without publishing a version.

## Executor

`executor` runs work in the background. A request hands it something slow, such as sending an email, and returns
without waiting for it.

An executor has a queue and a fixed number of workers. A task you submit waits in the queue until a worker is free,
then that worker runs it. A task is a `func(ctx context.Context)`, so it returns nothing and nobody waits for it: when
it fails, it has to log the failure itself. Pass its arguments by capturing them in a closure.

```go
import "github.com/CryptoSingh1337/beacon/shared/executor"

tasks, err := executor.New(executor.Config{NoOfWorkers: 4, QueueSize: 64, TaskTimeout: 30 * time.Second})
if err != nil {
	return err
}

err = tasks.Submit(ctx, func(ctx context.Context) {
	if err := mailer.SendWelcome(ctx, user); err != nil {
		slog.ErrorContext(ctx, "Failed to send welcome email", "user_id", user.Id, "error", err)
	}
})
if err != nil {
	slog.ErrorContext(ctx, "Failed to queue welcome email", "user_id", user.Id, "error", err)
}
```

### When to use it

Use it for work whose result the caller doesn't need, such as a notification or a cleanup. Don't use it when:

- **The caller needs the result.** Beacon tells the caller when an email fails to send, so an email whose outcome the
  response reports, such as an invitation's, is sent in the request.
- **The work must survive a restart.** The queue lives in memory, so a crash or a redeploy loses the tasks in it.

### How a task runs

1. **`Submit` queues the task and returns at once.** It never waits. When the queue is full it returns `ErrQueueFull`
   and the task won't run, so decide what to do instead: log it, do the work in the request, or tell the caller.
2. **A free worker picks it up.** Workers take tasks off the queue in the order they were submitted, but with more than
   one worker, tasks can run and finish in any order.
3. **The task gets its own `ctx`.** It keeps the values of the `ctx` you passed to `Submit`, so its log lines still
   carry the request's `request_id` and `user_id`. It isn't canceled when the request ends, because the task usually
   runs after the response is sent. It is canceled after `TaskTimeout`, so pass it to every call that can block, such
   as HTTP, SMTP or the database. A task that ignores its `ctx` can hold a worker forever.
4. **A panic stays inside the task.** The executor logs it with `slog.ErrorContext`, with the task's name and stack,
   and the worker moves on to the next task. For a closure the name is the function that created it, such as
   `InviteMember.func1`.

### Shutting down

Call `Shutdown` when the server stops, after the HTTP server has stopped taking requests, so no handler still running
gets `ErrClosed`:

```go
shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
defer cancel()
err := tasks.Shutdown(shutdownCtx)
```

1. **It stops taking tasks.** From then on `Submit` returns `ErrClosed`.
2. **It finishes the queue.** The workers run every task already queued, and `Shutdown` returns `nil` when they're
   done.
3. **It gives up when its `ctx` ends.** It cancels the `ctx` of the tasks still running, drops the tasks still queued
   with a `Dropped task at shutdown` warning for each, and returns `ctx.Err()` without waiting any longer.

Calling `Shutdown` again is safe: it waits again.

### Settings

| Field         | What it sets                                                                     | Rule       |
|---------------|----------------------------------------------------------------------------------|------------|
| `NoOfWorkers` | How many tasks run at the same time                                              | At least 1 |
| `QueueSize`   | How many tasks can wait for a worker; past that, `Submit` returns `ErrQueueFull` | At least 1 |
| `TaskTimeout` | How long one task may run before its `ctx` is canceled                           | Above 0    |

`New` returns an error when a setting breaks its rule.

### Errors

| Error           | Returned by            | When                                                     |
|-----------------|------------------------|----------------------------------------------------------|
| `ErrQueueFull`  | `Submit`               | The queue is full. The task won't run                    |
| `ErrClosed`     | `Submit`               | `Shutdown` has started                                   |
| `ErrNilTask`    | `Submit`               | The task is `nil`                                        |
| `ErrNotCreated` | `Submit`, `Shutdown`   | The executor was declared directly instead of with `New` |

### Architecture

```
  Submit(ctx, task)
        │   ErrClosed once Shutdown has started, ErrQueueFull when no slot is free
        ▼
  ┌───────────────────────────────────────┐
  │  queue: chan job, QueueSize slots     │   job = the task + the values of Submit's ctx
  └───────────────────────────────────────┘
        │             │             │
        ▼             ▼             ▼
   ┌──────────┐  ┌──────────┐  ┌──────────┐
   │ worker 1 │  │ worker 2 │  │ worker N │   NoOfWorkers goroutines, one task at a time each
   └──────────┘  └──────────┘  └──────────┘
        │
        ▼
   task(ctx)   a panic is recovered; ctx ends after TaskTimeout, or when Shutdown gives up
```

| Part                      | Type                              | Role                                           |
|---------------------------|-----------------------------------|------------------------------------------------|
| `queue`                   | `chan job` with `QueueSize` slots | Holds submitted tasks, first in, first out     |
| Workers                   | `NoOfWorkers` goroutines          | Each loops over `queue`, one task at a time    |
| `closeMu`, `closed`       | `sync.RWMutex`, `bool`            | Keep `Submit` from sending on a closed `queue` |
| `tasksCtx`, `cancelTasks` | Context and its cancel function   | Canceled when `Shutdown` gives up              |
| `drained`                 | `chan struct{}`                   | Closed once every worker has exited            |

A task's `ctx` is built in `run` from three sources: the values of `Submit`'s `ctx` (`context.WithoutCancel`), a
`TaskTimeout` deadline (`context.WithTimeout`) and the executor's shutdown (`context.AfterFunc(tasksCtx, cancel)`).

`Shutdown` takes the write lock, sets `closed` and closes `queue`, then waits for `drained` or its own `ctx`. When the
`ctx` ends first, it calls `cancelTasks` and empties `queue` itself, logging each task it drops. Workers check
`tasksCtx` before each task, so from then on they drop tasks too.

### Design decisions

- **A fixed pool of workers, not a goroutine per task.** It caps how many tasks run at once, so a burst can't open
  hundreds of database connections or SMTP sessions, or pile up goroutines without limit.
- **A buffered channel is the queue.** A channel is already a safe first-in, first-out queue between goroutines, so
  the executor needs no queue type or lock of its own for it.
- **The queue is bounded.** That caps memory. A full queue means tasks arrive faster than they finish, and it's
  better to say so at once than to let a backlog grow until the process runs out of memory.
- **`Submit` fails fast with `ErrQueueFull` instead of waiting.** A request must never stall behind slow background
  work. A `Submit` that waits until its `ctx` ends would still hold a request for up to the control plane's 60-second
  write timeout. The caller knows best what to do with work that didn't fit.
- **A task is a `func(ctx context.Context)` closure.** The compiler checks its arguments where it is written. A
  handler with a list of `reflect.Value` arguments could only be checked at run time, by reflection code.
- **A task returns nothing.** Nobody waits to read a result, so a returned error would be dropped silently. Making the
  task log its own failure keeps the failure visible.
- **The task's `ctx` keeps `Submit`'s values but not its cancellation.** A request's `ctx` is canceled as soon as the
  handler returns, usually before the task runs, so every call the task made with it would fail. Its values are kept
  so the task's log lines carry the request's `request_id` and `user_id`.
- **Every task has a timeout, and `TaskTimeout` is required.** Without one, a call that hangs holds its worker
  forever, and once every worker is stuck nothing else runs. No default suits every caller, so `New` asks for one.
- **`context.AfterFunc` links the task's `ctx` to the executor.** A `ctx` has one parent, here the one carrying
  `Submit`'s values. `AfterFunc` adds the executor's shutdown as a second way to cancel it, with no goroutine waiting
  for each task.
- **A read-write lock guards closing the queue.** Sending on a closed channel panics. `Submit` sends under the read
  lock, so many `Submit`s run at once, and `Shutdown` closes the queue under the write lock, so a send and the close
  never overlap. `Submit` never waits, so it holds the lock only for a moment. A task `Submit` accepted is already in
  the queue when it closes, so it still runs, or is logged as dropped if `Shutdown` gives up.
- **Closing the queue is what stops the workers.** A `range` over a closed channel still returns everything left in it
  before it ends, so the workers finish the queue and exit, with no separate stop signal.
- **`Shutdown` takes a `ctx`, like `http.Server.Shutdown`.** The caller decides how long shutdown may take, such as
  the time the platform allows before it kills the process. Waiting without a limit could outlast that, and returning
  at once would throw the queue away.
- **When `Shutdown` gives up, it logs each dropped task.** Both `Shutdown` and the workers empty the queue, and a
  channel hands each task to exactly one receiver, so every task is either run or logged as dropped, never both and
  never neither. Each warning carries its request's attributes, so you can tell which work was lost.
- **One goroutine closes `drained` when the workers exit.** Every `Shutdown` call waits on that channel, so calling it
  again starts no new goroutine.
- **Workers recover panics.** A panic in any goroutine crashes the whole process, so one bad task would take the API
  down with it.
- **Task names come from `runtime.FuncForPC`.** A closure has no name of its own, but the runtime knows the function it
  was written in. The name is looked up only to log a panic or a drop, so `Submit` pays nothing for it.
- **`New` checks the settings and returns an error.** Each zero value breaks in its own way: no workers means nothing
  runs, no queue slots mean every `Submit` fails unless a worker happens to be idle, and no timeout brings back hung
  workers. Failing at startup beats failing on the first task.
- **Methods return `ErrNotCreated` on an executor not made by `New`.** Its channels are `nil`, so without the check
  `Submit` would wrongly report `ErrQueueFull` and `Shutdown` would panic closing a `nil` channel.
- **The queue lives in memory.** It needs no table, no polling and no recovery on startup, which keeps the executor
  small. The cost is that a crash or a redeploy loses queued tasks, so work that must happen belongs in the database
  instead, such as a table of pending emails that a job sends.
