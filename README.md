# Beacon

Beacon is a feature flag platform written in Go. You define feature flags, attach rules that decide who each flag is
on for, and change either one at any time. Services read flags through the Beacon SDK, and every change reaches them
automatically over Server-Sent Events (SSE), with no redeploy or restart.

Rules are boolean expressions over the data a service passes in, for example:

```
Rider.city == "BANGALORE" and Rider.age > 20
```

## How it works

```
  ┌──────────┐  create / update     ┌─────────────────┐   SSE: flag and rule changes   ┌───────────────────┐
  │  User    │ ───────────────────▶ │  Beacon server  │ ─────────────────────────────▶ │  Service + SDK    │
  └──────────┘  flags and rules     └─────────────────┘                                │  (local cache)    │
                                                                                       └───────────────────┘
                                                                                         evaluates rules
                                                                                         in-process
```

1. **Manage flags.** A user creates a feature flag and defines the rules that turn it on, such as enabling a feature
   only for riders in one city.
2. **Distribute changes.** When a flag or rule changes, the server pushes the update over an SSE stream to every
   connected service.
3. **Evaluate in the service.** The SDK keeps the latest flags and compiled rules in memory and evaluates them
   locally against the service's own data. Checking a flag needs no network call, and a service keeps working with
   its last known flags if it loses its connection to the server.

The rule compiler and evaluator live in `evaluation-engine/`, so the server and the SDK evaluate rules the same way.

## Status

| Component                          | State                                         |
|------------------------------------|-----------------------------------------------|
| Rule language, compiler, evaluator | Done (`evaluation-engine`)                    |
| HTTP server                        | Done, with health check and `POST /evaluate`  |
| Flag and rule management API       | Planned                                       |
| SSE update stream                  | Planned                                       |
| Service SDK                        | Planned                                       |

## Repository layout

