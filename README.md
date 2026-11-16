# Beacon

Beacon is a feature flag platform written in Go. You define flags and the rules that decide who each flag is on for,
and change them at any time. Services read flags through the Beacon SDK, and every change reaches them over a
WebSocket, with no redeploy or restart.

A rule is a boolean expression over the data a service passes in:

```
Rider.city == "BANGALORE" and Rider.age > 20
```

## How it works

```
  ┌──────────┐  flags, rules  ┌─────────────────┐  changes  ┌──────────────────────┐WebSocket┌───────────────────┐
  │   User   │ ─────────────▶ │  Control plane  │ ────────▶ │  Distribution plane  │ ──────▶ │  Service + SDK    │
  └──────────┘                └─────────────────┘           └──────────────────────┘         │  (local cache)    │
                                                                                             └───────────────────┘
                                                                                               evaluates rules
                                                                                               in-process
```

1. **Manage flags.** In the control plane, a user creates a flag and the rules that turn it on, such as "only for
   riders in one city".
2. **Distribute changes.** The control plane hands every flag or rule change to the distribution plane, run on
   [Centrifugo](https://github.com/centrifugal/centrifugo). It holds each connected service's WebSocket connection,
   broadcasts the change, and replays what a reconnecting service missed.
3. **Evaluate in the service.** The SDK keeps the latest flags and compiled rules in memory and evaluates them locally.
   Checking a flag needs no network call, and a service keeps its last known flags if it loses the connection.

The control plane and the SDK share one rule compiler and evaluator, `evaluation-engine/`, so they always agree.

## Rule language

```
Rider.age > 20 and Rider.age < 60
(Rider.age > 20 or Rider.age < 18) and Rider.active == true
Rider.address.city == "BANGALORE" and not(Rider.gender == "MALE")
Rider.city in one of ["BANGALORE", "DELHI"] and Rider.tags in all of ["vip", "new"]
in segment "beta-riders" and Rider.age > 20
```

Rules compare dotted paths against numbers, strings and booleans, test membership with `in one of` and `in all of`,
refer to a project's named segments with `in segment "<key>"`, and combine conditions with `and`, `or` and
`not(...)`. See the [full language](evaluation-engine/README.md#rule-language).

## Status

| Component                          | State                                                                                                                                                                                                                                                     |
|------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| Rule language, compiler, evaluator | Done                                                                                                                                                                                                                                                      |
| Authentication                     | Done: email and password, Google, email verification, password reset, name and picture, TOTP two-factor sign-in, account deletion, and their emails sent through Resend or SMTP                                                                           |
| Projects and environments          | Done                                                                                                                                                                                                                                                      |
| Authorization and members          | Done: roles, policies and inline policies per project, invitations, member API                                                                                                                                                                            |
| Organizations                      | Done: roles, invitations, personal organizations, switcher and organization pages                                                                                                                                                                         |
| API keys                           | Done: project keys limited to their scopes and personal keys acting as their user, with management, request authentication and last use                                                                                                                   |
| Web client                         | Auth, account, organizations, projects, flags with search, tags, archive, rollouts, testing, history and promotion, environments, attributes, segments, rollout strategies, members, access, API keys, audit logs                                         |
| Flag and rule management API       | Ordered targeting rules with their own values, schedules, testing, version history with restore, search, tags, archive, percentage and gradual rollouts from project strategies, promotion between environments, and project segments that rules refer to |
| Context schema                     | Done: per-project attributes, import from sample JSON, rule checks that warn as you type, and the flags and segments using each                                                                                                                           |
| Audit log                          | Done: who changed what in each project and organization, written with the change and kept forever                                                                                                                                                         |
| Change requests                    | Done: protected environments, approval of flag and segment changes, with who can approve set by policy, and a Change requests page to review, approve and close them                                                                                      |
| MCP server                         | Done: 23 tools for AI tools over the project, environment and flag routes, each authorized as its route, with personal or project API keys, or OAuth for connectors such as claude.ai and ChatGPT, with a consent page and connected apps                 |
| Distribution plane                 | Proof of concept on Centrifugo: a channel per environment, flag creates, edits and on/off published after they commit, SDK tokens issued for API keys, missed changes replayed on reconnect                                                               |
| Service SDK                        | Proof of concept in Go: connects with a project API key and keeps one environment's flags in memory; no evaluation yet                                                                                                                                    |

## Repository layout

| Path                    | What                                                                                           |
|-------------------------|------------------------------------------------------------------------------------------------|
| `evaluation-engine/`    | Rule grammar, generated parser, compiler and evaluator ([README](evaluation-engine/README.md)) |
| `control-plane-server/` | Go HTTP API ([README](control-plane-server/README.md))                                         |
| `control-plane-client/` | Nuxt web app ([README](control-plane-client/README.md))                                        |
| `shared/`               | Go packages more than one module uses, such as the task executor ([README](shared/README.md))  |
| `distribution-plane/`   | Centrifugo's config and the library that talks to it ([README](distribution-plane/README.md))  |
| `go-sdk/`               | Proof-of-concept Go SDK ([README](go-sdk/README.md))                                           |
| `docs/data-model.jdl`   | The data model                                                                                 |
| `docs/issues.md`        | Known bugs, gaps, security problems and tech debt                                              |
| `docs/roadmap.md`       | Features to build next, by milestone and in build order                                        |
| `.github/workflows/`    | CI: lints and type-checks the client on pushes to `master` and PRs; Go is checked locally      |
| `.claude/skills/`       | Agent skills. Start at `skill-index`, which lists them and when to use each                    |
| `AGENTS.md`             | Conventions for coding agents. `CLAUDE.md` imports it for Claude Code                          |

`evaluation-engine`, `control-plane-server`, `shared` and `distribution-plane` are separate Go modules. The root
`go.work` links them, so a change in one is picked up by the modules that use it without publishing a version.
`go-sdk` stands apart, as services will use it, so it isn't in `go.work`: build it with `GOWORK=off`.

## Running locally

Start the server, then the client:

1. [Server quick start](control-plane-server/README.md#quick-start): PostgreSQL in Docker, migrations, then the API on
   `localhost:9090`.
2. [Client quick start](control-plane-client/README.md#quick-start): `pnpm install && pnpm dev`, on `localhost:3000`.
