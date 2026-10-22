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

## Rule language

```
Rider.age > 20 and Rider.age < 60
(Rider.age > 20 or Rider.age < 18) and Rider.active == "true"
Rider.address.city == "BANGALORE" and not(Rider.gender == "MALE")
Rider.city in one of ["BANGALORE", "DELHI"] and Rider.tags in all of ["vip", "new"]
```

Rules compare dotted paths into the data against numbers and strings, test membership with `in one of` and
`in all of`, and combine conditions with `and`, `or` and `not(...)`. The full language is described in the
[evaluation engine README](evaluation-engine/README.md#rule-language).

## Status

| Component                          | State                                                   |
|------------------------------------|---------------------------------------------------------|
| Rule language, compiler, evaluator | Done (`evaluation-engine`)                              |
| HTTP server                        | Done, with health check and `POST /evaluate`            |
| Authentication                     | Done: email/password, Google, JWT refresh               |
| Authorization                      | Done: project and environment roles                     |
| Web client                         | Landing page, login and signup (`control-plane-client`) |
| Flag and rule management API       | Planned                                                 |
| SSE update stream                  | Planned                                                 |
| Service SDK                        | Planned                                                 |

## Repository layout

| Path                    | Description                                                                                           |
|-------------------------|-------------------------------------------------------------------------------------------------------|
| `evaluation-engine/`    | Rule grammar, generated parser, compiler and evaluator. See its [README](evaluation-engine/README.md) |
| `control-plane-server/` | HTTP API. See its [README](control-plane-server/README.md)                                            |
| `control-plane-client/` | Web app. See its [README](control-plane-client/README.md)                                             |

`evaluation-engine` and `control-plane-server` are separate Go modules. The `go.work` file at the root links them for local
development, so changes in one module are picked up by the other without publishing a version.

## Getting started

To run Beacon locally, start the server and then the client, following the
[control-plane-server](control-plane-server/README.md#getting-started) and [control-plane-client](control-plane-client/README.md#getting-started) READMEs.