| Path                 | Description                                                                                           |
|----------------------|-------------------------------------------------------------------------------------------------------|
| `evaluation-engine/` | Rule grammar, generated parser, compiler and evaluator. See its [README](evaluation-engine/README.md) |
| `server/`            | HTTP API built on [Echo](https://echo.labstack.com/)                                                  |

Each directory is its own Go module. The `go.work` file at the root links them for local development, so changes in
one module are picked up by the others without publishing a version.

`evaluation-engine` is a library. Its only public package is the module root, and everything else, including the
compiler, evaluator and generated parser, is under `internal/`. Other modules import it as:

```go
import evalengine "github.com/CryptoSingh1337/beacon/evaluation-engine"
```

### Server architecture

The server uses the ports and adapters (hexagonal) pattern. All paths below are relative to `server/`.

| Path                                      | Role                                                                             |
|-------------------------------------------|----------------------------------------------------------------------------------|
| `cmd/`                                    | Composition root: builds dependencies, services and adapters and connects them   |
| `internal/core/domain/`                   | Domain types and errors                                                          |
| `internal/core/port/`                     | Inbound ports that adapters call, and outbound ports that core depends on        |
| `internal/core/service/`                  | Implementations of the inbound ports                                             |
| `internal/adapter/inbound/rest/`          | Echo server, routes and middleware                                               |
| `internal/adapter/inbound/rest/handlers/` | Handlers, request and response types, and domain error to HTTP status mapping    |
| `internal/adapter/outbound/`              | Implementations of outbound ports, such as repositories (none yet)               |

`cmd/init.go` connects the layers, and dependencies only flow one way:

```
outbound adapters, engine ──▶ service.Dependencies ──▶ service.New ──▶ port.Services ──▶ rest.NewServer
```

- `service.Dependencies` holds everything services need: the engine now, and repositories and other outbound ports
  later.
- `service.New` passes each service only the dependencies it needs and returns them together as `port.Services`.
- `port.Services` holds every inbound port. Inbound adapters take this one value, so adding a service never changes
  their constructors.
- `rest/routes.go` is the single list of HTTP routes.

Two rules keep the layers apart: code under `internal/core/` never imports an adapter, `config`, `logging` or Echo,
and adapters depend on `port` interfaces, never on `service` types. To check, run these in `server/`; they print
nothing when the rules hold:

```sh
go list -deps ./internal/core/... | grep -E 'server/internal/(adapter|config|logging)|labstack'
go list -deps ./internal/adapter/... | grep 'server/internal/core/service'
```

The evaluation engine is domain logic with no I/O, so core services call it directly instead of through a port. They
translate its errors into `domain` errors, so adapters depend only on core.

#### Adding a service

1. Define its interface in `internal/core/port/inbound.go` and add a field for it to `port.Services`.
2. Implement it in `internal/core/service/`, with a constructor that takes only what this service uses.
3. Construct it in `service.New` from the fields of `Dependencies`.
4. Add a handler in `internal/adapter/inbound/rest/handlers/` and register its routes in `rest/routes.go`. If the
   service returns new domain errors, map them to status codes in `handlers/errors.go`.

#### Adding a repository

1. Define its interface in `internal/core/port/outbound.go`, using `domain` types only.
2. Implement it in `internal/adapter/outbound/<technology>/`, for example `postgres/`. Translate driver errors, such
   as `sql.ErrNoRows`, into `domain` errors so core never sees them.
3. Add a field for it to `service.Dependencies` and pass it to the services that use it in `service.New`.
4. Construct it in `cmd/init.go`. If it holds a resource such as a connection pool, close it in `App.Stop` after the
   HTTP server has shut down.

## Rule language

```
Rider.age > 20 and Rider.age < 60
(Rider.age > 20 or Rider.age < 18) and Rider.active == "true"
Rider.address.city == "BANGALORE" and not(Rider.gender == "MALE")
Rider.city in one of ["BANGALORE", "DELHI"] and Rider.tags in all of ["vip", "new"]
```

- **Identifiers**: dotted paths into the input data, e.g. `Rider.address.city`.
- **Numeric comparisons**: `>`, `<`, `>=`, `<=`, `==` against a number literal (`20`, `-5`, `20.5`).
- **String comparisons**: `==` against a double-quoted string literal. Escapes such as `\"` are supported.
- **Membership**: `in one of [...]` is true when the value equals any element of the list. `in all of [...]` is true
  when the value is an array that contains every element of the list, in any order. A list holds only numbers or only
  strings.
- **Logical operators**: `and`, `or`, and `not(...)`. `not` always requires parentheses.
- **Grouping**: parentheses.

Precedence from highest to lowest is `not` / parentheses, then `and`, then `or`.

The full grammar is in [`evaluation-engine/internal/parser/Rule.g4`](evaluation-engine/internal/parser/Rule.g4).

### Usage

```go
engine := evalengine.NewEngine()

ok, err := engine.Evaluate(`Rider.city == "Bangalore" and Rider.age > 20`, map[string]any{
	"Rider": map[string]any{"city": "Bangalore", "age": 40},
})
// ok == true
```

`Evaluate` compiles the expression on every call. It returns an error wrapping `evalengine.ErrSyntax` if the
expression has a syntax error, `evalengine.ErrUnknownIdentifier` if an identifier is missing from the data, or
`evalengine.ErrTypeMismatch` if a value has the wrong type for the comparison.

## Getting started

### Prerequisites

- Go 1.27+
- Java 11+. This is only needed to regenerate the parser.

### Evaluation engine

```sh
cd evaluation-engine
go test ./...
```

The engine logs compilation and evaluation details at debug level through the default `slog` logger. It never
configures logging; the application that imports it does.

#### Benchmarks

The latest benchmark results are in [`evaluation-engine/benchmark/report.md`](evaluation-engine/benchmark/report.md).
To run the benchmarks and update that report:

```sh
cd evaluation-engine
go run ./cmd/benchreport
```

#### Regenerating the parser

After changing `Rule.g4`, run:

```sh
cd evaluation-engine/internal/parser
go generate
```

This runs the vendored ANTLR jar in `evaluation-engine/third_party/antlr/`.

### Server

```sh
cd server
go run ./cmd
```

The server listens on `0.0.0.0:8080` by default. Check it with:

```sh
curl localhost:8080/healthz
```

#### Evaluating a rule

`POST /evaluate` compiles a rule and evaluates it against the given data:

```sh
curl -X POST localhost:8080/evaluate \
  -H 'Content-Type: application/json' \
  -d '{"rule": "Rider.city == \"Bangalore\" and Rider.age > 20", "data": {"Rider": {"city": "Bangalore", "age": 40}}}'
```

```json
{"data": {"result": true}, "error": null}
```

| Status | When                                                                          |
|--------|-------------------------------------------------------------------------------|
| `200`  | The rule was evaluated; `data.result` holds the outcome                       |
| `400`  | The body is not valid JSON, `rule` is missing, or the rule has a syntax error |
| `422`  | An identifier is missing from `data`, or a value has the wrong type           |

On error, `data` is `null` and `error.message` describes the problem.

#### Configuration

When `GO_ENV=PROD`, settings are read from environment variables. Otherwise they are read from a `.env` file in
the working directory, if one exists.

| Variable      | Default           | Description                                   |
|---------------|-------------------|-----------------------------------------------|
| `SERVER_ADDR` | `0.0.0.0`         | Address to bind                               |
| `SERVER_PORT` | `8080`            | Port to listen on                             |
| `DEBUG_MODE`  | `false`           | Enable debug-level logging                    |
| `LOG_FILE`    | `logs/server.log` | JSON log file. Only used when `GO_ENV=PROD`   |

#### Logging

Console logs use the Spring Boot layout:

```
2026-10-15T02:11:30.259+05:30  INFO 19896 --- [beacon-server] g.C.b.s.i.a.i.rest.LoggingMiddleware     : Request method=POST uri=/evaluate status=200 latency=1.058ms
```

The logger name is the calling function, with its package path abbreviated to one letter per segment. When
`GO_ENV=PROD`, the same records are also appended to `LOG_FILE` as JSON lines. File logging is never enabled in
local development.
