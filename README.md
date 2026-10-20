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
| Authentication                     | Done: email/password, Google, JWT refresh     |
| Web client                         | Landing page, login and signup (`client`)     |
| Flag and rule management API       | Planned                                       |
| SSE update stream                  | Planned                                       |
| Service SDK                        | Planned                                       |

## Repository layout

| Path                 | Description                                                                                           |
|----------------------|-------------------------------------------------------------------------------------------------------|
| `evaluation-engine/` | Rule grammar, generated parser, compiler and evaluator. See its [README](evaluation-engine/README.md) |
| `server/`            | HTTP API built on [Echo](https://echo.labstack.com/)                                                  |
| `client/`            | Web app built on [Nuxt](https://nuxt.com/) and [Nuxt UI](https://ui.nuxt.com/)                        |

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
| `internal/core/service/`                  | Domain services: business rules, using outbound ports                            |
| `internal/application/`                   | Implementations of the inbound ports: orchestrate domain services, transactions and tokens |
| `internal/adapter/inbound/rest/`          | Echo server, routes and middleware                                               |
| `internal/adapter/inbound/rest/handlers/` | Handlers, request and response types, and domain error to HTTP status mapping    |
| `internal/adapter/outbound/`              | Implementations of outbound ports: `postgres`, `passwordhasher` (bcrypt), `tokenissuer` (JWT), `googleidentity`, `evaluationengine` |
| `migrations/`                             | SQL migrations in [golang-migrate](https://github.com/golang-migrate/migrate) format |

`cmd/init.go` connects the layers, and dependencies only flow one way:

```
outbound adapters ──▶ service.New ──▶ application.New ──▶ port.Services ──▶ rest.NewServer
```

- `service.Dependencies` holds the outbound ports domain services need: the evaluation engine, repositories and the
  password hasher. `service.New` passes each domain service only what it uses.
- `application.Dependencies` holds the domain services plus the ports only orchestration needs: the transactor, token
  issuer and identity verifier. `application.New` returns every application service together as `port.Services`.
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

The evaluation engine sits behind the `EvaluationEngine` outbound port. Its adapter translates engine errors into
`domain` errors, so core and inbound adapters depend only on core.

#### Adding a service

1. Define its interface in `internal/core/port/inbound.go` and add a field for it to `port.Services`.
2. Put its business rules in a domain service in `internal/core/service/`, with a constructor that takes only what it
   uses, and construct it in `service.New`.
3. Implement the inbound port in `internal/application/`, calling the domain service and wrapping work that must be
   atomic in `Transactor.WithinTx`. Construct it in `application.New`.
4. Add a handler in `internal/adapter/inbound/rest/handlers/` and register its routes in `rest/routes.go`. If the
   service returns new domain errors, map them to status codes in `handlers/errors.go`.

#### Adding a repository

1. Define its interface in `internal/core/port/outbound.go`, using `domain` types only.
2. Implement it in `internal/adapter/outbound/<technology>/`, for example `postgres/`. Run queries through
   `conn(ctx, pool)` so they join a transaction when one is open, and translate driver errors, such as
   `pgx.ErrNoRows`, into `domain` errors with `translate` so core never sees them.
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
- Docker with Compose, for the server's PostgreSQL
- Node.js 24 and pnpm, for the client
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

Start PostgreSQL and apply the migrations:

```sh
cd server
docker compose up -d
```

This starts PostgreSQL 18 on `localhost:5432` with its data in the `beacon-db-data` volume, then runs the migrations
from `migrations/` once the database is healthy. Rerun `docker compose up migrate` after adding a migration.
`docker compose down` keeps the data; `docker compose down -v` deletes it.

Then run the server:

```sh
GO_ENV=dev go run ./cmd
```

With `config-dev.yaml` the server listens on `localhost:8080`. Check it with:

```sh
curl localhost:8080/healthz
```

To run the repository tests against a database, set `BEACON_TEST_DATABASE_URL`. They truncate the `users` and
`user_identities` tables, so point them at a database you don't mind losing. Without it, they are skipped.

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

#### Authentication

Every route except those in `api.whitelisted_path` needs an access token in `Authorization: Bearer <token>`. All
auth routes need the `X-API-Version: 1.0` header. Every route except `GET /me` is whitelisted and takes a JSON body.

| Route                  | Body                          | Success                                             |
|------------------------|-------------------------------|-----------------------------------------------------|
| `POST /sign-up`        | `{name, email, password}`     | `201` with the user (never the password)            |
| `POST /sign-in`        | `{email, password}`           | `200` with `{access_token, refresh_token, token_type}` |
| `POST /sign-in/google` | `{id_token}`                  | `200` with a token pair                             |
| `POST /refresh-token`  | `{refresh_token}`             | `200` with a new token pair                         |
| `GET /me`              | None. Needs an access token   | `200` with the signed-in user                       |

```sh
curl -X POST localhost:8080/sign-in \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"email": "alice@example.com", "password": "correct-horse"}'
```

| Status | When                                                                                     |
|--------|------------------------------------------------------------------------------------------|
| `400`  | The body is not valid JSON, a field is missing, the email is invalid, or the password is not 8 to 72 bytes |
| `401`  | Wrong email or password, or an invalid or expired token                                  |
| `403`  | The account is locked, or the Google account's email is not verified                     |
| `409`  | The email is already registered                                                          |

- Emails are compared case-insensitively and stored lowercased. Passwords are hashed with bcrypt.
- Access and refresh tokens are HS256 JWTs signed with separate secrets. Each carries a `token_type` claim, so one
  can't be used as the other. Refresh is stateless: the old refresh token stays valid until it expires.
- For Google sign-in, the client gets an ID token from
  [Google Identity Services](https://developers.google.com/identity/gsi/web) and posts it. The server checks the
  signature, issuer, audience (`api.oauth.google.client_id`) and expiry against Google's published keys.
  - The first Google sign-in creates a user, or links to an existing account with the same email. Linking to an
    account whose email was never verified removes that account's password, so whoever registered the email first
    can't keep access.

#### Configuration

Settings are read from `config-$GO_ENV.yaml` in the working directory, for example `config-dev.yaml`. Any key can be
overridden by an environment variable: uppercase the key and replace dots with underscores, so `database.url`
becomes `DATABASE_URL`. Use this for secrets in deployed environments.

| Key                                                     | Description                                         |
|---------------------------------------------------------|-----------------------------------------------------|
| `api.server.addr`, `api.server.port`                    | Address and port to listen on                       |
| `api.debug_mode`                                        | Enable debug-level logging                          |
| `api.log_file`                                          | JSON log file. Only used when `GO_ENV=PROD`         |
| `api.whitelisted_path`                                  | Paths that don't need an access token               |
| `api.version_header`                                    | Header that selects the API version                 |
| `api.jwt.issuer`, `api.jwt.audience`                    | `iss` and `aud` of issued tokens                    |
| `api.jwt.access_token.secret`, `.exp`                   | Access token signing secret and lifetime in seconds |
| `api.jwt.refresh_token.secret`, `.exp`                  | Refresh token signing secret and lifetime in seconds |
| `api.oauth.google.client_id`                            | Google OAuth client ID that ID tokens must be issued for |
| `database.url`                                          | PostgreSQL connection URL                           |

#### Logging

Console logs use the Spring Boot layout:

```
2026-10-15T02:11:30.259+05:30  INFO 19896 --- [beacon-server] g.C.b.s.i.a.i.rest.LoggingMiddleware     : Request method=POST uri=/evaluate status=200 latency=1.058ms
```

The logger name is the calling function, with its package path abbreviated to one letter per segment. When
`GO_ENV=PROD`, the same records are also appended to `LOG_FILE` as JSON lines. File logging is never enabled in
local development.

### Client

With the server running, start the client on `localhost:3000`:

```sh
cd client
pnpm install
pnpm dev
```

Settings come from environment variables, which can go in `client/.env`. `client/.env.example` lists them.

| Variable                          | Description                                                                |
|-----------------------------------|----------------------------------------------------------------------------|
| `NUXT_SESSION_PASSWORD`           | Secret of at least 32 characters that encrypts the session cookie. `pnpm dev` generates one into `.env` |
| `NUXT_BEACON_API_URL`             | URL of the Beacon server. Defaults to `http://localhost:8080`              |
| `NUXT_OAUTH_GOOGLE_CLIENT_ID`     | Google OAuth client ID, for Google sign-in                                 |
| `NUXT_OAUTH_GOOGLE_CLIENT_SECRET` | Google OAuth client secret, for Google sign-in                             |

#### Authentication

Sessions are handled with [nuxt-auth-utils](https://nuxt.com/modules/auth-utils). The browser only talks to the
Nuxt server, and the Nuxt server calls the Beacon server:

1. The login and signup forms post to `/api/auth/sign-in` and `/api/auth/sign-up`. Those routes call `POST /sign-in`
   (after `POST /sign-up` for signup), then `GET /me` with the new access token.
2. The user goes into an encrypted, HTTP-only session cookie. The access and refresh tokens go into its server-only
   part, so browser code never sees them.
3. The session cookie lasts 48 hours from when the session was created, the same as the refresh token. Signing out
   clears the cookie. The server has no sign-out route, because its tokens are stateless.

On every page load the app reads the session through `/api/_auth/session`. During SSR the server does this, and the
browser reuses the result instead of fetching it again while hydrating. On the prerendered `/`, the browser fetches it
once after hydration. `server/plugins/session.ts` hooks into that fetch and calls `GET /me`, so the header always shows
the user's current name, email and image.

Nuxt server routes call authenticated Beacon routes through `beaconSessionFetch` in `server/utils/beacon.ts`:

- On a `401`, it calls `POST /refresh-token` with the session's refresh token, saves the new token pair and retries
  once.
- If the refresh is rejected, it clears the session and returns `401`, so the user is signed out. If the Beacon server
  is unreachable, the session is kept.

During SSR, nuxt-auth-utils reads the session with an internal request whose `Set-Cookie` header never reaches the
browser, so tokens refreshed inside it would be lost. `server/middleware/session.ts` refreshes them on the page request
instead:

- It only runs for requests that accept `text/html` and carry a session cookie, so API calls, assets and signed-out
  visitors skip it.
- If the access token's `exp` has passed, it refreshes the token pair, or clears the session if the refresh is
  rejected. The new cookie goes out with the page response.
- It copies that cookie into the request's `cookie` header. The internal session read copies its headers from the page
  request, so the hook calls `GET /me` with the new token and doesn't refresh a second time.

Errors from the Beacon server, such as `invalid email or password`, reach the user as toasts. Pages make API calls
through the `useApi` composable, which shows a toast on success and on error.

Google sign-in starts at `/auth/google`. It redirects to Google, then sends the ID token Google returns to
`POST /sign-in/google`. To set it up:

1. In the Google Cloud console, create an OAuth client of type "Web application" with the redirect URI
   `http://localhost:3000/auth/google`.
2. Put its ID and secret in `NUXT_OAUTH_GOOGLE_CLIENT_ID` and `NUXT_OAUTH_GOOGLE_CLIENT_SECRET`.
3. Set the server's `api.oauth.google.client_id` (or `API_OAUTH_GOOGLE_CLIENT_ID`) to the same client ID. The server
   rejects ID tokens issued for any other client.
