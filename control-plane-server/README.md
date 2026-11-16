# Control plane server

The Beacon HTTP API, built on [Echo](https://echo.labstack.com/). It authenticates users, authorizes them per
organization and project, stores users, organizations, projects, environments, flags, context attributes, segments,
API keys and an [audit log](#audit-log) in PostgreSQL, and evaluates rules with the
[evaluation engine](../evaluation-engine/README.md). AI tools manage flags through its [MCP server](#mcp).

## Quick start

Needs Go 1.27+ and Docker with Compose.

```sh
docker compose up -d
go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon?sslmode=disable'
GO_ENV=dev go run ./cmd
curl localhost:9090/healthz
```

- Compose starts PostgreSQL 18 on `localhost:5432` in the `beacon-db` container, with data in `volume/postgres`.
  `docker compose down` keeps the data; delete the folder to start over.
- `cmd/migrate` applies `migrations/`. `-database_url` defaults to `DATABASE_URL`. Rerun it after adding a migration.
  It takes at most one of:
  - `-steps N` applies the next `N` migrations, or rolls back the last `-N` when negative.
  - `-down` rolls back every migration.
  - `-force V` marks the database as at version `V` and clears a dirty state left by a failed migration, without
    running any. Fix what the failed migration left first.
- With `config-dev.yaml` the server listens on `localhost:9090`.
- The [SDK routes](#sdk) and flag publishing need Centrifugo: `docker compose up -d` in
  [`../distribution-plane`](../distribution-plane/README.md). Without it flag writes still succeed and log the failed
  publish, and the SDK `state` route answers `503`. `DISTRIBUTION_ENABLED=false` runs without Centrifugo on purpose
  (see [Configuration](#configuration)).
- `GET /healthz` pings the database within 2 seconds (`healthCheckTimeout` in `internal/application/health.go`) and
  answers `200 "OK"`, or `503 the database is unreachable` with the reason logged. The ping waits for a free pool
  connection, so a pool kept busy for 2 seconds also answers `503`.

### Tests

`go test ./...` runs everything. The repository tests in `internal/adapter/outbound/postgres/` are skipped unless
`BEACON_TEST_DATABASE_URL` points at a migrated database. They truncate its tables, so give them their own:

```sh
docker exec beacon-db psql -U beacon -c 'CREATE DATABASE beacon_test'
go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon_test?sslmode=disable'
BEACON_TEST_DATABASE_URL='postgres://beacon:beacon@localhost:5432/beacon_test?sslmode=disable' go test ./internal/adapter/outbound/postgres/
```

CI doesn't check the server, to save GitHub Actions minutes. Run `gofmt -l .`, `go vet ./...` and the tests before
pushing.

### Docker

Build from the repository root, because the server depends on `../evaluation-engine`, `../shared` and
`../distribution-plane`:

```sh
docker build -f control-plane-server/Dockerfile -t beacon-control-plane-server .
docker run --rm --network beacon_default -p 127.0.0.1:9090:9090 -e GO_ENV=dev --env-file beacon.env \
  -e DATABASE_URL='postgres://beacon:beacon@beacon-db:5432/beacon?sslmode=disable' beacon-control-plane-server
```

The image holds the server and the `config-*.yaml` files in `/app` and listens on `0.0.0.0:9090`. It has no
migrations, so run `cmd/migrate` first. To use another config file, mount it into `/app`. Off `localhost` the server
refuses `config-dev.yaml`'s secrets (see [Configuration](#configuration)), so `beacon.env` sets your own, one
`KEY=value` per line: the five `API_JWT_*_SECRETS`, `API_TOTP_ENCRYPTION_KEY` and `API_PROXY_SECRET`, each from
`openssl rand -base64 32`. With distribution enabled, it also sets `DISTRIBUTION_API_KEY` and
`DISTRIBUTION_TOKEN_SECRET` the same way, plus `DISTRIBUTION_API_URL` for Centrifugo as the container reaches it, or
`DISTRIBUTION_ENABLED=false` to run without Centrifugo. Give the web app the same `API_PROXY_SECRET`, and Centrifugo the
same distribution key and secret.

## Configuration

The server reads `config-$GO_ENV.yaml` from the working directory.

- An environment variable overrides a key **that is present in the file**: uppercase it and replace dots with
  underscores (`database.url` → `DATABASE_URL`). To set a key from the environment, list it in the file, even empty.
- The server refuses to start if a required key is empty: the server address and port, `api.public_url`,
  `database.url`, `api.jwt.audience`, the five `api.jwt.*.secrets`, `api.totp.encryption_key`,
  `api.oauth.authorize_url`, `mail.provider`, `mail.from`, the five `mail.*_url` keys, with the `smtp` provider
  `mail.smtp.host` and `mail.smtp.port`, and with `distribution.enabled` `distribution.api_url`,
  `distribution.api_key` and `distribution.token_secret`. `config-prod.yaml` leaves these empty, so they come from the
  environment in production. A `mail.provider` other than `resend` or `smtp`, or with `distribution.enabled` a
  `distribution.token_exp` under 60, also stops it.
- It also refuses a JWT secret shorter than 32 bytes, the minimum HS256 needs, old secrets kept for
  [rotation](#key-rotation) included, and with `distribution.enabled` a shorter `distribution.token_secret`.
  `openssl rand -base64 32` makes one.
- `config-dev.yaml`'s secrets are in the repository, so the server refuses any of them, in the `api.jwt.*.secrets`,
  `api.totp.encryption_key`, `api.proxy.secret`, or with `distribution.enabled` `distribution.api_key` or
  `distribution.token_secret`, unless `api.server.addr` is `localhost` or a loopback IP such as `127.0.0.1` or `::1`
  (`devSecrets` in `internal/config/config.go`).
- Every `GO_ENV` except `prod` logs the loaded configuration at startup with each secret shown as `xxxxx`: the
  `api.jwt.*.secrets`, `api.totp.encryption_key`, `api.proxy.secret`, `mail.resend.api_key`, `mail.smtp.password`,
  `distribution.api_key`, `distribution.token_secret`, and any password in `database.url` (`redacted` in
  `internal/config/config.go`). An empty secret stays empty, so the line shows which are missing.

| Key                                            | Description                                                       |
|------------------------------------------------|-------------------------------------------------------------------|
| `api.server.addr`, `api.server.port`           | Address and port to listen on                                     |
| `api.public_url`                               | The API's public origin, the [MCP OAuth](#oauth) issuer           |
| `api.debug_mode`                               | Debug-level logging, every SQL query included                     |
| `api.log_file`                                 | Also append logs to this file as JSON lines                       |
| `api.whitelisted_path`                         | Paths that don't need an access token                             |
| `api.version_header`                           | Header that selects the API version                               |
| `api.cors.allowed_origins`                     | Origins browsers may call the API from directly                   |
| `api.proxy.secret`                             | Secret the web app's server sends with the browser's IP           |
| `api.jwt.issuer`, `api.jwt.audience`           | `iss` and `aud` of issued tokens                                  |
| `api.jwt.<type>.secrets`                       | Signing secrets, newest first (see [Key rotation](#key-rotation)) |
| `api.jwt.<type>.exp`                           | Lifetime in seconds                                               |
| `api.totp.encryption_key`                      | Key that seals TOTP secrets: 32 bytes, base64-encoded             |
| `api.oauth.google.client_id`                   | Google OAuth client that ID tokens must be issued for             |
| `api.oauth.authorize_url`                      | Client page where users approve an [MCP connection](#oauth)       |
| `database.url`                                 | PostgreSQL connection URL                                         |
| `database.max_conns`, `.min_conns`             | Pool size limits                                                  |
| `database.max_conn_lifetime`                   | Seconds before a connection is replaced                           |
| `database.max_conn_idle_time`                  | Seconds before an idle connection is closed                       |
| `database.health_check_period`                 | Seconds between health checks of idle connections                 |
| `database.lock_timeout`                        | Milliseconds a statement may wait for a lock                      |
| `database.statement_timeout`                   | Milliseconds a statement may run                                  |
| `database.idle_in_transaction_session_timeout` | Milliseconds a transaction may sit between statements             |
| `database.transaction_timeout`                 | Milliseconds a transaction, or a statement outside one, may last  |
| `engine.max_compiled_rules`                    | Compiled expressions the evaluation engine keeps in memory        |
| `mail.provider`                                | How email is sent: `resend` or `smtp`                             |
| `mail.from`                                    | Sender, such as `Beacon <no-reply@beacon.saransh.pro>`            |
| `mail.resend.api_key`                          | Resend API key: a sending-only key for the `mail.from` domain     |
| `mail.smtp.host`, `.port`                      | SMTP server                                                       |
| `mail.smtp.username`, `.password`              | SMTP credentials, if the server needs them                        |
| `mail.verify_url`                              | Client page for email verification links (`?token=` appended)     |
| `mail.reset_password_url`                      | Client page for password reset links (`?token=` appended)         |
| `mail.forgot_password_url`                     | Client page the "password changed" email links to                 |
| `mail.accept_invitation_url`                   | Client page for invitation links (`?token=` appended)             |
| `mail.accept_organization_invitation_url`      | Client page for organization invitations (`?token=` appended)     |
| `distribution.enabled`                         | Publish flags to SDKs and serve the SDK routes                    |
| `distribution.api_url`                         | Centrifugo's HTTP API, such as `http://localhost:8000/api`        |
| `distribution.api_key`                         | Centrifugo's `http_api.key`                                       |
| `distribution.token_secret`                    | Centrifugo's `client.token.hmac_secret_key`: signs SDK tokens     |
| `distribution.token_exp`                       | Lifetime of SDK tokens in seconds                                 |

`<type>` is `access_token`, `refresh_token`, `email_verification`, `password_reset` or `mfa`. A pool setting that is
missing or `0` keeps the pgx default. In an environment variable, separate a list's items, such as secrets or origins,
with commas and no spaces (`API_JWT_ACCESS_TOKEN_SECRETS=new,old`), so an item can't contain a comma.

The four timeouts are the Postgres settings of the same names. `NewPool` sends them as startup parameters on every
connection it opens, so `cmd/migrate`, which connects on its own, runs without them. One that is missing or `0` is left
to `database.url` or the server, where it is off by default. Both config files set:

- `lock_timeout: 500`: a lock wait answers `409` after half a second.
- `statement_timeout: 900` and `idle_in_transaction_session_timeout: 900`: a slow statement is cancelled, and a stuck
  transaction ended, after 900 ms, answering `503`.
- `transaction_timeout: 1000`: nothing runs past a second. Postgres ignores the two above unless they are shorter than
  this, and ending a transaction this way also closes its connection, while a cancelled statement keeps it.

`transaction_timeout` needs PostgreSQL 17 or later; on an older server set it to `0`, or every connection fails. A
pooler between the server and Postgres must accept the four as startup parameters. PgBouncer refuses ones it doesn't
know by default (`unsupported startup parameter`), so point `database.url` at Postgres itself or at a pooler that
passes them on.

`engine.max_compiled_rules` is `1000` in both files, and the server refuses to start below 1. Past it, the engine
drops an expression that hasn't been used recently and compiles it again when it's next needed. Rules and segments
share the one cache, keyed by expression text. See [Compiled rules](../evaluation-engine/README.md#compiled-rules) for what one takes
in memory.

`api.cors.allowed_origins` lists the exact origins, such as `https://app.example.com`, that get CORS headers: a scheme,
host and optional port, with no path or trailing slash. The server refuses to start on anything else, `*` included.
With none it sends no CORS headers, so browsers allow no cross-origin calls. The client needs none, since only the Nuxt
server calls Beacon. `config-dev.yaml` allows `http://localhost:3000`; `config-prod.yaml` allows none, so set
`API_CORS_ALLOWED_ORIGINS` only for a browser app that calls the API itself.

`api.public_url` is the origin MCP clients reach Beacon at, such as `https://api.example.com`, checked like a CORS
origin. It is the [MCP OAuth](#oauth) issuer, its endpoints hang off it, and `<api.public_url>/mcp` is the resource
tokens are issued for. `api.oauth.authorize_url` is the web app's consent page, such as
`https://app.example.com/oauth/authorize`. `config-dev.yaml` sets `http://localhost:9090` and
`http://localhost:3000/oauth/authorize`. Both files list the five public OAuth paths in `api.whitelisted_path`, so an
`API_WHITELISTED_PATH` override must keep them.

Both config files send through [Resend](https://resend.com) (`mail.provider: resend`), from a domain verified in the
Resend account. Set `MAIL_RESEND_API_KEY` to a sending-only key for that domain. Without it the server warns at startup,
and every send fails and is only logged. Before the domain is verified, `MAIL_FROM='Beacon <onboarding@resend.dev>'`
sends to the Resend account's own address only.

`MAIL_PROVIDER=smtp` sends over SMTP instead. `config-dev.yaml` points `mail.smtp.*` at a Mailtrap sandbox: set
`MAIL_SMTP_USERNAME` and `MAIL_SMTP_PASSWORD` to send through it. With `mail.smtp.username` empty the mailer sends
without SMTP `AUTH`, for a relay that needs none.

`distribution.*` connects the server to [Centrifugo](../distribution-plane/README.md). `api_key` and `token_secret`
must equal `http_api.key` and `client.token.hmac_secret_key` in Centrifugo's config, and `config-dev.yaml` matches
`distribution-plane/config.json`. `token_exp` is `600` in both files, so an SDK whose API key is revoked stays
connected for at most 10 minutes.

`distribution.enabled` is `true` in `config-dev.yaml` and `false` in `config-prod.yaml`, so a deployment without
Centrifugo needs no distribution keys. While it is `false`, the server warns at startup, flag writes publish nothing,
and both [SDK routes](#sdk) answer `503` (`distributionplane.Disabled`).

## API

Conventions that hold for every route:

- Every route except `GET /healthz`, [`POST /mcp`](#mcp) and the public [OAuth](#oauth) routes (`/.well-known/...`,
  `POST /oauth/register` and `POST /oauth/token`) needs `X-API-Version: 1.0`, or it answers
  `400 Unsupported API version`.
- Bodies are JSON. A success puts its payload in `data`. Every error, including an unknown route or wrong method, is
  `{"error": {"message": "..."}}`, except a malformed message to [`POST /mcp`](#mcp), which the MCP SDK answers, and
  the public OAuth routes, which answer in OAuth's own shapes. A `500` always says `internal server error`; the cause
  is in the log.
- A body is at most 1 MiB (`maxRequestBodyBytes` in `cmd/server.go`). A larger `Content-Length` answers
  `413 Request Entity Too Large`; a body sent without one stops being read at the limit and answers
  `400 invalid request body`.
- A request has 30 seconds to arrive, headers and body (Echo's default), and an idle keep-alive connection closes
  after the same 30. Its response must be written within 60 seconds of its headers (`App.Run` in `cmd/init.go`), so a
  client that stops reading can't hold a connection open. A handler still runs to the end; only its late
  response is dropped.
- Every response has `X-Request-Id`, the `request_id` on that request's [log lines](#logging). A request that sends
  one keeps it.
- An id in a path or query, such as `:flagId` or `source_environment_id`, is an integer from 1 to 9223372036854775807
  (`BIGINT`'s maximum, checked in `parseId`); anything else answers `400 invalid <name>`. An id in a body, such as
  `role_id` or `flag_ids`, above that maximum answers the same (`checkBodyIds`).
- Text can't hold a NUL (`U+0000`) or invalid UTF-8, because Postgres refuses both. In any body or query field it
  answers `400 invalid input: text can't contain NUL characters or invalid UTF-8` (`translate` in
  `internal/adapter/outbound/postgres/postgres.go`). In a `:projectKey` or `:orgKey` it answers `404`, as an unknown
  key does (`KeyParam`).
- A name can't hold control characters or bidi overrides (`U+202A` to `U+202E`, `U+2066` to `U+2069`), and answers
  `400 invalid input: name can't contain control characters` (`hasControlCharacters` in
  `internal/core/service/project.go`). Joiners and direction marks (`U+200C` to `U+200F`) are allowed, and descriptions
  and flag rule values keep their newlines.
- A `description` is at most 500 characters, counted like a name, or it answers
  `400 invalid input: description must be at most 500 characters` (`maxDescriptionLength` in
  `internal/core/service/project.go`). Only create and PUT check it: restoring a flag version or promoting a flag copies
  the stored text as it is. A longer stored description stays readable, and a PUT must shorten it.
- Routes need `Authorization: Bearer <access token>`, or an [API key](#api-key-authentication) in its place, unless
  they are in `api.whitelisted_path`. An [OAuth token](#oauth) works only through `POST /mcp`.
- `401` means "your session or key is over" to clients. Other failures, such as a wrong current password or a bad
  invitation, answer `400`, `403` or `404` instead.
- A rejected token's message gives the reason after `invalid or expired token: `, such as `token is expired`,
  `unknown signing key`, `token was revoked` or `API key was revoked`.
- A write waits for other writes in its project or organization ([Concurrency](#concurrency)). One that waits for a
  lock longer than `database.lock_timeout` (500 ms), or loses a deadlock, answers
  `409 a concurrent change got in the way, try again` and changes nothing, so retrying is safe.
- A statement over `database.statement_timeout` (900 ms), a transaction idle past
  `database.idle_in_transaction_session_timeout` (900 ms), or one over `database.transaction_timeout` (1 s) answers
  `503 the database is busy, try again later` (`translate` in `internal/adapter/outbound/postgres/postgres.go`). Its
  transaction rolls back whole, so retrying is safe.
- Emails are sent after the database work commits, and the request waits for them, except
  [forgot password](#password-reset-change-and-sign-out-everywhere)'s. A failed send is logged and the request still
  succeeds. A send gives up after 10 seconds (`sendTimeout` in `internal/adapter/outbound/mailer/mailer.go`), and
  only then: a client that disconnects first doesn't stop it. Within those 10 seconds Resend gets up to 3 attempts
  (`resendsender`): a `429` waits its `retry-after`, a `5xx` or network error waits 1 then 2 seconds, and any other
  `4xx` fails at once, as does a wait that would pass the 10 seconds. Every attempt of one send carries the same
  `Idempotency-Key`, so a retry never sends the email twice.
- Every response has `Cache-Control: no-store`, so nothing, including a one-time API key secret, is cached.

### Lists

Every list route except `GET /actions`, `GET /projects/access` and [`GET .../flag-tags`](#finding-flags) returns one
page at a time:

```sh
curl 'localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags?cursor=50&limit=50' \
  -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN"
```

```json
{"data": {"items": [{"id": 51, "key": "new-checkout", ...}], "next_cursor": 100}}
```

| Query    | Meaning                                                                                       |
|----------|-----------------------------------------------------------------------------------------------|
| `cursor` | The previous page's `next_cursor`. Omitted, the list starts from the beginning                |
| `limit`  | Items per page, 1 to 100 (`MaxPageLimit`). Omitted, 50 (`DefaultPageLimit`), both in `domain` |

| Status | When                                                                                                                                                               |
|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | `cursor` isn't a non-negative integer or `limit` isn't an integer (`invalid cursor or limit`), `limit` is outside 1–100, or `cursor` is over 9223372036854775807 |

- `next_cursor` is `null` on the last page. Pass it back as `cursor` as it is: some lists page by an id the response
  doesn't hold.
- Pages keep each list's order: by `id`, except organizations and members, which follow the order users joined,
  context attributes, which are by `path`, and [flag versions](#version-history), the [audit log](#audit-log) and
  [change requests](#change-requests), newest first.
- Paging is by keyset, so a row added or deleted between two requests never shifts the rest into a repeat or a gap.
- `GET /projects` and `GET /organizations/:orgKey/projects` drop the projects the user can't read after reading a page,
  so a page can hold fewer than `limit` items, even none, while `next_cursor` is set. Only `null` means the end.
  `GET .../attributes/:attributeId/flags`, `GET .../attributes/:attributeId/segments` and
  `GET .../segments/:segmentId/flags` do the same with the items they read (see
  [Flags using an attribute](#flags-using-an-attribute), [Segments using an attribute](#segments-using-an-attribute)
  and [Flags using a segment](#flags-using-a-segment)).

### Evaluate

`POST /evaluate` compiles a rule and evaluates it against `data`:

```sh
curl -X POST localhost:9090/evaluate \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"rule": "Rider.city == \"Bangalore\" and Rider.age > 20", "data": {"Rider": {"city": "Bangalore", "age": 40}}}'
```

```json
{"data": {"result": true}}
```

| Status | When                                                                                                                        |
|--------|-----------------------------------------------------------------------------------------------------------------------------|
| `200`  | Evaluated; `data.result` holds the outcome                                                                                  |
| `400`  | Invalid JSON, `rule` is missing, the rule has a syntax error or is past the engine's size limits, or it refers to a segment |
| `422`  | An identifier is missing from `data`, or a value has the wrong type                                                         |
| `429`  | More than 60 requests in a minute from one IP (`rate limit exceeded`), with `Retry-After`                                   |

- It needs no access token, so each IP gets 60 requests a minute (`evaluateRequestsPerMinute` in
  `internal/adapter/inbound/rest/routes.go`), counted apart from the [auth routes' limit](#sign-in-protection) and in
  memory like it.
- A rule is at most 16 KiB and nests parentheses at most 64 deep (see the engine's
  [rule language](../evaluation-engine/README.md#rule-language)); past either, it answers `400` before it is parsed.
- No project is involved, so there are no [segments](#segments): a rule with `in segment` answers
  `400 invalid input: segments can't be used here`, even when the data would decide it without the segment.

### Authentication

| Route                   | Body                               | Token | Success                                                                  |
|-------------------------|------------------------------------|-------|--------------------------------------------------------------------------|
| `POST /sign-up`         | `{name, email, password}`          |       | `201` with the user                                                      |
| `POST /sign-in`         | `{email, password}`                |       | `200` with `{access_token, refresh_token, token_type}`, or `{mfa_token}` |
| `POST /sign-in/google`  | `{id_token}`                       |       | `200` with a token pair, or `{mfa_token}`                                |
| `POST /sign-in/mfa`     | `{mfa_token, code}`                |       | `200` with a token pair                                                  |
| `POST /refresh-token`   | `{refresh_token}`                  |       | `200` with a new token pair                                              |
| `POST /verify-email`    | `{token}`                          |       | `200` with the verified user                                             |
| `POST /forgot-password` | `{email}`                          |       | `200`, even if no account has that email                                 |
| `POST /reset-password`  | `{token, password}`                |       | `200` with the user                                                      |
| `GET /me`               |                                    | ✓    | `200` with the signed-in user                                            |
| `PUT /me`               | `{name, image}`                    | ✓    | `200` with the user; see [Profile](#profile)                             |
| `POST /change-password` | `{current_password, new_password}` | ✓    | `200` with a new token pair                                              |
| `POST /sign-out-all`    |                                    | ✓    | `200` with no data                                                       |
| `GET /me/totp`          |                                    | ✓    | `200` with `{enabled, recovery_codes_left}`                              |
| `POST /me/totp/setup`   | `{password}`                       | ✓    | `200` with `{secret, uri, qr_code}`                                      |
| `POST /me/totp/enable`  | `{code}`                           | ✓    | `200` with `{recovery_codes}`                                            |
| `POST /me/totp/disable` | `{code}`                           | ✓    | `200` with no data                                                       |
| `GET /me/deletion`      |                                    | ✓    | `200` with `{organizations}`; see [Account deletion](#account-deletion)  |
| `DELETE /me`            | `{code}`                           | ✓    | `200` with no data; see [Account deletion](#account-deletion)            |

| Status | When                                                                                                                                                                                                                                                                                                                                                                                                            |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field, a name or email over 255 characters, an invalid email, a password outside 8–20 characters or over 72 bytes, a wrong current password, an `image` that isn't an `https` URL or is over 2048 characters, `password` missing on TOTP setup for an account that has one, `code` missing on `DELETE /me` while TOTP is on (`code is required`), or a wrong code (`code is incorrect`) |
| `401`  | Wrong email or password, or an invalid or expired token, including an `mfa_token` whose user changed `version` or turned TOTP off since                                                                                                                                                                                                                                                                         |
| `403`  | The account is locked or deleted, or its email (for Google, the Google account's email) isn't verified                                                                                                                                                                                                                                                                                                          |
| `404`  | `enable` with no TOTP setup to confirm, or one started over 10 minutes ago (`TOTP setup expired, start it again`)                                                                                                                                                                                                                                                                                               |
| `409`  | The email is already registered, TOTP setup or `enable` while TOTP is on (`TOTP is already on`), `disable` while it's off (`TOTP is off`), or a Google sign-in that lost a [race](#google-sign-in) twice                                                                                                                                                                                                        |
| `429`  | Too many failed sign-ins on the account from the IP or in all, too many wrong codes (`too many wrong codes, try again later`), or too many requests from one IP                                                                                                                                                                                                                                                 |

`GET /me` and every route that returns the user include `has_password`, `false` for an account that signs in only with
Google. Emails are stored lowercased and compared case-insensitively. Passwords are 8 to 20 characters and at most 72
bytes, bcrypt's limit, which only 4-byte characters such as emoji can reach. They are hashed with bcrypt; sign-in still
accepts longer passwords set earlier.

#### Tokens and `version`

- Access and refresh tokens are HS256 JWTs signed with separate secrets. A `token_type` claim stops one being used as
  the other. Refreshing doesn't revoke the old refresh token.
- Every user has a `version`, starting at 1. Access, refresh, password reset and `mfa` tokens carry it, and a token
  whose `version` isn't the user's current one answers `401`. Incrementing it signs the user out of every session.
- Every password change increments it: a reset, a change while signed in, or Google sign-in removing the password of
  an unverified account. So does `POST /sign-out-all` (`UserRepository.IncrementVersion`).
- `UserRepository.UpdatePassword` is the only query that writes `password`. It runs `version = version + 1` only if
  `version` is still the one the caller read, so the same reset link can't succeed twice concurrently.

#### Key rotation

Each token type has its own `api.jwt.<type>.secrets` list. The first secret signs; every listed secret verifies. A
token's `kid` header is the first 6 bytes of its secret's SHA-256, base64url-encoded. A missing or unknown `kid`
answers `401`.

To rotate without signing anyone out:

1. Put the new secret first and keep the old one after it, for example `API_JWT_ACCESS_TOKEN_SECRETS=new,old`.
2. Once that type's `exp` has passed, every old token has expired, so remove the old secret.

#### API key authentication

A [personal](#personal-api-keys) or [project](#api-keys) API key goes where the access token would:

```sh
curl localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags \
  -H 'X-API-Version: 1.0' -H 'Authorization: Bearer bcn_k3vqzbxr7y2mabcdefghijklmn'
```

| Status | When                                                                                                                                                                                                                                                                                                              |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `401`  | No key has the secret (`unknown API key`), the key was revoked, by itself or with its project or account (`API key was revoked`), it is past `expires_at` (`API key is expired`), or a personal key's user no longer exists                                                                                       |
| `403`  | Any key on a session-only route (`this route needs a signed-in session`), a project key on a route outside its project's `can(...)` routes (`project API keys can't call this route`), a project key without the route's action (`permission denied: <action>`), or a personal key's user is locked or unverified |
| `404`  | A project key on another project's routes, as for a non-member                                                                                                                                                                                                                                                    |

- `AuthMiddleware` in `rest/middleware.go` tells credentials apart by prefix: `bcn_u_` is a personal key, `bcn_o_` an
  [OAuth access token](#oauth), any other `bcn_` a project key, and anything else an access token. A key is looked up
  by the SHA-256 of its secret, revoked keys included, so the `401` can say why.
- The session-only routes need an access token (`SessionOnly`), so they refuse every key and OAuth token:
  `POST /change-password`, `POST /sign-out-all`, `PUT /me`, the `/me/totp` routes, `GET /me/deletion`, `DELETE /me`,
  the `/me/api-keys` routes, `GET` and `POST /oauth/authorize`, the `/me/oauth-grants` routes, the project
  [API key](#api-keys) routes, and the routes that can give someone more access, which would outlast a short-lived key:
  sending an [invitation](#invitations), changing a [member's](#members) roles or inline policy or an
  [organization member's](#organizations) role, and `PUT` on a [role](#roles) or [policy](#policies). So are
  [setting an environment's protection and approving or closing a change request](#change-requests), so a script or AI
  tool can't approve its own change. `TestRegisterRoutes_SessionOnlyRoutes` lists them, and fails for a route outside
  projects and organizations that doesn't say whether it needs one.
- **A personal key** acts as its user on every other route, with their current access, and passes the same checks
  as an access token except `version`. Signing out everywhere or changing the password leaves it working; deleting the
  account revokes it. It skips the TOTP step, since only a signed-in session can create one.
- **A project key** works only on its own project's [guarded routes](#how-a-route-is-guarded) whose action is one of
  its scopes. `GET /actions` needs no user, so it answers too, and so does [`POST /mcp`](#mcp), whose tools run those
  same routes.
- A project key's access is one `ALLOW` of its scopes on `project/<key>` (`apiKeyAccess` in
  `internal/core/service/authorization.go`), never an owner's. `GET .../access` returns it, and every check inside a
  service uses it: removing an owner is refused, even the key's creator.
- A project key acts as its creator: `created_by` and `updated_by` get the creator's id, and audit events also record
  the key (see [Audit log](#audit-log)). A key keeps working after its creator leaves; owners revoke it.
- `last_used_at` is written at most once a minute per key (`apiKeyUseInterval` in `internal/core/service/api_key.go`),
  by a conditional `UPDATE` (`MarkUsed`), so parallel requests write it once. It doesn't change `updated_at`. A failed
  write is logged at `WARN` and the request goes on.

#### Email verification

A password account can't sign in until its email is verified.

1. `POST /sign-up` emails a link to `mail.verify_url?token=<jwt>`. The JWT has `token_type: email_verification` and the
   user's `email`, and expires after `api.jwt.email_verification.exp` seconds.
2. Before sending, one SQL statement claims the send and stores that expiry in
   `user_metadata.email_verification_expires_at`, so parallel requests send one email and no new link goes out until it
   passes. A failed send keeps the claim; forgot password still reaches the inbox, and a reset verifies the email.
3. Signing in with the right password before verifying answers `403`, and emails a new link if the last one expired.
4. `POST /verify-email` sets `email_verified_at`. Verifying twice succeeds; a bad or expired token answers `401`.

Mail to an address that isn't verified, such as the verification and password reset emails, says only `Hi,` and puts
no name in `To`, because anyone can sign up with someone else's address and name (`userAddress` in
`internal/adapter/outbound/mailer/mailer.go`).

#### Password reset, change and sign out everywhere

- `POST /forgot-password` answers `200` either way, so it doesn't reveal which emails exist. It answers right after
  looking the email up; claiming the send, signing the token and sending the email run afterwards as a
  [background task](#architecture), so the response time doesn't tell either.
- If an account has the email, the task sends a link to `mail.reset_password_url?token=<jwt>`:
  `token_type: password_reset`, the user id in `sub`, and their `version`. A full task queue, a failed claim or a
  failed send is only logged.
- An account gets at most one link every 5 minutes (`passwordResetEmailInterval` in `internal/core/service/auth.go`),
  counted from the last email sent, in `user_metadata.password_reset_email_sent_at`. A request sooner sends nothing,
  since the last link still works for `api.jwt.password_reset.exp` seconds. One SQL statement claims the send, so
  parallel requests send one email.
- A password account gets "Reset your Beacon password". A Google-only account gets "Add a password to your Beacon
  account" with the same link, which sets its first password, so it can also sign in with email and password.
- `POST /reset-password` saves the password, sets `password_changed_at` and increments `version`, so the link works
  once and dies after any other reset. It also sets `email_verified_at` if empty (the link proves the user owns the
  inbox) and lifts the [sign-in block](#sign-in-protection).
- `POST /change-password` checks the current password like a sign-in, so wrong guesses count toward the lockout. A
  wrong one answers `400 current password is incorrect`, as it always does for Google-only accounts, which add a
  password through `POST /forgot-password`. It returns a token pair for the new `version`: the caller stays signed in
  and every other session ends.
- `POST /sign-out-all` increments `version`, ending every session, including the caller's.
- After a reset or change, the user gets a "Your Beacon password was changed" email linking to
  `mail.forgot_password_url`, so an owner who didn't make the change can take the account back.

#### Profile

- `PUT /me` replaces the user's `name` and `image`. Both are trimmed, and `name` follows the sign-up rules.
- `image` is an absolute `https` URL with a host, at most 2048 characters (`maxImageLength` in
  `internal/core/service/auth.go`).
- An omitted, null or blank `image` becomes the generated initials picture of the new name (`generatedImage`), which
  sign-up gives every password account. So does the generated picture of the current name, so the initials follow a
  rename while a Google or custom picture stays.
- A Google picture is taken only when the first Google sign-in creates the user; later sign-ins never change it.
- The email can't be changed. `PUT /me` leaves `version` alone (`UserRepository.UpdateProfile`), so every session
  stays signed in. The personal organization keeps its name.

#### Google sign-in

- The client gets an ID token from [Google Identity Services](https://developers.google.com/identity/gsi/web) and
  posts it. The server checks its signature, issuer, audience (`api.oauth.google.client_id`) and expiry against
  Google's published keys.
- The first Google sign-in creates a user with a [personal organization](#organizations), or links to the account with
  the same email. Linking to an unverified account removes its password, so whoever registered the email first can't
  keep access.
- [Deleting an account](#account-deletion) frees its Google identity, so the next sign-in with that Google account
  creates a new user. An identity still linked to a deleted user answers `403 permission denied: account was deleted`.
- Two first sign-ins at once, such as from two tabs, race to create or link the account. The loser's transaction
  (`SignInWithGoogle`) runs once more and finds the winner's link; losing twice answers
  `409 account was changed during sign-in, try again`.

#### Two-factor authentication

A user can turn on TOTP with an authenticator app. Every sign-in then takes a code after the password or Google:

```sh
curl -X POST localhost:9090/sign-in -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"email": "asha@example.com", "password": "password1"}'
# {"data": {"mfa_token": "eyJ..."}}
curl -X POST localhost:9090/sign-in/mfa -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"mfa_token": "eyJ...", "code": "492039"}'
# {"data": {"access_token": "...", "refresh_token": "...", "token_type": "Bearer"}}
```

- **Turning it on** takes two steps. `POST /me/totp/setup` checks `password` like a password change, counted toward the
  [sign-in block](#sign-in-protection); an account without a password (`has_password: false`) needs none. It answers
  with the base32 `secret`, its `otpauth://totp/Beacon:<email>?...` `uri`, and that URI as a 256-pixel PNG `qr_code`
  data URI. Calling it again replaces a setup that wasn't confirmed. A setup expires 10 minutes after it starts, so a
  setup left behind can't be confirmed later by someone else holding the session.
- `POST /me/totp/enable` confirms the setup with a code from the app and answers with 10 `recovery_codes` such as
  `k3vq-zbxr-7y2m`. They are shown only here, stored as SHA-256, and each works once. Turning TOTP on again replaces
  them.
- **Codes** are RFC 6238 TOTP: HMAC-SHA1, 6 digits, 30-second steps, accepted one step early or late. A code's step must
  be newer than the last one accepted, so no code works twice. Wherever a code is asked, a recovery code works too, in
  any case and with or without hyphens and spaces; only `enable` takes TOTP codes alone.
- **The code step**: `POST /sign-in` and `POST /sign-in/google` answer `{mfa_token}` instead of a token pair. The token
  has `token_type: mfa`, the user id and `version`, and expires after `api.jwt.mfa.exp` seconds (300 in both configs).
  `POST /sign-in/mfa` trades it and a code for a token pair. A changed `version` or TOTP turned off since answers `401`,
  so the client starts the sign-in again.
- **Wrong codes** answer `400 code is incorrect`, never `401`. They are counted per account in
  `user_metadata.failed_totp_attempts`, apart from wrong passwords, in one SQL statement before the check. Codes
  within 15 minutes of the previous counted one add up. After 5, codes answer `429` without checking until 15 minutes
  after the 5th, at the code step, on `enable`, on `disable` and on `DELETE /me` alike; refused codes aren't counted,
  so retrying doesn't extend the block. A right code resets the count; a right password or a password reset doesn't.
- `POST /me/totp/disable` takes a code and turns TOTP off, deleting the secret and the recovery codes.
- Turning TOTP on or off leaves `version` alone, so open sessions stay signed in. A password reset leaves TOTP on.
- Each change emails "Two-factor authentication is on (or off) for your Beacon account", linking to
  `mail.forgot_password_url`.
- Secrets are sealed with AES-256-GCM under `api.totp.encryption_key` (`internal/adapter/outbound/secretcipher`), so a
  copy of the database alone doesn't give them away. The key can't be rotated without re-sealing every secret.
- The codes are Beacon's own (`internal/adapter/outbound/otpgenerator`); the QR code comes from `skip2/go-qrcode`. The
  limits are constants: `maxCodeAttempts`, `codeAttemptWindow`, `totpSetupLifetime` and `recoveryCodeCount` in
  `internal/core/service/totp.go`.
- Losing both the app and the recovery codes locks the account out; there's no way to turn TOTP off without a code.

#### Account deletion

`GET /me/deletion` previews what deleting the account takes with it, and `DELETE /me` deletes it:

```json
{"data": {"organizations": [{"id": 4, "key": "7gY3erfBSi2cBEJdMN3BDw", "name": "Acme", "member_count": 3,
  "project_count": 2}]}}
```

- The preview lists the organizations whose only `OWNER` is the user, in the order the user joined them, whether or not
  anyone else is in them. `member_count` includes the user, and `project_count` leaves out deleted projects. It isn't paged.
- The session confirms the deletion. While TOTP is on, `code` must hold a code from the app or a recovery code, checked
  and counted as in [Two-factor authentication](#two-factor-authentication) before anything changes; without TOTP the
  body can be left out.
- `DELETE /me` locks the user, then each of their organizations in id order, and decides under each organization's
  [lock](#concurrency) whether the user is its only `OWNER`, so a co-owner can't leave meanwhile and a stale preview
  doesn't matter. An organization deleted, or a membership removed, before its lock is taken is skipped. In one
  transaction it:
  - deletes each organization the user is the only `OWNER` of, as `DELETE /organizations/:orgKey` does;
  - leaves every other organization and its projects, as `DELETE /organizations/:orgKey/members/me` does;
  - revokes the personal API keys and [OAuth grants](#oauth), turns TOTP off, soft-deletes the user's identities, and
    soft-deletes the user while incrementing `version` (`UserRepository.Delete`), which ends every session.
- The user row keeps its name, email and picture, so the audit log, project API keys and the invitations the user sent
  still show them. Invitations sent in organizations that stay are kept.
- The email and the Google account are free again: signing up with the email, or signing in with Google, creates a new
  user with a new personal organization. Pending invitations to the email can then be accepted.
- After the commit the user gets a "Your Beacon account was deleted" email, with no link.

#### Sign-in protection

For password sign-in only, including the password checks of `POST /change-password` and `POST /me/totp/setup`, failed
attempts are counted twice in `user_metadata`:

| Count                       | Key                            | Limit |
|-----------------------------|--------------------------------|-------|
| Per account and IP          | `failed_sign_in_attempts:<ip>` | 5     |
| Per account, across all IPs | `failed_sign_in_attempts`      | 20    |

- Both are incremented before the password check, each in one SQL statement that stops at its limit
  (`UserMetadataRepository.Increment`), so parallel requests can't get past it.
- Attempts within 15 minutes of the previous counted one add up. Once a count is at its limit, `POST /sign-in` answers
  `429` without checking the password until 15 minutes after the last counted attempt; then the count starts at 1.
- Refused attempts count nowhere: an IP's attempts past its limit don't add to the account's count, and attempts while
  the account is blocked don't add to the IP's. One IP can only block itself, blocking an account for everyone takes
  failures from at least 4 IPs, and retrying never extends a block.
- A right password resets both counts, even when a TOTP code is still to come. Attempts made before the last password
  change don't count, so a reset lifts both blocks.
- Existing tokens and Google sign-in keep working. `users.locked_until`, which answers `403` to everything, is separate
  and never set by this.
- Unknown emails aren't counted, but a `429` does reveal that an account exists.
- The IP is the one the rate limit below uses.

Per IP, `POST /sign-up`, `/sign-in`, `/sign-in/google`, `/sign-in/mfa` and `/forgot-password` share 10 requests a
minute, then answer `429 rate limit exceeded` with `Retry-After`. Counts are in memory, so each server instance limits
separately. The IP, also logged as `remote_ip`, comes from `ClientIpExtractor` in
`internal/adapter/inbound/rest/middleware.go`:

- A request whose `X-Beacon-Proxy-Secret` matches `api.proxy.secret` counts as its `X-Beacon-Client-Ip`. The web app's
  server sends both when it has the same secret ([How the app talks to
  Beacon](../control-plane-client/README.md#how-the-app-talks-to-beacon)): behind a hosted proxy, Beacon would
  otherwise see one address for every browser.
- Any other request counts as its `X-Forwarded-For` address, read only through loopback, link-local or private peers
  (Echo's `ExtractIPFromXFFHeader`), so a direct client can't spoof it. With `api.proxy.secret` empty, every request
  counts this way, and startup logs a warning: behind the web app, all browsers then share one count.
- An IPv6 address counts as its /64 prefix (`util.ClientNetwork`), here and for `POST /evaluate`, since one host
  usually holds a whole /64. `remote_ip` logs the full address.

The limits are constants: `maxIpSignInAttempts`, `maxAccountSignInAttempts` and `signInLockDuration` in
`internal/core/service/auth.go`, and `authRequestsPerMinute` in `internal/adapter/inbound/rest/routes.go`.

### Organizations

An organization owns projects. Its members each hold one fixed role: `OWNER`, `ADMIN` or `MEMBER`.

| Route                                                     | Body                  | Action                       | Success                                                                        |
|-----------------------------------------------------------|-----------------------|------------------------------|--------------------------------------------------------------------------------|
| `POST /organizations`                                     | `{name}`              |                              | `201` with the organization; the creator is its `OWNER`                        |
| `GET /organizations`                                      |                       |                              | `200` with a page of the user's organizations in join order, with their `role` |
| `GET /organizations/:orgKey`                              |                       | `organization:read`          | `200` with the organization                                                    |
| `PUT /organizations/:orgKey`                              | `{name}`              | `organization:update`        | `200` with the organization                                                    |
| `DELETE /organizations/:orgKey`                           |                       | `organization:delete`        | `200` with no data                                                             |
| `POST /organizations/:orgKey/projects`                    | `{name, description}` | `project:create`             | `201` with the project; the creator is its `OWNER`                             |
| `GET /organizations/:orgKey/projects`                     |                       | `organization:read`          | `200` with a page of the organization's projects the user may read             |
| `GET /organizations/:orgKey/members`                      |                       | `organization:read`          | `200` with a page of the members, in the order they joined                     |
| `PUT /organizations/:orgKey/members/:userId`              | `{role}`              | `organization_member:manage` | `200` with the member                                                          |
| `DELETE /organizations/:orgKey/members/:userId`           |                       | `organization_member:manage` | `200` with no data                                                             |
| `DELETE /organizations/:orgKey/members/me`                |                       | `organization:read`          | `200` with no data; the user leaves                                            |
| `POST /organizations/:orgKey/invitations`                 | `{email, role}`       | `organization_member:manage` | `201` with the invitation and `email_sent`                                     |
| `GET /organizations/:orgKey/invitations`                  |                       | `organization_member:manage` | `200` with a page of pending invitations, expired ones included                |
| `DELETE /organizations/:orgKey/invitations/:invitationId` |                       | `organization_member:manage` | `200` with no data                                                             |
| `POST /accept-organization-invitation`                    | `{token}`             |                              | `200` with the organization                                                    |

| Status | When                                                                                                                                                                                                                                               |
|--------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name` missing or over 255 characters, `role` missing or not `OWNER`, `ADMIN` or `MEMBER`, an invalid email, `token` missing, or a non-numeric id                                                                                    |
| `403`  | The user's role doesn't allow the action, an admin grants, changes or removes `OWNER` or invites as `OWNER`, or the user accepts an invitation sent to another email                                                                               |
| `404`  | The user isn't a member of the organization, or the organization, member or invitation doesn't exist, or the invitation was revoked or accepted, or has expired                                                                                    |
| `409`  | The email belongs to a member, another invitation to it was created at the same moment, the user accepting is already a member or the change would leave no `OWNER`                                                                                |
| `429`  | The user sent 50 invitation emails, or the email received 5, in the last 24 hours, counting project invitations too (see [Invitations](#invitations))                                                                                              |

- An organization is `{id, key, name, created_at, updated_at}`.
- A member is `{user_id, name, email, image, role, joined_at}`; `:userId` is its `user_id`.
- `PUT .../members/:userId` with the role the member already holds answers `200` and changes and records nothing.
- An invitation is `{id, organization_id, email, role, invited_by, expires_at, created_at}`.
- A `key` is generated like a [project key](#projects-and-environments) and never changes. `role` is passed by name.
- Signing up, and a first Google sign-in that creates the user, also create a personal organization named after them,
  with them as `OWNER`, in the same transaction. It is an ordinary organization, but as their first membership it comes
  first in `GET /organizations`, which the client opens when it has no last-used organization.
- Owners and admins act as `OWNER` on every project in the organization without being its members (see
  [Authorization](#authorization)). Members reach only the projects they're members of.
- Every project member is a member of the project's organization: accepting a project invitation also adds the invitee
  as a `MEMBER` if they aren't one.
- Only an `OWNER` grants, changes or removes `OWNER`, or invites as `OWNER`. What each role may do otherwise is in
  [Organization roles](#organization-roles).
- An organization always keeps an `OWNER`. Leaving, removal or a role change that would drop the last one answers
  `409`. Every member change holds the organization's [lock](#concurrency), so two owners can't both leave.
- A role change, removal or leave also matches the role it was checked against in the `UPDATE`
  (`OrganizationRepository.SetMemberRole` and `DeleteMember`), as a backstop to the lock.
- Leaving or being removed also removes the user from every project in the organization
  (`AccessRepository.DeleteMembershipsInOrganization`), even as a project's last `OWNER`.
- Invitations work like [project invitations](#invitations): the email links to
  `mail.accept_organization_invitation_url?token=<token>`, the token expires after 7 days, inviting the same email again
  resends, and the invitee accepts while signed in with the invited email. Both kinds share the invitation email
  limits. The email names the inviter's email and the role, but not the organization.
- Sending an invitation and changing a member's role are [session-only](#api-key-authentication). A personal key can
  still list and revoke invitations and remove members.
- Deleting an organization deletes its projects as deleting a project does, then its members and pending invitations,
  in one transaction.
- [Deleting an account](#account-deletion) deletes every organization whose only `OWNER` is that user, even when others
  are in it, and leaves the rest.

### Projects and environments

A project is created in an organization with `POST /organizations/:orgKey/projects`
(see [Organizations](#organizations)).

| Route                                                      | Body                           | Action                | Success                                             |
|------------------------------------------------------------|--------------------------------|-----------------------|-----------------------------------------------------|
| `GET /projects`                                            |                                |                       | `200` with a page of the projects the user may read |
| `GET /projects/:projectKey`                                |                                | `project:read`        | `200` with the project                              |
| `PUT /projects/:projectKey`                                | `{name, description}`          | `project:update`      | `200` with the project                              |
| `DELETE /projects/:projectKey`                             |                                | `project:delete`      | `200` with no data                                  |
| `GET /projects/access`                                     |                                |                       | `200` with the user's access on each project        |
| `GET /projects/:projectKey/access`                         |                                | `project:read`        | `200` with the user's access on the project         |
| `POST /projects/:projectKey/environments`                  | `{name, description}`          | `environment:create`  | `201` with the environment                          |
| `GET /projects/:projectKey/environments`                   |                                | `project:read`        | `200` with a page of the project's environments     |
| `PUT /projects/:projectKey/environments/:environmentId`    | `{version, name, description}` | `environment:update`  | `200` with the environment                          |
| `DELETE /projects/:projectKey/environments/:environmentId` |                                | `environment:delete`  | `200` with no data                                  |
| `PUT /projects/:projectKey/environment-protection`         | `{environment_id, protected}`  | `environment:protect` | `200` with the environment                          |

| Status | When                                                                                                                                                                                                                                                              |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name` missing or over 255 characters, `version` missing on update, `environment_id` or `protected` missing on protection, or a non-numeric environment id                                                                                          |
| `403`  | The user is a member but isn't allowed the action                                                                                                                                                                                                                 |
| `404`  | The user isn't a member of the project, or the project or environment doesn't exist                                                                                                                                                                               |
| `409`  | The project already has an environment with that key, `version` isn't the environment's current one (`environment was changed since you read it`), or a delete names a protected environment (`environment is protected: turn protection off before deleting it`) |

- A project is `{id, key, name, description, organization_id, created_at, updated_at}`. `description` is optional.
  `GET /projects` lists projects across every organization the user belongs to.
- `GET /projects` and `GET /projects/access` leave out projects where `decide` refuses the user `project:read`, so a
  member can't list a project they can't open.
- A project `key` is a random UUID v4 encoded as unpadded base64url: 22 characters of `A-Z a-z 0-9 - _`. It is unique
  across all projects, deleted ones included, and never changes. Routes take the key so URLs never show the numeric
  `id`; responses keep `id` and `project_id` for clients to use internally.
- An environment is `{id, project_id, key, name, description, protected, version, created_at, updated_at}`. `version`
  starts at 1 and goes up by 1 on every update, and a PUT names the version it read, so of two concurrent edits the
  later fails.
- `protected` starts `false`. While it is `true`, changes that reach the environment wait in a
  [change request](#change-requests), and the environment can't be deleted. `PUT .../environment-protection` sets it
  and leaves `version` alone; PUT on the environment ignores it. Only owners can set it, in a signed-in session, and
  the route takes the id in its body because its action is owner-only, not an `ENVIRONMENT` action.
- An environment `key` is derived from its name on creation: lowercased, with each whitespace run replaced by `_`. It
  allows only `a-z 0-9 _ -`, is at most 64 characters, is unique within the project and never changes, even on rename.
- An `:environmentId` must belong to `:projectKey`, or the route answers `404` before any authorization.
- Deletes are soft. Deleting a project also deletes its environments, protected ones included, flags, change requests,
  context attributes, rollout strategies, segments, pending invitations, API keys, members, and its own roles and
  policies. Deleting an environment deletes its flags and change requests and frees its key;
  statements naming the key stay, so an environment created later with that key falls under them.

### Flags

A flag lives in one environment. Flag routes take the environment's numeric id, like the environment routes. In a
protected environment, each route that writes answers `202` with a [change request](#change-requests) instead of
applying.

| Route                                                                                            | Body                                                                                           | Action             | Success                                                                    |
|--------------------------------------------------------------------------------------------------|------------------------------------------------------------------------------------------------|--------------------|----------------------------------------------------------------------------|
| `POST /projects/:projectKey/environments/:environmentId/flags`                                   | `{key, name, description, type, enabled, tags, temporary, rules, rollout, starts_at, ends_at}` | `flag:create`      | `201` with the flag                                                        |
| `GET /projects/:projectKey/environments/:environmentId/flags`                                    |                                                                                                | `environment:read` | `200` with a page of the [matching](#finding-flags) flags, by `id`         |
| `GET /projects/:projectKey/environments/:environmentId/flag-tags`                                |                                                                                                | `environment:read` | `200` with the [tags](#finding-flags) the environment's flags use          |
| `GET /projects/:projectKey/environments/:environmentId/flags/:flagId`                            |                                                                                                | `environment:read` | `200` with the flag                                                        |
| `POST /projects/:projectKey/environments/:environmentId/flags/:flagId/test`                      | `{data}`                                                                                       | `environment:read` | `200` with the [test result](#testing-a-flag)                              |
| `PUT /projects/:projectKey/environments/:environmentId/flags/:flagId`                            | `{version, name, description, rules, rollout, starts_at, ends_at}`                             | `flag:update`      | `200` with the flag                                                        |
| `GET /projects/:projectKey/environments/:environmentId/flags/:flagId/versions`                   |                                                                                                | `environment:read` | `200` with a page of the flag's [versions](#version-history), newest first |
| `POST /projects/:projectKey/environments/:environmentId/flags/:flagId/versions/:version/restore` | `{version}`                                                                                    | `flag:update`      | `200` with the flag                                                        |
| `PATCH /projects/:projectKey/environments/:environmentId/flags/:flagId`                          | `{enabled, tags, temporary}`                                                                   | `flag:update`      | `200` with the flag                                                        |
| `POST /projects/:projectKey/environments/:environmentId/flags/archive`                           | `{flag_ids}`                                                                                   | `flag:update`      | `200` with the flags it archived; see [Archiving](#archiving)              |
| `POST /projects/:projectKey/environments/:environmentId/flags/unarchive`                         | `{flag_ids}`                                                                                   | `flag:update`      | `200` with the flags it unarchived                                         |
| `GET /projects/:projectKey/environments/:environmentId/flags/compare`                            |                                                                                                | `environment:read` | `200` with a page of flag pairs; see [Promoting flags](#promoting-flags)   |
| `POST /projects/:projectKey/environments/:environmentId/flags/promote`                           | `{source_environment_id, flags}`                                                               | `flag:update`      | `200` with the promoted flags                                              |
| `DELETE /projects/:projectKey/environments/:environmentId/flags/:flagId`                         |                                                                                                | `flag:delete`      | `200` with no data                                                         |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"key": "new-checkout", "name": "New checkout", "type": "BOOLEAN",
       "rules": [{"expression": "Rider.age > 20", "value": true}, {"value": false}]}'
```

| Status | When                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                               |
|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field (`key`, `name`, `type` on create; `version`, `name`, `rules`, `starts_at` on update; one of `enabled`, `tags` and `temporary` on PATCH; `data` on test; `version` on restore; `flag_ids` on archive and unarchive), a rule without `value`, an invalid key, an unknown type, a rule value of another type, a rule with a syntax error, a rule naming a segment the project doesn't have, a rule without an expression before the last, an unknown or repeated rule `id`, more than 50 rules, `ends_at` not after `starts_at`, `name` over 255 characters, an invalid or repeated tag, more than 20 tags, an invalid [`rollout`](#rollouts), `archived` other than `true` or `false`, more than 100 `flag_ids`, a repeated flag id or one not in the environment, or a non-numeric id |
| `403`  | The user isn't allowed the route's action in the environment                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                       |
| `404`  | The user isn't a member of the project, or the environment, flag or version doesn't exist                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `409`  | The environment already has a flag with that key, `version` isn't the flag's current one (`flag was changed since you read it`), a flag to archive is on (`flag <key> is on: turn it off before archiving it`), a PUT, PATCH or restore names an archived flag (`flag is archived`), or, in a protected environment, a flag it names already has a pending [change request](#change-requests) (`dark: a change request is already pending (#12)`)                                                                                                                                                                                                                                                                                                                                                                  |

- A flag is `{id, environment_id, key, name, description, type, enabled, tags, temporary, rules, rollout, starts_at,
  ends_at, archived_at, last_evaluated_at, version, created_at, updated_at}`. Nothing reports usage yet, so
  `last_evaluated_at` stays `null`. `GET .../flags` lists a shorter form; see [Finding flags](#finding-flags).
- `key` allows only `a-z 0-9 _ -`, is at most 64 characters and is unique within the environment. It and `type` are
  set on create and never change. `type` is `BOOLEAN`, `STRING`, `NUMBER` or `JSON`.
- `rules` is the flag's targeting, in evaluation order: each rule is `{id, expression, value}`, and the first rule whose
  expression matches decides the value. The flag stores no default or off value; when no rule matches, or the flag is
  off or outside its schedule, the calling service uses the default it passes in.
- A rule's `value` is a JSON value of the flag's type: `true`, `"blue"`, `4.5`, or an object or array for `JSON`.
  Rules are stored as JSONB, so a `JSON` value's object keys come back in PostgreSQL's order and a repeated key keeps
  its last value. JSONB can't hold an unpaired surrogate escape, so one anywhere in the value answers
  `400 rule N: invalid input: value can't contain an unpaired surrogate escape`.
- A rule's `expression` is a [rule](../evaluation-engine/README.md#rule-language). Saving checks each one with the
  engine's [`Inspect`](../evaluation-engine/README.md#inspecting-rules), so a malformed rule, or one past the
  [size limits](#evaluate), answers
  `400 rule N: invalid rule: ...`. A rule with no expression, or a blank one, matches everyone and is returned with
  `"expression": null`; only the last rule may leave it out.
- Saving doesn't compare rules with the project's [context attributes](#context-attributes);
  `POST .../attributes/check` reports mismatches as warnings.
- A rule can refer to the project's [segments](#segments) with `in segment "<key>"`. Saving checks that each key names
  one of them, or answers `400 rule N: invalid input: unknown segment "vip"`. The save and a segment delete both hold
  the project's [lock](#concurrency), so a segment can't be deleted while a save that uses it is in flight.
- Each save, restore or promote also records what the flag refers to, from the same `Inspect`: the segment keys its
  rules use, and the attribute paths they compare plus the rollout's `config.attribute` (`flagReferences` in
  `internal/core/service/flag.go`). The [segment](#flags-using-a-segment) and [attribute](#flags-using-an-attribute)
  usage lists and the segment delete check look these up by index instead of reading rules.
- A rule sent without `id` gets a new one. Send a rule's `id` back to keep it across edits; an `id` that isn't one of
  the flag's current rules, or that appears twice, answers `400`.
- A flag has at most 50 rules (`maxFlagRules` in `internal/core/service/flag.go`), or none. Errors about one rule start
  with its position, such as `rule 2: invalid input: value must match type STRING`.
- A rule's `value` is at most 32 KiB once compacted, and a flag's expressions and values are at most 64 KiB together
  (`maxRuleValueBytes` and `maxFlagRulesBytes` in `internal/core/service/flag.go`), so lists and versions stay small.
- `starts_at` defaults to the time of creation. `ends_at` is optional and must be after `starts_at`.
- `tags` label the flag for the [list filter](#finding-flags): up to 20 (`maxFlagTags` in
  `internal/core/service/flag.go`), each like a key (`a-z 0-9 _ -`, at most 64 characters), none repeated. They come
  back sorted.
- `temporary` marks a flag meant to be removed once its rollout is done, as opposed to a permanent one such as a kill
  switch. It defaults to `true` on create.
- `tags` and `temporary` belong to the flag in its environment, like `name`, and aren't part of its
  [versions](#version-history).
- `rules` is optional on create and required on PUT, where `[]` clears them. PUT replaces every field except `key`,
  `type`, `enabled`, `tags` and `temporary`, so an omitted `description`, `rollout` or `ends_at` becomes `null`.
- PUT must send the `version` it read. Each PUT adds 1 in the same conditional `UPDATE` (`FlagRepository.Update`), so
  of two concurrent edits from one version, the second answers `409` instead of overwriting the first.
- PATCH sets any of `enabled`, `tags` and `temporary`, leaving out the others, without changing `version`
  (`FlagRepository.Patch`), so it never makes an open edit answer `409`, and a PUT never undoes it. Its `tags`
  replaces the list, and `[]` clears it.
- PATCH leaves out a field the flag already has (`FlagDomainService.CheckPatch`), so `{"enabled": true}` on a flag
  that is on answers `200` with the flag, writing nothing and recording no event, and raises no change request.
- A `:flagId` must belong to `:environmentId`, or the route answers `404`.
- Deletes are soft and free the key.
- Creating a flag, a PUT, and a PATCH that sets `enabled` publish the flag to SDKs once they commit; see
  [Publishing to SDKs](#publishing-to-sdks).

#### Finding flags

`GET .../flags` takes these beside `cursor` and `limit`. They combine, and the list still pages by `id`:

```sh
curl 'localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags?q=checkout&tag=pricing&tag=web' \
  -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN"
```

| Query      | Meaning                                                                                       |
|------------|-----------------------------------------------------------------------------------------------|
| `q`        | Flags whose key or name contains it, ignoring case and the spaces around it                   |
| `tag`      | Flags with this tag. Repeat it for flags with every one                                       |
| `archived` | `true` lists only [archived](#archiving) flags; `false` or omitted lists only the active ones |

Each item is `{id, environment_id, key, name, description, type, enabled, tags, temporary, rollout, starts_at, ends_at,
archived_at}`: what a list shows, without the `rules` that can reach 64 KB a flag, `version`, `last_evaluated_at`,
`created_at` or `updated_at`. `GET .../flags/:flagId` answers the whole flag, including the `version` a PUT needs.

`GET .../flag-tags` lists the tags the environment's flags use, archived flags included, sorted, for a tag filter or
suggestions. It isn't paged:

```json
{"data": ["checkout", "pricing", "web"]}
```

#### Archiving

`POST .../flags/archive` retires flags without deleting them, keeping their history, and `POST .../flags/unarchive`
brings them back:

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags/archive \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"flag_ids": [7, 9]}'
```

- Both take 1 to 100 ids (`maxArchivedFlags` in `internal/core/service/flag.go`) and change all of them or none. A
  repeated id, or one that isn't a flag in the environment, answers `400`.
- Only a flag that's off can be archived, so archiving never changes what services get. If one is on, the request
  answers `409` naming it. Archiving and PATCH both hold the project's [lock](#concurrency), so none can be turned on
  in between.
- `archived_at` is when the flag was archived, or `null` while it's active. Archiving an archived flag keeps its
  `archived_at`, and unarchiving an active one changes nothing. An unarchived flag is still off.
- Both answer the flags they changed, in id order, so a repeated call answers `{"data": []}`.
- An archived flag is read-only: PUT, PATCH and restore answer `409 flag is archived`. GET, the test route, its
  versions and DELETE work as before. It keeps its key, so no new flag can take the key until it's deleted.
- `GET .../flags` leaves archived flags out unless `archived=true`. `GET .../attributes/:attributeId/flags` still lists
  them, since their rules still use the attribute.
- Neither route changes `version` or saves a version.

#### Rollouts

A flag's `rollout` serves it to a percentage of subjects. It is a gate in front of the whole flag: subjects outside
the percentage get the calling service's default, and those inside it go through the rules as usual. It is the flag's
own copy, usually taken from one of the project's [rollout strategies](#rollout-strategies), and changing or deleting
the strategy never touches the flag.

```json
{"type": "GRADUAL", "starts_at": "2026-11-05T09:00:00Z",
 "config": {"schema": "v1", "attribute": "Rider.id",
            "steps": [{"after_minutes": 0, "percentage": 10}, {"after_minutes": 2880, "percentage": 100}]}}
```

- `type` is `PERCENTAGE` or `GRADUAL`, and `config` is laid out as in a [rollout strategy](#rollout-strategies).
  `starts_at` is required for `GRADUAL` and refused for `PERCENTAGE`. Unknown keys answer `400`.
- `starts_at` comes back in UTC, whatever offset it was sent with.
- A `GRADUAL` rollout serves the percentage of its last step whose time, `starts_at` plus `after_minutes`, has come,
  or 0 before the first step (`rolloutPercentage` in `internal/core/service/rollout.go`).
- Subjects are split by `config.attribute`, which must be one of the project's identifier
  [context attributes](#context-attributes) when it is set or changed. An attribute that stops being an identifier
  afterwards stays on the rollouts that use it.
- The subject's bucket comes from the engine's [rollout](../evaluation-engine/README.md#rollouts), seeded with the
  flag key, so a subject always lands in the same bucket for a flag, in every environment, and in an unrelated one
  for any other flag. Raising the percentage only adds subjects.
- A subject whose data lacks the attribute, or holds something other than a string or number there, is outside the
  rollout.
- `rollout` is part of the flag's [versions](#version-history); PATCH never changes it. Errors about it start with
  `rollout:`, such as `rollout: step 2: invalid input: percentage must be higher than the step before`.

#### Testing a flag

`POST .../flags/:flagId/test` evaluates the saved flag's rules against `data`, a JSON object (`{}` is allowed), and
says what a service would get:

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags/7/test \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"data": {"Rider": {"age": 40}}}'
```

```json
{"data": {"reason": "MATCHED", "rule_id": "k3VqQ0bXR1y2mJt8aPz4Lw", "value": "green", "rules": [
  {"id": "a9XcT1nEQe6Wd0LhV3sY7g", "matched": false, "error": "data does not fit rule: unknown identifier: Rider.plan"},
  {"id": "k3VqQ0bXR1y2mJt8aPz4Lw", "matched": true, "error": null}],
  "rollout": {"percentage": 25, "bucket": 5.75, "included": true, "error": null}}}
```

- `reason` is the first that applies: `DISABLED` (the flag is off), `NOT_STARTED` (before `starts_at`), `ENDED` (at or
  after `ends_at`), `NOT_IN_ROLLOUT` (outside the [rollout](#rollouts)), `NO_MATCH` (no rule matched), then `MATCHED`.
- `rollout` is `null` for a flag without one. Otherwise it holds the percentage served now, the subject's `bucket`
  from 0 to 99.99, and whether it is `included`, which is when `bucket < percentage`. `bucket` is `null` and `error`
  says why when the data has no usable identifier.
- The rules are evaluated whatever the reason, so a flag can be tested before it's turned on: `rule_id` names the rule
  that matched, or is `null`. `value` is that rule's value only when `reason` is `MATCHED`; otherwise it's `null`, and
  the service uses its own default.
- `rules` holds each evaluated rule in order, by `id`. Evaluation stops at the first match, so later rules aren't
  listed. A rule that fails, such as one naming an attribute `data` doesn't have, doesn't match, and its `error` says
  why; otherwise `error` is `null`.
- It tests what's saved, not unsaved edits. The engine keeps compiled rules by their text, so a PUT is picked up on
  the next test.
- Rules are evaluated with the project's current [segments](#segments), the ones they name
  (`SegmentRepository.FindByKeys`), so a segment edit shows on the next test without a new flag version.
- A rule whose segment doesn't fit `data` fails like any other, with an `error` such as
  `data does not fit rule: segment "beta-riders": unknown identifier: Rider.age`.
- It changes nothing: `version`, `updated_at` and `last_evaluated_at` stay as they were.

#### Version history

Every create, PUT and restore saves the flag's `name`, `description`, `rules`, `rollout`, `starts_at` and `ends_at` as
a version, in the same transaction (`FlagVersionRepository.Create`). `GET .../flags/:flagId/versions` lists them, and a
restore brings one back:

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags/7/versions/1/restore \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"version": 3}'
```

- A version is `{version, name, description, rules, rollout, starts_at, ends_at, created_by, created_at}`: the fields
  as that save left them, the name of the user who saved them, and when. A version saved before migration `000020` has
  `rollout: null`.
- A version's `starts_at` and `ends_at` come back in UTC, even for a version saved with another offset.
- PATCH saves no version, since it leaves `version` alone, so `enabled`, `tags` and `temporary` aren't part of one.
- The list pages by `version`, newest first: `next_cursor` is the last version on the page.
- A restore writes version `:version`'s fields as the flag's next version, keeping its rule ids, and answers with the
  flag. The body's `version` is the flag's current one, as on PUT, so restoring over a newer edit answers `409`.
  `enabled` stays as it is.
- A restore validates the version's rules and rollout as a PUT does, so one the engine rejects, or one naming a deleted
  [segment](#segments), answers `400`. A version the flag doesn't have answers `404`.
- Versions are never changed or deleted. They stay when the flag is deleted, but its routes answer `404`.
- A flag created before migration `000018` starts its history at the version it had when the migration ran.

#### Promoting flags

Promotion copies flags from a source environment into the target, the `:environmentId` of the route, in one step.
`GET .../flags/compare?source_environment_id=1` shows what would change, and `POST .../flags/promote` applies it. A
flag is matched across environments by its `key`:

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags/promote \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"source_environment_id": 1, "flags": [{"key": "new-checkout", "version": 4, "target_version": 2},
                                           {"key": "tip-presets", "version": 1, "target_version": null}]}'
```

| Query                   | Meaning                                                                                       |
|-------------------------|-----------------------------------------------------------------------------------------------|
| `source_environment_id` | Required. Another environment of the project, which the user is allowed `environment:read` in |
| `differs`               | `true` lists only the flags promotion would change; `false` or omitted lists them all         |

- Compare pages through the source's active flags by `id`. Each item is `{source, target}`: the source flag, and the
  target's flag with the same key, archived or not, or `null`.
- A flag differs when the target has none with its key, or their `type`, `name`, `description`, `rules`, `rollout`
  (apart from its `starts_at`), `starts_at`, `ends_at`, `tags` or `temporary` differ. `enabled` doesn't count, and
  neither does `starts_at` when both have passed, as a flag created without one starts when it's created. Rule ids do
  count, so flags created separately in each environment differ until a first promotion copies the source's rules.
- Promote takes 1 to 100 flags (`maxPromotedFlags` in `internal/core/service/flag.go`), each with the source
  `version` and the target's `target_version` the caller previewed. `target_version: null` means the target has
  no flag with that key and promotion creates one.
- Promotion copies `name`, `description`, `rules` with their ids, `rollout`, `starts_at`, `ends_at`, `tags` and
  `temporary`. The target keeps its `enabled`, and a flag it creates is off.
- The target also keeps its `starts_at` when both have passed, so promoting doesn't change a start that no longer
  matters, unless the source's `ends_at` isn't after it; then the source's is copied (`promotedStart`).
- An update saves a new [version](#version-history) of the target's flag, as PUT does, and keeps its id and history;
  `tags` and `temporary` are then set as PATCH sets them. A created flag starts at version 1.
- A `GRADUAL` rollout starts its ramp at the time of promotion, unless the target already has a `GRADUAL` rollout
  with the same `config`, which keeps its `starts_at` (`promotedRollout`). A `PERCENTAGE` rollout is copied as it is.
- Rules and the rollout are validated as on PUT, so a rollout whose attribute is no longer an identifier answers
  `400`.
- Every check runs before anything is written, and the writes share one transaction, so all the flags are promoted or
  none are. Errors about one flag start with its key, such as `new-checkout: flag was changed since you read it`.
- The route guard checks `flag:update` in the target. The service then checks `environment:read` in the source, and
  `flag:create` in the target when a flag is created.

| Status | When                                                                                                                                                                                                                                                                                                                                                                     |
|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | `source_environment_id` missing, not a number, the target itself or not an environment of the project, `differs` other than `true` or `false`, `flags` missing or empty or over 100, a flag without `key` or `version`, a repeated key, a key the source doesn't have, or rules or a rollout that fail validation                                                        |
| `403`  | The user isn't allowed the route's action in the target, `environment:read` in the source, or `flag:create` in the target when a flag is created                                                                                                                                                                                                                         |
| `404`  | The user isn't a member of the project, or the target environment doesn't exist                                                                                                                                                                                                                                                                                          |
| `409`  | A `version` or `target_version` isn't the flag's current one, or the target flag is gone (`flag was changed since you read it`), the target has the key while `target_version` is `null`, the source or target flag is archived, the target's flag has another type, or, in a protected target, a flag it names already has a pending [change request](#change-requests) |

### SDK

An SDK keeps one environment's flags in memory, kept current by the
[distribution plane](../distribution-plane/README.md), a Centrifugo server that holds every SDK connection. These
routes give an SDK what it needs to connect; it calls them with a project [API key](#api-key-authentication) scoped to
`environment:read`, though a personal key or a session works too. Unlike other environment routes, they name the
environment by its `key`, such as `production`, so an SDK is configured with names rather than ids.

| Route                                                   | Body | Action             | Success                                                                  |
|---------------------------------------------------------|------|--------------------|--------------------------------------------------------------------------|
| `POST /projects/:projectKey/sdk/:environmentKey/tokens` |      | `environment:read` | `200` with `{connection_token, subscription_token, channel, expires_at}` |
| `GET /projects/:projectKey/sdk/:environmentKey/state`   |      | `environment:read` | `200` with `{offset, epoch, flags}`                                      |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/sdk/production/tokens \
  -H 'X-API-Version: 1.0' -H 'Authorization: Bearer bcn_k3vqzbxr7y2mabcdefghijklmn'
```

| Status | When                                                                                                                  |
|--------|-----------------------------------------------------------------------------------------------------------------------|
| `403`  | The key or user isn't allowed `environment:read` in the environment                                                   |
| `404`  | The user isn't a member of the project, the key belongs to another project, or no live environment has that key       |
| `503`  | `distribution.enabled` is `false` (`flag distribution is disabled`)                                                   |
| `503`  | `state` only: Centrifugo doesn't answer (`the distribution plane is unreachable`), with the cause logged              |

- `channel` is the environment's Centrifugo channel, `flags:<projectKey>:<environmentKey>`, such as
  `flags:x7Qm3kV2T0ab9LwZp4R1sA:production` (`Channel` in `distribution-plane`). Both keys never change, so neither
  does the channel. Centrifugo takes the namespace from the part before the first `:`, so every channel is in
  `flags`.
- An environment created with the key of a deleted one gets its channel too, so an SDK configured with that key
  follows the new environment.
- The tokens are Centrifugo JWTs signed with `distribution.token_secret` and valid for `distribution.token_exp`
  seconds. Both carry the same `sub`, `api_key:<id>` for a project key and `user:<id>` otherwise, and the subscription
  token adds `channel`. The connection token lets an SDK connect, and the subscription token lets it subscribe to its
  environment's channel only.
- An SDK asks for new tokens when Centrifugo asks it to refresh, so a revoked key gets `401` and loses its connection
  within `distribution.token_exp` seconds.
- `state` reads the channel's stream position from Centrifugo first, then the environment's live, unarchived flags
  by `id` (`SdkApplicationService.GetSdkState`). An SDK subscribes from that `offset` and `epoch`, so a change that
  commits between the two reads still reaches it, perhaps twice, which is harmless since each publication carries the
  whole flag.
- An SDK flag is `{key, type, enabled, rules, rollout, starts_at, ends_at, version, updated_at}`, the [flag](#flags)
  fields of the same names.

#### Publishing to SDKs

Once its transaction commits, creating a flag, a PUT, or a PATCH that sets `enabled` publishes the flag to its
environment's channel through Centrifugo's HTTP API (`FlagApplicationService.publish`):

```json
{"type": "flag.upserted", "flag": {"key": "new-checkout", "type": "BOOLEAN", "enabled": true, "rules": [...], ...}}
```

- The publish gives up after 2 seconds, and a client that disconnects first doesn't stop it. A failure is logged and
  the request still succeeds; SDKs then get the change at their next state load, after a restart or when Centrifugo
  can't replay what they missed.
- With `distribution.enabled` `false` nothing publishes, and no failure is logged.
- Nothing else publishes yet: a change request applied on approval, restore, promote, archive, unarchive, delete, an
  environment delete and segment edits leave SDKs with the flag as it was until their next state load.
- PATCH doesn't change `version`, so it can't order publications. Writes in one project commit one at a time
  ([Concurrency](#concurrency)), but two quick writes to one flag may still publish out of order.

### Context attributes

A project declares the attributes its services send in the data rules are evaluated against, such as `Rider.city`.
Rules are checked against them for warnings only: saving a flag never depends on them.

| Route                                                        | Body                                                       | Action             | Success                                                  |
|--------------------------------------------------------------|------------------------------------------------------------|--------------------|----------------------------------------------------------|
| `GET /projects/:projectKey/attributes`                       |                                                            | `project:read`     | `200` with a page of the project's attributes, by `path` |
| `POST /projects/:projectKey/attributes`                      | `{path, type, description, allowed_values, identifier}`    | `attribute:manage` | `201` with the attribute                                 |
| `POST /projects/:projectKey/attributes/import`               | `{sample}`                                                 | `attribute:manage` | `200` with `{added, skipped}`                            |
| `POST /projects/:projectKey/attributes/check`                | `{expressions}`                                            | `project:read`     | `200` with `{results}`, one per expression               |
| `PUT /projects/:projectKey/attributes/:attributeId`          | `{version, type, description, allowed_values, identifier}` | `attribute:manage` | `200` with the attribute                                 |
| `DELETE /projects/:projectKey/attributes/:attributeId`       |                                                            | `attribute:manage` | `200` with no data                                       |
| `GET /projects/:projectKey/attributes/:attributeId/flags`    |                                                            | `project:read`     | `200` with a page of the flags that use the attribute    |
| `GET /projects/:projectKey/attributes/:attributeId/segments` |                                                            | `project:read`     | `200` with a page of the segments that use the attribute |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/attributes/check \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"expressions": ["Rider.city == \"MUM\" and Rider.plan == \"pro\"", "Rider.age >"]}'
```

```json
{"data": {"results": [
  {"error": null, "warnings": [
    {"code": "UNEXPECTED_VALUE", "path": "Rider.city", "message": "\"MUM\" isn't an allowed value of Rider.city"},
    {"code": "UNKNOWN_ATTRIBUTE", "path": "Rider.plan", "message": "Rider.plan isn't a declared attribute"}]},
  {"error": "invalid rule: invalid expression \"Rider.age >\": syntax error: line 1:11 missing NUMBER at '<EOF>'",
   "warnings": []}]}}
```

| Status | When                                                                                                                                                                                                                                                              |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field (`path` and `type` on create; `version` and `type` on PUT; `sample`; `expressions`), an invalid path, an unknown type, allowed values or an identifier mark the type can't have, `expressions` outside 1 to 50, or a non-numeric id |
| `403`  | The user isn't allowed the route's action                                                                                                                                                                                                                         |
| `404`  | The user isn't a member of the project, or the attribute doesn't exist                                                                                                                                                                                            |
| `409`  | The project already has an attribute with that path, the path overlaps a declared one, the project has 500 attributes, or `version` isn't the attribute's current one (`attribute was changed since you read it`)                                                 |

- An attribute is `{id, project_id, path, type, description, allowed_values, identifier, version, created_at,
  updated_at}`.
- `path` is an identifier as rules write it: dot-separated parts of letters and digits, each starting with a
  letter, at most 255 characters. No part can be one of the rule language's
  [reserved words](../evaluation-engine/README.md#rule-language), such as `in` or `true`. It is case-sensitive like rule
  lookups, set on create and never changes.
- No path is a dotted prefix of another in the project, so `Rider` and `Rider.city` can't both be declared: one would
  be a value and the other an object.
- `type` is `NUMBER`, `STRING`, `BOOLEAN`, `NUMBER_LIST` or `STRING_LIST`, the types a comparison can expect (see the
  engine's [`Inspect`](../evaluation-engine/README.md#inspecting-rules)).
- `allowed_values` is only for `STRING` and `STRING_LIST`: 1 to 250 unique, non-empty values of at most 255
  characters. `[]` or none is stored as `null`.
- `identifier` marks an attribute that identifies a subject, which [rollouts](#rollouts) split subjects by; only
  `STRING` and `NUMBER` attributes can have it.
- A project has at most 500 attributes (`maxContextAttributes` in `internal/core/service/context_attribute.go`).
- The list is ordered by `path` byte by byte, so capitals sort first and paths sharing a first part stay together.
- PUT replaces `type`, `description`, `allowed_values` and `identifier`, and must send the `version` it read. Each PUT
  adds 1 in the same conditional `UPDATE` (`ContextAttributeRepository.Update`), like flags.
- Deletes are soft and free the path.
- Creates and imports check paths and the limit under the project's [lock](#concurrency), so concurrent requests
  can't declare overlapping paths or pass 500.

#### Importing from sample data

`POST .../attributes/import` takes `sample`, a JSON object a service would send, and declares every attribute in it
that isn't declared yet, in one transaction. `added` holds the new attributes, and `skipped` lists `{path, reason}` for
the rest. It answers `200` even when it adds nothing.

- Nested objects become dotted paths, and keys are read in sorted order, so the same sample always gives the same
  result.
- A string becomes `STRING`, a number `NUMBER` and a boolean `BOOLEAN`. A non-empty array of only strings becomes
  `STRING_LIST`, and one of only numbers `NUMBER_LIST`.
- Skipped, with a reason: `null`, empty or mixed arrays and arrays of objects, keys that aren't valid parts, paths
  over 255 characters or that use a reserved word, paths already declared or overlapping a declared one, and anything
  past 500 attributes.

#### Checking rules

`POST .../attributes/check` takes 1 to 50 rule expressions, such as a flag's rules as the user types them, and compares
each with the declared attributes. It saves nothing.

| Code                | When                                                                                                 |
|---------------------|------------------------------------------------------------------------------------------------------|
| `UNKNOWN_ATTRIBUTE` | The rule names a path the project doesn't declare                                                    |
| `WRONG_TYPE`        | The comparison expects another type than the attribute's, such as `Rider.age == "40"` for a `NUMBER` |
| `UNEXPECTED_VALUE`  | A string the rule compares with isn't one of the attribute's `allowed_values`                        |
| `UNKNOWN_SEGMENT`   | The rule refers to a key that isn't one of the project's [segments](#segments)                       |

- Each result has `error` and `warnings`. A blank expression has neither. A malformed one, or one past the engine's
  size limits, has `error` set and no warnings.
- A warning is `{code, path, message}`. `path` is the attribute's path, or the segment's key for `UNKNOWN_SEGMENT`.
  The keys of every expression are looked up together (`SegmentRepository.FindByKeys`).
- An attribute of the wrong type gets no `UNEXPECTED_VALUE` warning, and a warning repeated in one rule is listed once.

#### Flags using an attribute

`GET .../attributes/:attributeId/flags` lists `{id, key, name, environment_id, environment_key}` for each flag, by
`id`, with a rule that compares the attribute's path or refers to a [segment](#segments) that does, or a
[rollout](#rollouts) that splits subjects by it.

- It covers only the environments where the user is allowed `environment:read`, so a `DENY` on one environment hides
  its flags.
- Flags are matched on the [references](#flags) they record when saved: the path among their attribute paths, or one
  of the path's segments among their segment keys (`FlagRepository.FindByAttribute`). So `Rider.cityCode` never counts
  for `Rider.city`.
- It first reads every segment that uses the path, as [Segments using an attribute](#segments-using-an-attribute)
  finds them, and then pages only the flags. A flag doesn't say whether it uses the path directly or through a segment.

#### Segments using an attribute

`GET .../attributes/:attributeId/segments` lists the [segments](#segments), by `id`, whose expressions compare the
attribute's path.

- Segments belong to the project, so it lists them whatever environments the user may read.
- A page can hold fewer items than `limit`, even none, while `next_cursor` is set: candidates are found by the path's
  text in the expression (`SegmentRepository.FindByAttributeText`), then confirmed with the engine's `Inspect`.

### Rollout strategies

A project keeps rollout strategies: named rollouts that a flag copies into its own [`rollout`](#rollouts) and then
edits on its own.

| Route                                                         | Body                                         | Action                    | Success                                      |
|---------------------------------------------------------------|----------------------------------------------|---------------------------|----------------------------------------------|
| `GET /projects/:projectKey/rollout-strategies`                |                                              | `project:read`            | `200` with a page of the strategies, by `id` |
| `POST /projects/:projectKey/rollout-strategies`               | `{name, description, type, config}`          | `rollout_strategy:manage` | `201` with the strategy                      |
| `PUT /projects/:projectKey/rollout-strategies/:strategyId`    | `{version, name, description, type, config}` | `rollout_strategy:manage` | `200` with the strategy                      |
| `DELETE /projects/:projectKey/rollout-strategies/:strategyId` |                                              | `rollout_strategy:manage` | `200` with no data                           |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/rollout-strategies \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"name": "Weekly ramp", "type": "GRADUAL", "config": {"schema": "v1", "attribute": "Rider.id",
       "steps": [{"after_minutes": 0, "percentage": 10}, {"after_minutes": 2880, "percentage": 25},
                 {"after_minutes": 10080, "percentage": 100}]}}'
```

| Status | When                                                                                                                                                                                                                                                            |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name`, `type` or `config` missing, `version` missing on PUT, `name` over 255 characters, a `type` other than `PERCENTAGE` or `GRADUAL`, an invalid `config` or one with unknown keys, an attribute that isn't an identifier, or a non-numeric id |
| `403`  | The user isn't allowed the route's action                                                                                                                                                                                                                       |
| `404`  | The user isn't a member of the project, or the strategy doesn't exist or belongs to another project                                                                                                                                                             |
| `409`  | Another strategy in the project has the name, ignoring case, or `version` isn't the strategy's current one (`rollout strategy was changed since you read it`)                                                                                                   |

- A strategy is `{id, project_id, name, description, type, config, version, created_at, updated_at}`.
- `config.schema` is `v1`, and `config.attribute` is the path of one of the project's identifier
  [context attributes](#context-attributes). It is checked when it is set or changed, so a project needs an identifier
  attribute before it can have a rollout.
- A `PERCENTAGE` config has `percentage` and no `steps`. A `GRADUAL` one has 1 to 20 `steps` (`maxRolloutSteps` in
  `internal/core/service/rollout.go`) and no `percentage`.
- A percentage is from 0 to 100 with at most two decimals. A step's `after_minutes` is at most a year
  (`maxRolloutStepMinutes`), and both it and `percentage` must be higher than the step before.
- Step times are offsets, so a strategy fits any flag: the flag's copy adds the `starts_at` they count from.
- PUT must send the `version` it read. Each PUT adds 1 in the same conditional `UPDATE`
  (`RolloutStrategyRepository.Update`), like [policies](#policies).
- Deletes are soft and free the name. Flags keep their copies.

### Segments

A project keeps segments: named audiences, such as "Beta riders", that rules in any of its environments refer to with
`in segment "<key>"` (see the engine's [segments](../evaluation-engine/README.md#segments)). Changing a segment changes
every flag that uses it, so PUT on a segment that a flag in a protected environment uses answers `202` with a
[change request](#change-requests) instead of applying.

| Route                                                 | Body                                       | Action           | Success                                                    |
|-------------------------------------------------------|--------------------------------------------|------------------|------------------------------------------------------------|
| `GET /projects/:projectKey/segments`                  |                                            | `project:read`   | `200` with a page of the segments, by `id`                 |
| `POST /projects/:projectKey/segments`                 | `{key, name, description, expression}`     | `segment:manage` | `201` with the segment                                     |
| `PUT /projects/:projectKey/segments/:segmentId`       | `{version, name, description, expression}` | `segment:manage` | `200` with the segment                                     |
| `DELETE /projects/:projectKey/segments/:segmentId`    |                                            | `segment:manage` | `200` with no data                                         |
| `GET /projects/:projectKey/segments/:segmentId/flags` |                                            | `project:read`   | `200` with a page of the flags whose rules use the segment |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/segments \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"key": "beta-riders", "name": "Beta riders", "expression": "Rider.city == \"Pune\" and Rider.beta == true"}'
```

| Status | When                                                                                                                                                                                                                                                                                                                                                                |
|--------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field (`key`, `name` and `expression` on create; `version`, `name` and `expression` on PUT), an invalid key, `name` over 255 characters, a blank expression, one with a syntax error or past the engine's size limits (`invalid rule: ...`), one that refers to a segment (`a segment can't refer to another segment`), or a non-numeric id |
| `403`  | The user isn't allowed the route's action                                                                                                                                                                                                                                                                                                                           |
| `404`  | The user isn't a member of the project, or the segment doesn't exist or belongs to another project                                                                                                                                                                                                                                                                  |
| `409`  | The project already has a segment with the key, `version` isn't the segment's current one (`segment was changed since you read it`), a delete names a segment a flag uses (`segment is used by a flag: remove it from the flag's rules first`), or a PUT that needs approval names a segment with a pending [change request](#change-requests)                      |

- A segment is `{id, project_id, key, name, description, expression, version, created_at, updated_at}`.
- `key` is what rules write: `a-z 0-9 _ -`, at most 64 characters, unique within the project. It is set on create and
  never changes, so renaming a segment never breaks a rule.
- `expression` is a [rule](../evaluation-engine/README.md#rule-language), trimmed, and can't refer to another segment,
  so segments never nest. `POST .../attributes/check` checks it against the [context attributes](#context-attributes)
  like any rule.
- PUT must send the `version` it read. Each PUT adds 1 in the same conditional `UPDATE` (`SegmentRepository.Update`).
  Flags pick the change up on their next evaluation; their own `version` and [history](#version-history) don't change.
- Deletes are soft and free the key.

#### Deleting a segment

A segment can't be deleted while a flag's rules refer to it, so no rule can start failing because its segment is gone.

- A flag counts in every environment of the project, archived or not, whatever the caller may read; a deleted flag and
  a flag's [versions](#version-history) don't. The `409` names no flag, since it may be in an environment the caller
  can't read. `GET .../segments/:segmentId/flags` lists the ones they can.
- The delete looks the key up among the segment keys flags record when saved, in one indexed query
  (`FlagRepository.FindEnvironmentIdsBySegment`). A PUT finds the protected environments that use the segment the same
  way.
- The delete and a flag save both hold the project's [lock](#concurrency), so one waits for the other: a delete that
  comes second sees the saved flag, and a save that comes second answers `400 unknown segment`.

#### Flags using a segment

`GET .../segments/:segmentId/flags` lists `{id, key, name, environment_id, environment_key}` for each flag, by `id`,
with a rule that refers to the segment.

- It covers only the environments where the user is allowed `environment:read`, archived flags included.
- Flags are matched on the segment keys they record when saved (`FlagRepository.FindBySegment`), so
  `in segment "beta-riders-2"` and `Rider.plan == "beta-riders"` never count for the key `beta-riders`.

### Change requests

In a [protected environment](#projects-and-environments), a change waits as a request until someone allowed to approve
it does so. The route that makes the change is the same: it keeps its body and action, and answers `202` with the
request instead of `200` or `201`.

| Change                                                                                                             | In a protected environment           |
|--------------------------------------------------------------------------------------------------------------------|--------------------------------------|
| Flag create, PUT, PATCH (`enabled`, `tags`, `temporary`), delete, restore, archive and unarchive                   | Raises a request                     |
| [Promotion](#promoting-flags) into the environment                                                                 | Raises one request for all its flags |
| Segment PUT, when a non-deleted flag in a protected environment uses the segment, archived flags included          | Raises a request                     |
| Segment create and delete, segment PUT with no such flag, and writes to context attributes and rollout strategies  | Applies directly                     |

| Route                                                                 | Query                                  | Action                              | Success                                     |
|-----------------------------------------------------------------------|----------------------------------------|-------------------------------------|---------------------------------------------|
| `GET /projects/:projectKey/change-requests`                           | `status`, `environment_id`, pagination | `project:read`                      | `200` with a page of requests, newest first |
| `GET /projects/:projectKey/change-requests/:changeRequestId`          |                                        | `project:read`                      | `200` with the request                      |
| `POST /projects/:projectKey/change-requests/:changeRequestId/approve` |                                        | `project:read`, then in the service | `200` with the applied request              |
| `POST /projects/:projectKey/change-requests/:changeRequestId/close`   |                                        | `project:read`, then in the service | `200` with the closed request               |

```json
{"data": {"id": 9, "project_id": 5, "environment_id": 2, "type": "FLAG_PATCH", "status": "PENDING",
  "target_name": "checkout-v2",
  "change": {"schema": "v1", "flag_id": 7, "version": 3, "enabled": true, "before": {"enabled": false}},
  "created_by": {"user_id": 4, "name": "Ben", "email": "ben@example.com", "image": "https://..."},
  "updated_by": null, "created_at": "2026-11-09T14:02:11Z", "updated_at": null}}
```

| `type`                           | Raised by                                   | `change` holds                                                                     |
|----------------------------------|---------------------------------------------|------------------------------------------------------------------------------------|
| `FLAG_CREATE`                    | `POST .../flags`                            | The body                                                                           |
| `FLAG_UPDATE`                    | `PUT .../flags/:flagId`                     | `flag_id`, `version` and the body                                                  |
| `FLAG_PATCH`                     | `PATCH .../flags/:flagId`                   | `flag_id`, `version`, the fields that change, and `before` with their old values   |
| `FLAG_RESTORE`                   | `POST .../versions/:version/restore`        | `flag_id`, `version`, `restore_version`                                            |
| `FLAG_ARCHIVE`, `FLAG_UNARCHIVE` | `POST .../flags/archive`, `.../unarchive`   | `flags`, each `{id, key, version}`                                                 |
| `FLAG_PROMOTE`                   | `POST .../flags/promote`                    | The body                                                                           |
| `FLAG_DELETE`                    | `DELETE .../flags/:flagId`                  | `flag_id`, `key`, `version`                                                        |
| `SEGMENT_UPDATE`                 | `PUT .../segments/:segmentId`               | `segment_id`, `version` and the body                                               |

| Status | When                                                                                                                                                                                                                      |
|--------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | `status` other than `PENDING`, `APPLIED` or `CLOSED`, a non-numeric `environment_id` or id, or, on approve, a change that no longer validates, such as a new rollout attribute that is no longer an identifier            |
| `403`  | Any key or OAuth token on approve or close (`this route needs a signed-in session`), a missing action, closing someone else's request without being allowed to approve it, or `you can't approve your own change request` |
| `404`  | The user isn't a member of the project, the request doesn't exist or belongs to another project, or it is a flag request in an environment the user can't read                                                            |
| `409`  | The request isn't pending (`change request is no longer pending`), or its target or a segment it names changed or is gone (`dark: flag was changed since you read it`, `beta: segment was changed since you read it`)     |

- `status` is `PENDING`, `APPLIED` or `CLOSED`. `created_by` is the author, and `updated_by` is whoever approved or
  closed it. `environment_id` is `null` on a segment request, which can reach several environments.
- `target_name` is taken when the request is raised: the flag or segment key, or the number of flags, such as `3 flags`.
- Raising runs every check the direct write runs, so bad input and a stale `version` answer as they do there and raise
  nothing. It writes only the request. A create also checks that the key is free.
- A flag or segment has at most one pending request, so approving one never strands another. Raising a second answers
  `409` naming the waiting one, whatever its type or author, until that one is approved or closed:
  `dark: a change request is already pending (#12)` (`ChangeRequestDomainService.Raise`).
- Flags match by key in the request's environment: a create counts its key, and archive, unarchive and promote count
  every flag they name. Segment requests match by segment, and a flag request never blocks one.
- Raising, approving and closing hold the project's [lock](#concurrency), so two raises can't both pass the check
  and a request can't be approved twice or approved while it's being closed. A write also reads whether its
  environment is protected under that lock, so turning protection on can't let a write through without a request.
- Approving applies the request in the same transaction, through the same code as a direct write, so versions are
  saved and rules validated as usual.
- Approving fails if any target's `version` changed since the request was raised, such as through a direct write
  while protection was off. A `FLAG_PATCH` also fails if a `before` value changed, because PATCH doesn't bump
  `version`. A failed approval leaves the request `PENDING`: its author or an approver closes it, and the author
  raises a new one.
- A create, PUT, restore or promote request keeps the `id` and `version` of each segment its rules name, and approving
  fails if one changed or was deleted, even if it was then created again
  (`FlagDomainService.CheckSegmentsUnchanged`). A promote request also keeps each source flag's `tags` and
  `temporary`, and fails if they changed (`CheckSourcesUnchanged`). These aren't in the response's `change`.
- The applied change is recorded as the author's: `updated_by`, the [version history](#version-history) and the flag's
  or segment's audit event name them. The approver is on the request and on its `change_request.approved` event.
- A `GRADUAL` rollout a request sets starts at approval if its `starts_at` has passed by then, so a late approval
  doesn't jump to a later step. A future `starts_at`, or the one the flag already has, stays (`approvedRollout` in
  `internal/core/service/rollout.go`). Restoring keeps the version's `starts_at`, as a direct restore does.
- Whether a segment is in use is checked under the project's lock, as for [deleting one](#deleting-a-segment), so a
  flag save can't start using it during the check (`SegmentDomainService.ProtectedEnvironments`). A pending flag
  request doesn't count as using a segment: an edit to one only a pending request names applies directly, and that
  request can then no longer be approved.
- A request stays pending if protection is turned off, and outlives its author's access, like an invitation.

**Who can do what**

- Raising needs the route's own action, such as `flag:update` or `segment:manage`. API keys and [MCP](#mcp) tools can
  raise and read requests.
- Approving a flag request needs `change_request:approve` in its environment and `environment:read` to see it. Owners
  and organization admins have it; the built-in `EDITOR` role doesn't, and a [policy](#policies) can grant it on chosen
  environments.
- Approving a segment request needs `change_request:approve` in every protected environment using the segment at
  approval time, or `segment:manage` if none does any more.
- An author can't approve their own request unless they're an owner or organization admin, who can raise and approve a
  change straight away. A project key's author is its creator.
- Closing needs the same permission as approving, or being the author.
- Approve and close are [session-only](#api-key-authentication), so a project key can hold `change_request:approve` as a
  scope but can't use it.
- Lists leave out flag requests in environments the user can't read; `environment_id` narrows a list to one environment
  and leaves out segment requests.

### Invitations

| Route                                                    | Body               | Action          | Success                                                         |
|----------------------------------------------------------|--------------------|-----------------|-----------------------------------------------------------------|
| `POST /projects/:projectKey/invitations`                 | `{email, role_id}` | `member:invite` | `201` with the invitation and `email_sent`                      |
| `GET /projects/:projectKey/invitations`                  |                    | `member:invite` | `200` with a page of pending invitations, expired ones included |
| `GET /projects/:projectKey/invitations/roles`            |                    | `member:invite` | `200` with a page of the roles the user may invite with         |
| `DELETE /projects/:projectKey/invitations/:invitationId` |                    | `member:invite` | `200` with no data                                              |
| `POST /accept-invitation`                                | `{token}`          |                 | `200` with the project                                          |

| Status | When                                                                                                                                                                                                                                          |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `email`, `role_id` or `token` missing, an invalid email, a role that is neither built-in nor the project's, or a non-numeric invitation id                                                                                      |
| `403`  | The user isn't allowed `member:invite`, invites with `OWNER` without being an owner or with a role granting more than they have (`permission denied: the role grants <action> on <resource>`), or accepts an invitation sent to another email |
| `404`  | The user isn't a member of the project, or the invitation doesn't exist, was revoked or accepted, or has expired                                                                                                                              |
| `409`  | The email belongs to a project member, or another invitation to it was created at the same moment                                                                                                                                             |
| `429`  | The user sent 50 invitation emails, or the email received 5, in the last 24 hours (`too many invitation emails, try again later`)                                                                                                             |

- An invitation is `{id, project_id, email, role_id, role, invited_by, expires_at, created_at}`. `role_id` is a role
  from `GET /projects/:projectKey/roles` and `role` its name; `invited_by` is the inviter's name.
- Sending an invitation is [session-only](#api-key-authentication). Keys can still list and revoke invitations.
- Only an owner can invite with the built-in `OWNER` role. Anyone else can offer a role only if they are allowed
  everything it grants, so an invitation can't give more than its inviter has or escape a `DENY` they are under. Each
  catalog action the role allows is checked on `project/<key>`, or on `project/<key>/environment/*` and each
  environment (`InvitationDomainService.checkGrantable`).
- `GET .../invitations/roles` lists the roles that rule lets the user invite with, in the shape and order of
  `GET /projects/:projectKey/roles` (`InvitationDomainService.ListRoles`). It filters each page, so a page can hold
  fewer than `limit`, or none with a `next_cursor`; follow `next_cursor` to the end.
- For a user who isn't an owner, a page also ends before the role whose check would take it past 1,000,000 pattern
  tests: each statement's actions times the catalog's actions plus its resources times the checked resources
  (`maxRoleCheckTests` in `internal/core/service/invitation.go`, `checkTests` in `policy.go`). Its `next_cursor`
  points after the last role checked, and every page checks at least one role.
- The email links to `mail.accept_invitation_url?token=<token>`. The token is 26 random characters, stored only as its
  SHA-256, and expires after 7 days (`invitationLifetime` in `internal/core/service/invitation.go`).
- The email names the inviter by their sign-in email and leaves out the project and role names, so no text a member
  chose reaches someone outside Beacon: `alice@example.com invited you to join a project on Beacon.`
- If the email fails to send, the invitation is kept and the response has `email_sent: false`; nothing else records
  it.
- Inviting an email that already has a pending invitation revokes it and creates a new one with a new link, role and
  expiry. That is how to resend.
- In any 24 hours, a user sends at most 50 invitation emails and an email receives at most 5, from all inviters
  together. Project and [organization](#organizations) invitations share both counts (`maxInviterInvitationEmails`,
  `maxAddressInvitationEmails` and `invitationEmailWindow` in `internal/core/service/invitation.go`).
- Every invitation created counts, including resent, revoked and accepted ones and those whose email failed. Each
  invitation repository counts its own table (`CountSentBy` and `CountSentTo`), and `checkInvitationEmails` adds them.
  Past either limit, inviting answers `429` and changes nothing: a pending invitation stays as it was.
- Inviting locks the inviter, then the project or organization, before counting ([Concurrency](#concurrency)), so
  parallel invitations from one user stop at their limit. Parallel invitations from different users to one email aren't
  serialized, so each can take its last slot.
- The invitee accepts while signed in with the invited email, so a new user signs up with it first. Accepting makes
  them a member with the role, with the inviter as `created_by`, and works once. It also makes them a `MEMBER` of the
  project's organization if they aren't one.
- Revoking soft-deletes a pending invitation.

### Members

A project's members hold one or more roles on it and, optionally, an inline policy of their own.

| Route                                                 | Body                  | Action          | Success                                                    |
|-------------------------------------------------------|-----------------------|-----------------|------------------------------------------------------------|
| `GET /projects/:projectKey/members`                   |                       | `project:read`  | `200` with a page of the members, in the order they joined |
| `PUT /projects/:projectKey/members/:userId/roles`     | `{version, role_ids}` | `member:manage` | `200` with the member                                      |
| `PUT /projects/:projectKey/members/:userId/policy`    | `{version, document}` | `member:manage` | `200` with the member                                      |
| `DELETE /projects/:projectKey/members/:userId/policy` | `{version}`           | `member:manage` | `200` with the member                                      |
| `DELETE /projects/:projectKey/members/:userId`        |                       | `member:remove` | `200` with no data                                         |
| `DELETE /projects/:projectKey/members/me`             |                       |                 | `200` with no data; the user leaves the project            |

```sh
curl -X PUT localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/members/7/policy \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"version": 1, "document": {"schema": "v1", "statements": [
        {"effect": "DENY", "actions": ["flag:*"], "resources": ["project/*/environment/production"]}]}}'
```

| Status | When                                                                                                                                                                                                                                          |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `version`, `role_ids` or `document` missing, over 10 role ids, a repeated role id, a role that is neither built-in nor the project's, an invalid document (see [Policy documents](#policy-documents)), or a non-numeric user id |
| `403`  | The user isn't allowed the route's action, or a non-owner removes an owner                                                                                                                                                                    |
| `404`  | The user isn't a member of the project, or the user in the path isn't a member                                                                                                                                                                |
| `409`  | The change would leave the project without an `OWNER`, or `version` isn't the member's current one (`member was changed since you read it`)                                                                                                   |

- A member is `{user_id, name, email, image, roles, policy, version, joined_at}`; `:userId` is its `user_id`. `roles`
  is `[{id, name}]` by id, and `policy` is the inline policy document or `null`.
- Both PUTs and `DELETE .../policy` are [session-only](#api-key-authentication). Keys can still remove members.
- Both PUTs and `DELETE .../policy` must send the `version` they read. Each adds 1 in the same conditional `UPDATE`
  (`AccessRepository.BumpMemberVersion` for roles, `AccessRepository.SetMemberPolicy`,
  `AccessRepository.RemoveMemberPolicy`), so of two concurrent edits from one version, the second answers `409`.
- `DELETE .../policy` at the current `version` on a member with no policy answers `200` and changes nothing.
- `PUT .../roles` replaces the member's roles with `role_ids`, which holds 1 to 10 (`maxMemberRoles` in
  `internal/core/service/member.go`). Roles the member keeps are left in place. `joined_at` is when they became a member
  and never changes.
- A project always keeps an `OWNER`. Member changes hold the project's [lock](#concurrency), so two owners demoting
  each other can't both succeed. Removal from the [organization](#organizations) is the exception: its owners and
  admins still own the project.
- The inline policy applies to that member only, in addition to their roles. It names this project's resources only;
  `DELETE .../policy` clears it.
- Removing a member soft-deletes their membership and roles. Removing an owner needs an owner, except that a member can
  remove themselves, unless they are the last owner.
- Removal deletes the member only at the `version` it read (`AccessRepository.DeleteMember`), as a backstop to the
  lock.
- `DELETE .../members/me` removes the signed-in user under the same rules.

### Roles

A role is a named set of policies that members hold. The built-in roles `OWNER`, `EDITOR` and `VIEWER` exist in every
project and are read-only; a project adds its own.

| Route                                        | Body                                       | Action         | Success                                               |
|----------------------------------------------|--------------------------------------------|----------------|-------------------------------------------------------|
| `GET /projects/:projectKey/roles`            |                                            | `project:read` | `200` with a page of the built-in and project's roles |
| `POST /projects/:projectKey/roles`           | `{name, description, policy_ids}`          | `role:manage`  | `201` with the role                                   |
| `PUT /projects/:projectKey/roles/:roleId`    | `{version, name, description, policy_ids}` | `role:manage`  | `200` with the role                                   |
| `DELETE /projects/:projectKey/roles/:roleId` |                                            | `role:manage`  | `200` with no data                                    |

| Status | When                                                                                                                                                                                                                             |
|--------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name` missing or over 255 characters, `version` missing on PUT, over 10 policy ids, a repeated policy id, a policy that is neither built-in nor the project's, or a non-numeric role id                           |
| `403`  | The user isn't an owner, or the role is built-in                                                                                                                                                                                 |
| `404`  | The user isn't a member of the project, or the role doesn't exist or belongs to another project                                                                                                                                  |
| `409`  | Another role in the project or a built-in role has the name, ignoring case, `version` isn't the role's current one (`role was changed since you read it`), or, on delete, a member or unexpired pending invitation uses the role |

- A role is `{id, project_id, name, description, policies, version, created_at, updated_at}`. `project_id` is `null`
  for a built-in role, and `policies` is `[{id, name}]` by id.
- PUT is [session-only](#api-key-authentication). A personal key can still create and delete roles, which changes
  nobody's access.
- PUT must send the `version` it read. Each update adds 1 in the same conditional `UPDATE` (`RoleRepository.Update`),
  like [policies](#policies).
- `policy_ids` replaces the role's policies; an omitted or empty list leaves the role with none. A role holds at most 10
  (`maxRolePolicies` in `internal/core/service/role.go`), built-in ones and the project's own.
- A role in use can't be deleted: change those members' roles and revoke those invitations first.

### Policies

A policy is a [policy document](#policy-documents) with a name. The built-in policies `Full access`, `Editor access`
and `Viewer access` exist in every project and are read-only; a project adds its own.

| Route                                             | Body                                     | Action          | Success                                                  |
|---------------------------------------------------|------------------------------------------|-----------------|----------------------------------------------------------|
| `GET /projects/:projectKey/policies`              |                                          | `project:read`  | `200` with a page of the built-in and project's policies |
| `POST /projects/:projectKey/policies`             | `{name, description, document}`          | `policy:manage` | `201` with the policy                                    |
| `PUT /projects/:projectKey/policies/:policyId`    | `{version, name, description, document}` | `policy:manage` | `200` with the policy                                    |
| `DELETE /projects/:projectKey/policies/:policyId` |                                          | `policy:manage` | `200` with no data                                       |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/policies \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"name": "Release managers", "document": {"schema": "v1", "statements": [
        {"effect": "ALLOW", "actions": ["environment:read", "flag:*"],
         "resources": ["project/*/environment/production"]}]}}'
```

| Status | When                                                                                                                                                                                                      |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name`, `document` or `version` missing, `name` over 255 characters, an invalid document, or a non-numeric policy id                                                                        |
| `403`  | The user isn't an owner, or the policy is built-in                                                                                                                                                        |
| `404`  | The user isn't a member of the project, or the policy doesn't exist or belongs to another project                                                                                                         |
| `409`  | Another policy in the project or a built-in policy has the name, ignoring case, `version` isn't the policy's current one (`policy was changed since you read it`), or, on delete, a role holds the policy |

- A policy is `{id, project_id, name, description, document, version, created_at, updated_at}`. `project_id` is `null`
  for a built-in policy.
- PUT is [session-only](#api-key-authentication). A personal key can still create and delete policies, which changes
  nobody's access.
- PUT replaces the name, description and document, and must send the `version` it read. Each update adds 1 in the same
  conditional `UPDATE` (`PolicyRepository.Update`), like flags.
- A policy a role holds can't be deleted: take it off those roles first.

### Personal API keys

Personal API keys belong to a user, not a project, and let scripts and tools call Beacon as that user (see
[API key authentication](#api-key-authentication)). Every signed-in user can manage their own keys without a project
permission; a key can't manage keys.

| Route                           | Body                 | Action | Success                                                              |
|---------------------------------|----------------------|--------|----------------------------------------------------------------------|
| `POST /me/api-keys`             | `{name, expires_at}` |        | `201` with the key and its secret `key`                              |
| `GET /me/api-keys`              |                      |        | `200` with a page of the user's keys, expired ones included, by `id` |
| `DELETE /me/api-keys/:apiKeyId` |                      |        | `200` with no data                                                   |

| Status | When                                                                                                                |
|--------|---------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a blank `name` or one over 255 characters, an `expires_at` not in the future, or a non-numeric key id |
| `404`  | The key doesn't exist, is revoked or belongs to another user                                                        |

- A key is `{id, name, key_prefix, last_used_at, expires_at, created_at}`. Names needn't be unique; whitespace is trimmed.
- `expires_at` is optional; without it the key never expires.
- The secret is `bcn_u_` and 26 random lowercase base32 characters. Only the create response holds it, as `key`. The
  server stores its SHA-256; `key_prefix` is its first 10 characters.
- Ownership comes from the access token, never from a request field. Listing and revocation are restricted to that
  user; revoking soft-deletes the key. Project owners cannot manage another user's personal keys.
- Personal keys have no stored scopes: each request uses the owner's current roles and policies, not a snapshot of
  their access at creation.
- Password changes and signing out everywhere end sessions without revoking personal keys;
  [deleting the account](#account-deletion) revokes them.

### API keys

A project's API keys are for services. Each key is scoped to the actions it may use in its project (see
[API key authentication](#api-key-authentication)). Only owners manage them, from a signed-in session: the `api_key`
actions aren't in the [catalog](#actions-and-resources), so no policy can grant them, and the routes are `SessionOnly`,
so no API key can call them.

| Route                                             | Body                             | Action           | Success                                                       |
|---------------------------------------------------|----------------------------------|------------------|---------------------------------------------------------------|
| `POST /projects/:projectKey/api-keys`             | `{name, action_ids, expires_at}` | `api_key:create` | `201` with the key and its secret `key`                       |
| `GET /projects/:projectKey/api-keys`              |                                  | `api_key:read`   | `200` with a page of the keys, expired ones included, by `id` |
| `DELETE /projects/:projectKey/api-keys/:apiKeyId` |                                  | `api_key:revoke` | `200` with no data                                            |

```sh
curl -X POST localhost:9090/projects/x7Qm3kV2T0ab9LwZp4R1sA/api-keys \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"name": "checkout-service", "action_ids": [1, 13], "expires_at": "2027-01-22T00:00:00Z"}'
```

| Status | When                                                                                                                                                                                                              |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name` or `action_ids` missing, `name` over 255 characters, an unknown or repeated action id, more action ids than `GET /actions` lists, an `expires_at` not in the future, or a non-numeric key id |
| `403`  | An API key of either kind (`this route needs a signed-in session`), or a caller who isn't an owner (`permission denied: <action>`)                                                                                |
| `404`  | The user isn't a member of the project, or the key doesn't exist, is revoked or belongs to another project                                                                                                        |

- A key is `{id, project_id, name, key_prefix, scopes, created_by, last_used_at, expires_at, created_at}`. `scopes` is
  `[{action_id, action}]`, sorted by action name, and `created_by` is the creator's name. Action ids come from
  `GET /actions`.
- `expires_at` is optional; a key without it never expires. Names needn't be unique.
- The secret is `bcn_` and 26 random lowercase base32 characters. Only the create response holds it, as `key`; the
  server stores its SHA-256, and `key_prefix`, its first 8 characters, tells keys apart in lists.
- A scope must be in the catalog, so an `api_key` action's id is an unknown action id.
- Since no API key can create a project key, none can make one that outlives its own `expires_at`.
- Scopes are fixed. To change them, revoke the key and create another. Revoking soft-deletes the key.
- `last_used_at` is the key's last request, to the minute (see [API key authentication](#api-key-authentication)).

### Audit log

Every write in a project, and every change to an organization, its members, its invitations or its projects, records
who did what to which thing, and when, in the same transaction as the change. A rejected write records nothing.

| Route                                  | Body | Action                        | Success                                                      |
|----------------------------------------|------|-------------------------------|--------------------------------------------------------------|
| `GET /projects/:projectKey/audit-log`  |      | `project_audit_log:read`      | `200` with a page of the project's events, newest first      |
| `GET /organizations/:orgKey/audit-log` |      | `organization_audit_log:read` | `200` with a page of the organization's events, newest first |

```json
{"data": {"items": [{"id": 41, "type": "flag.enabled",
  "actor": {"user_id": 3, "name": "Asha", "email": "asha@example.com", "image": "https://..."},
  "api_key": {"id": 12, "name": "checkout-service"},
  "mcp": {"id": 12, "name": "checkout-service"},
  "target": {"id": 7, "name": "new-checkout"},
  "environment": {"id": 2, "key": "production", "name": "Production"},
  "created_at": "2026-11-04T14:02:11Z"}], "next_cursor": 40}}
```

| Status | When                                                                                                            |
|--------|-----------------------------------------------------------------------------------------------------------------|
| `403`  | The user isn't allowed `project_audit_log:read`, or their organization role lacks `organization_audit_log:read` |
| `404`  | The user isn't a member of the project or organization, or it doesn't exist                                     |

- Project owners can read the project's log. The built-in `EDITOR` and `VIEWER` roles can't; a policy can grant
  `project_audit_log:read`.
- An organization's `OWNER` and `ADMIN` can read its log; a `MEMBER` gets `403`.
- `actor` is the user who made the change. For a change made with a [project API key](#api-key-authentication), it is
  the key's creator and `api_key` names the key; otherwise `api_key` is `null`. A personal key's changes show as its
  user's, like a session's.
- `mcp` names what an [MCP tool](#mcp) made the change with, and is `null` for any other change.
  - With an [OAuth grant](#oauth), `id` is the grant's and `name` is what the app registered as, which nothing verifies.
    With a personal or project API key, they are the key's.
  - Both are taken when the event is written, and stay after the grant or key is revoked.
  - A signed-in session's access token has nothing to name, so `mcp` stays `null`, as it does on an event written before
    migration `000028`.
- `target.name` is taken when the event is written: the user's name for members, the email for invitations, the key
  for flags and segments, the path for attributes, and the name otherwise. A rename shows on the events after it.
- `environment` is the flag's environment on flag events and `null` on the others.
- The list pages by `id`, newest first: `next_cursor` is the last id on the page.
- Events are never changed or deleted. They stay after their target, environment, project or organization is deleted,
  but the log of a deleted project or organization answers `404`.
- Denied requests aren't recorded. Each authorization check is [logged](#logging) at `DEBUG` instead.

A project's log holds these events:

| `type`                                                                             | Written by                                                                                                                    |
|------------------------------------------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------|
| `project.created`                                                                  | `POST /organizations/:orgKey/projects`; it is also in the organization's log                                                  |
| `project.updated`                                                                  | `PUT /projects/:projectKey`                                                                                                   |
| `environment.created`, `environment.updated`, `environment.deleted`                | The [environment](#projects-and-environments) routes                                                                          |
| `environment.protected`, `environment.unprotected`                                 | [`PUT .../environment-protection`](#projects-and-environments), when the value changes                                        |
| `member.joined`                                                                    | `POST /accept-invitation`, with the invitee as the actor                                                                      |
| `member.roles_changed`, `member.policy_changed`                                    | `PUT .../members/:userId/roles`; `PUT` and `DELETE .../members/:userId/policy`; a `DELETE` with no policy gets none           |
| `member.removed`, `member.left`                                                    | `DELETE .../members/:userId`; `DELETE .../members/me`; leaving or removal from the organization                               |
| `invitation.created`, `invitation.revoked`                                         | The [invitation](#invitations) routes; inviting an email again is another `invitation.created`                                |
| `role.created`, `role.updated`, `role.deleted`                                     | The [role](#roles) routes                                                                                                     |
| `policy.created`, `policy.updated`, `policy.deleted`                               | The [policy](#policies) routes                                                                                                |
| `api_key.created`, `api_key.revoked`                                               | The [API key](#api-keys) routes                                                                                               |
| `attribute.created`, `attribute.updated`, `attribute.deleted`                      | The [context attribute](#context-attributes) routes; an import writes one `attribute.created` per attribute it adds           |
| `rollout_strategy.created`, `rollout_strategy.updated`, `rollout_strategy.deleted` | The [rollout strategy](#rollout-strategies) routes                                                                            |
| `segment.created`, `segment.updated`, `segment.deleted`                            | The [segment](#segments) routes                                                                                               |
| `flag.created`, `flag.updated`, `flag.restored`, `flag.deleted`                    | Flag create, PUT, restore and DELETE; a PATCH of `tags` or `temporary` is a `flag.updated`                                    |
| `flag.enabled`, `flag.disabled`                                                    | A PATCH of `enabled`. One that also sends `tags` or `temporary` writes a `flag.updated` too                                   |
| `flag.archived`, `flag.unarchived`                                                 | [Archiving](#archiving), one per flag it archives or unarchives; a flag already in that state gets none                       |
| `flag.promoted`                                                                    | [Promotion](#promoting-flags), one per flag in the target environment, created or updated                                     |
| `change_request.created`, `change_request.approved`, `change_request.closed`       | A write that [raises a request](#change-requests), approving it and closing it; approving also writes the change's own events |

An organization's log holds organization events only; changes inside a project stay in the project's log:

| `type`                                                               | Written by                                                                                                               |
|----------------------------------------------------------------------|--------------------------------------------------------------------------------------------------------------------------|
| `organization.created`                                               | `POST /organizations`, sign-up, and a first Google sign-in that creates the personal organization                        |
| `organization.updated`, `organization.deleted`                       | `PUT` and `DELETE /organizations/:orgKey`                                                                                |
| `organization_member.joined`                                         | `POST /accept-organization-invitation`, and `POST /accept-invitation` when it adds the invitee; the invitee is the actor |
| `organization_member.role_changed`                                   | `PUT .../members/:userId`                                                                                                |
| `organization_member.removed`, `organization_member.left`            | `DELETE .../members/:userId`; `DELETE .../members/me`                                                                    |
| `organization_invitation.created`, `organization_invitation.revoked` | The [organization](#organizations) invitation routes; inviting an email again is another `.created`                      |
| `project.created`, `project.deleted`                                 | `POST /organizations/:orgKey/projects`; `DELETE /projects/:projectKey`                                                   |

- Removing a member from an organization, or a member leaving it, also writes `member.removed` or `member.left` in
  each of its projects the user was in.
- Deleting an organization writes `project.deleted` for each of its projects, then `organization.deleted`.
- [Deleting an account](#account-deletion) writes those events for each organization it deletes, and
  `organization_member.left` and `member.left` for the organizations it leaves, with the user as the actor.
- An event names its target, not what changed: a flag's [versions](#version-history) hold its fields, and the target's
  own routes show its current state.

### MCP

`POST /mcp` is an [MCP](https://modelcontextprotocol.io) server, so AI tools such as Claude Code, Cursor and Copilot
can list, create, change and test flags. Each tool runs one of the routes above, as the caller and with the caller's
access, so a tool can do nothing its key can't.

| Route       | Body                     | Token | Success                                                       |
|-------------|--------------------------|-------|---------------------------------------------------------------|
| `POST /mcp` | One MCP JSON-RPC message | ✓     | `200` with the JSON-RPC response, or `202` for a notification |

| Status | When                                                                                                                                                                                      |
|--------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | The body isn't a JSON-RPC message; the SDK answers in plain text or as a JSON-RPC error, not `{"error": ...}`                                                                             |
| `401`  | No credential, or one that fails [authentication](#api-key-authentication), with `WWW-Authenticate: Bearer resource_metadata="<api.public_url>/.well-known/oauth-protected-resource/mcp"` |
| `405`  | Any method but `POST`                                                                                                                                                                     |

Connect with a [personal API key](#personal-api-keys):

```sh
claude mcp add --transport http beacon https://beacon.example.com/mcp \
  --header "Authorization: Bearer bcn_u_k3vqzbxr7y2mabcdefghijklmn"
```

```json
{"mcpServers": {"beacon": {"url": "https://beacon.example.com/mcp",
  "headers": {"Authorization": "Bearer bcn_u_k3vqzbxr7y2mabcdefghijklmn"}}}}
```

The JSON goes in Cursor's `.cursor/mcp.json`; VS Code's `.vscode/mcp.json` takes the same under `servers`, with
`"type": "http"`. Clients that connect to remote servers only through OAuth, such as claude.ai, Claude Desktop and
ChatGPT connectors, take just the URL and sign the user in with [OAuth](#oauth).

| Tool                               | Route                                                                 | Action             |
|------------------------------------|-----------------------------------------------------------------------|--------------------|
| `list_projects`                    | `GET /projects`                                                       |                    |
| `get_project`                      | `GET /projects/:projectKey`                                           | `project:read`     |
| `list_environments`                | `GET /projects/:projectKey/environments`                              | `project:read`     |
| `list_attributes`                  | `GET /projects/:projectKey/attributes`                                | `project:read`     |
| `list_segments`                    | `GET /projects/:projectKey/segments`                                  | `project:read`     |
| `list_rollout_strategies`          | `GET /projects/:projectKey/rollout-strategies`                        | `project:read`     |
| `check_rules`                      | `POST /projects/:projectKey/attributes/check`                         | `project:read`     |
| `list_flags`                       | `GET .../environments/:environmentId/flags`                           | `environment:read` |
| `list_flag_tags`                   | `GET .../environments/:environmentId/flag-tags`                       | `environment:read` |
| `get_flag`                         | `GET .../flags/:flagId`                                               | `environment:read` |
| `list_flag_versions`               | `GET .../flags/:flagId/versions`                                      | `environment:read` |
| `test_flag`                        | `POST .../flags/:flagId/test`                                         | `environment:read` |
| `compare_flags`                    | `GET .../environments/:environmentId/flags/compare`                   | `environment:read` |
| `list_change_requests`             | `GET /projects/:projectKey/change-requests`                           | `project:read`     |
| `get_change_request`               | `GET /projects/:projectKey/change-requests/:changeRequestId`          | `project:read`     |
| `create_flag`                      | `POST .../environments/:environmentId/flags`                          | `flag:create`      |
| `update_flag`                      | `PUT .../flags/:flagId`                                               | `flag:update`      |
| `patch_flag`                       | `PATCH .../flags/:flagId`                                             | `flag:update`      |
| `restore_flag_version`             | `POST .../flags/:flagId/versions/:version/restore`                    | `flag:update`      |
| `archive_flags`, `unarchive_flags` | `POST .../environments/:environmentId/flags/archive`, `.../unarchive` | `flag:update`      |
| `promote_flags`                    | `POST .../environments/:environmentId/flags/promote`                  | `flag:update`      |
| `delete_flag`                      | `DELETE .../flags/:flagId`                                            | `flag:delete`      |

- Tools take the route's path ids as `project_key`, `environment_id`, `flag_id` and `change_request_id`, its query as
  arguments of the same name (`tags` for `tag`), and its body fields as they are. `restore_flag_version` takes the
  version to restore as `version` and the flag's current one as `current_version`. List tools take `cursor` and `limit`.
- `internal/adapter/inbound/mcp/` builds the tools on the official
  [Go SDK](https://github.com/modelcontextprotocol/go-sdk), which infers each tool's input schema from its Go type and
  refuses a call with a missing, unknown or mistyped argument before any route runs. Tools carry annotations:
  `readOnlyHint` on the reads, `test_flag` and `check_rules` included, and `destructiveHint` on `update_flag`,
  `restore_flag_version`, `promote_flags` and `delete_flag`.
- A call builds the route's request and serves it in-process through the same Echo router, with the caller's
  `Authorization`, `X-API-Version: 1.0` and the `/mcp` request's `X-Request-Id`. The route's authentication, guard,
  validation, audit event and logs apply as they would to a direct call; the credential is checked on both requests.
  The request's context marks it as a tool call (`mcp.InToolCall`), which only server code can set. `AuthMiddleware`
  then names the grant or key in the audit event's [`mcp`](#audit-log).
- The route's context is cancelled with the `/mcp` request's, so a client that disconnects stops its queries. It takes
  nothing else from that context, so the route logs its own request once.
- A route's success comes back as text holding its `data` JSON, or `Done.` when it returns none. Any other status is a
  tool error, `isError: true`, whose text is the status and message, such as `403 permission denied: flag:create` or
  `409 flag was changed since you read it`, so the model sees why it failed.
- In a protected environment, a write tool's text holds the pending [change request](#change-requests). No tool approves
  or closes one, since those routes are session-only.
- The server's `instructions`, which clients pass to the model, describe projects, environments and flags, the rule
  language, how to update and test flags, and pending change requests
  (`internal/adapter/inbound/mcp/instructions.go`).
- It is stateless with JSON responses: no `Mcp-Session-Id` and no event streams, so `GET` and `DELETE` answer `405`.
  `/mcp` takes no `X-API-Version`; MCP negotiates its own protocol version.
- A personal key acts as its user, a session's access token works too, an [OAuth token](#oauth) acts as the user who
  approved it, and a [project key](#api-keys) works on its own project's tools whose action it holds. `list_projects`
  refuses a project key, as `GET /projects` does, so its user gives the AI the project key. A key with only
  `environment:read` makes a read-only AI.
- The SDK's DNS-rebinding check, which refuses a request to a loopback address with another `Host`, is off
  (`DisableLocalhostProtection`): it would refuse a reverse proxy on the same host, and every request needs a key or
  token, which a rebinding page doesn't have.

#### OAuth

Beacon is an OAuth 2.1 authorization server for `/mcp`, following the
[MCP authorization spec](https://modelcontextprotocol.io/specification/2025-06-18/basic/authorization), so a connector
needs only the URL `<api.public_url>/mcp`:

1. `/mcp` answers `401` with `WWW-Authenticate`, and the client reads the protected resource metadata, then the
   authorization server metadata.
2. The client registers itself with `POST /oauth/register`.
3. It sends the user's browser to `api.oauth.authorize_url` with a PKCE challenge. The web app signs the user in,
   checks the request with `GET /oauth/authorize` and, once the user approves, sends the browser on to the
   `redirect_to` that `POST /oauth/authorize` returns.
4. The client trades the code for tokens at `POST /oauth/token`, calls `/mcp` with the access token and refreshes it
   there when it expires.

| Route                                           | Body                                                                                                                                | Token | Success                                                                                                                                                            |
|-------------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------|-------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `GET /.well-known/oauth-protected-resource/mcp` |                                                                                                                                     |       | `200` with [RFC 9728](https://www.rfc-editor.org/rfc/rfc9728) metadata: `resource`, `authorization_servers` (`api.public_url`) and `scopes_supported` (`mcp`)      |
| `GET /.well-known/oauth-protected-resource`     |                                                                                                                                     |       | `200` with the same document                                                                                                                                       |
| `GET /.well-known/oauth-authorization-server`   |                                                                                                                                     |       | `200` with [RFC 8414](https://www.rfc-editor.org/rfc/rfc8414) metadata: the issuer, the endpoints, `api.oauth.authorize_url` as the authorization endpoint, `S256` |
| `POST /oauth/register`                          | JSON `{client_name, redirect_uris, grant_types, response_types, token_endpoint_auth_method}`                                        |       | `201` with the [RFC 7591](https://www.rfc-editor.org/rfc/rfc7591) client: `client_id`, and `client_secret` unless the method is `none`                             |
| `POST /oauth/token`                             | Form `grant_type`, then `code`, `redirect_uri` and `code_verifier`, or `refresh_token`; `client_id`, `client_secret` and `resource` |       | `200` with `{access_token, token_type, expires_in, refresh_token, scope}`                                                                                          |
| `GET /oauth/authorize`                          | Query `client_id`, `redirect_uri`, `response_type`, `code_challenge`, `code_challenge_method` and `resource`                        | ✓     | `200` with `{client_id, client_name, redirect_uri}`                                                                                                                |
| `POST /oauth/authorize`                         | `{client_id, redirect_uri, response_type, code_challenge, code_challenge_method, state, resource}`                                  | ✓     | `200` with `{redirect_to}`: the redirect URI with `code` and `state` added                                                                                         |
| `GET /me/oauth-grants`                          |                                                                                                                                     | ✓     | `200` with a page of the user's live grants, by `id`                                                                                                               |
| `DELETE /me/oauth-grants/:grantId`              |                                                                                                                                     | ✓     | `200` with no data                                                                                                                                                 |

| Status | When                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |
|--------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | **Register:** `invalid_redirect_uri`, or `invalid_client_metadata` for a malformed body or a bad field. **Token:** `invalid_request` (a malformed body, or no `grant_type`, `client_id`, `code` or `refresh_token`), `invalid_grant` (a code that is unknown, expired, used or another client's, another `redirect_uri`, a `code_verifier` that doesn't match, or a refresh token that is unknown, expired, rotated, revoked or another client's), `unsupported_grant_type`, or `invalid_target` (a foreign `resource`). **Authorize:** a missing or unknown `client_id`, a missing or unregistered `redirect_uri`, a `response_type` other than `code`, a `code_challenge` that isn't 43 base64url characters, a method other than `S256`, or a foreign `resource` |
| `401`  | **Token:** `invalid_client`, for an unknown client or a confidential client's missing or wrong secret, with `WWW-Authenticate: Basic` after Basic auth. **`/mcp`:** an access token that is unknown (`unknown OAuth token`), expired (`OAuth token is expired`) or revoked (`OAuth grant was revoked`), or whose user no longer exists                                                                                                                                                                                                                                                                                                                                                                                                                              |
| `403`  | An OAuth token on any route but `/mcp` and its tools (`OAuth tokens work only through /mcp`), or on `/mcp` for a locked or unverified user; a key or OAuth token on the authorize or grant routes (`this route needs a signed-in session`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                          |
| `404`  | Revoking a grant that is unknown, revoked or another user's                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                         |
| `429`  | More than 20 registrations a minute from one IP (`clientRegistrationsPerMinute` in `rest/routes.go`)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                |

- **Errors.** The register and token routes answer `{"error": "<code>", "error_description": "..."}`, as OAuth
  clients expect (`domain.OAuthError`, written by `ErrorHandler`). The authorize and grant routes are ordinary Beacon
  routes, with `X-API-Version`, `data` and `{"error": {"message"}}`.
- **Registration** is open, as connectors expect.
  - Redirect URIs: 1 to 10, each at most 2048 characters, with no fragment or user info. Each is `https` with a host,
    or `http` on `localhost`, `127.0.0.1` or `[::1]`. Custom schemes such as `cursor://` are refused; those clients
    take a personal key.
  - `grant_types` may hold only `authorization_code` and `refresh_token`, and must include `authorization_code`.
    `response_types` may hold only `code`. The response always lists both grant types.
  - `token_endpoint_auth_method` is `none`, `client_secret_post` or `client_secret_basic`, the default (RFC 7591). A
    client with a secret may send it in the body or with Basic auth. The secret is 26 random lowercase base32
    characters, stored as SHA-256, and never expires.
  - `client_name` is trimmed, at most 255 characters and free of control characters and bidi overrides, or it answers
    `invalid_client_metadata`. It defaults to the first redirect URI's host. Other fields, such as `logo_uri` and
    `scope`, are ignored.
  - Clients are never changed or deleted. The rate limit counts in memory, per IP, so a connector that registers from
    its provider's servers shares that budget with everyone else connecting through it.
- **Consent.** The authorize routes take a signed-in session only, so no key or OAuth token can mint a grant. Every
  authorization asks again. A client's name is what it registered, so the consent page shows the redirect host
  beside it.
- **Redirect URIs** must match a registered one exactly, except that a loopback `http` URI matches on any port
  (RFC 8252). The token request must repeat the one the code was issued for.
- **PKCE** is `S256` only. A `code_verifier` is 43 to 128 of `A-Z a-z 0-9 - . _ ~`.
- **Codes** are random, stored as SHA-256 and live 5 minutes. Once the client is authenticated, one conditional
  `UPDATE` uses the code (`OAuthCodeRepository.Use`) before the rest is checked, so a failed exchange, such as a wrong
  verifier, still uses it up. A refused client leaves it unused.
- **Tokens.** The access token is `bcn_o_` and 26 random lowercase base32 characters and lives an hour. The refresh
  token lives 30 days. A refresh replaces both, counting from the refresh, so a grant left unused for 30 days lapses.
  Only their SHA-256 are stored. The lifetimes are `oauthCodeLifetime`, `oauthAccessTokenLifetime` and
  `oauthRefreshTokenLifetime` in `internal/core/service/oauth.go`.
- **Rotation.** A refresh replaces the tokens with a conditional `UPDATE` on the old refresh token's hash
  (`OAuthGrantRepository.Rotate`), so of parallel refreshes one wins and the rest answer `invalid_grant`. The old
  access token stops at once.
- **Reuse.** The same statement keeps the old refresh token's hash. Any used refresh token the grant's client presents
  a minute or more after its refresh revokes the grant (`OAuthGrantRepository.RevokeByUsedRefreshToken`), with
  `invalid_grant` and a warning in the log, so a stolen token used before the real client's stops working for both.
  Within the minute, where parallel refreshes and retries land, it answers `invalid_grant` and the grant stays. The
  window is `oauthRefreshReuseGrace` in `internal/core/service/oauth.go`.
- **Scope.** `mcp` is the only scope, granted whatever a client asks for and returned as `scope`. A grant isn't
  narrowed: it acts as its user, with their current access, like a personal key, and audit events record the user
  with the grant and the app's name in `mcp`.
- **Resource.** `resource` may be left out. When sent, to the authorize or token routes, it must be
  `<api.public_url>/mcp`, a trailing `/` aside.
- **Reach.** `AuthMiddleware` takes a `bcn_o_` token only on `POST /mcp` and on the requests its tools run, which the
  MCP adapter marks as tool calls. It checks the user as for a personal key, `version` aside, and logs `user_id` and
  `oauth_grant_id`.
- **Grants** are `{id, client_id, client_name, redirect_uri, last_used_at, created_at}`. The list leaves out revoked
  and lapsed grants. Revoking soft-deletes a grant, and its tokens stop at once. `last_used_at` is written as for
  [API keys](#api-key-authentication).
- Grants survive signing out everywhere and password changes, as personal keys do.
  [Deleting the account](#account-deletion) revokes them.
- **In the web app.** The consent page is `/oauth/authorize`. Account → Connected apps shows the MCP URL and lists and
  disconnects grants (client [Connecting AI apps](../control-plane-client/README.md#connecting-ai-apps)).
- Client ID metadata documents, token revocation (RFC 7009) and CORS for browser-based clients aren't supported.

## Authorization

Access is decided per request from the policies the user holds in the project, the route's action and the resource
it acts on. Members, roles and policies are stored in the database and read on every request, so a change applies to
the next request without signing in again.

- **Members** hold one or more roles in a project and, optionally, an inline policy of their own.
- **Roles** hold policies. `OWNER`, `EDITOR` and `VIEWER` are built in; projects add their own (see [Roles](#roles)).
- **Policies** are documents of `ALLOW` and `DENY` statements over actions and resources (see [Policies](#policies)).
- **Scope** comes from where a policy is attached, not from what it names: a request in a project weighs only the
  statements reachable from the user's membership in that project. A project's policies may name only that project.
- **Organizations**: an `OWNER` or `ADMIN` of the project's organization is an owner of the project without being its
  member. Organization routes use [fixed roles](#organization-roles) instead of policies.
- **API keys**: a personal key is decided as its user; a project key as one `ALLOW` of its scopes in its own project
  (see [API key authentication](#api-key-authentication)).

| Built-in role | Built-in policy | Grants                                                                                                                                                                                          |
|---------------|-----------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `OWNER`       | Full access     | Everything, and owners skip evaluation altogether                                                                                                                                               |
| `EDITOR`      | Editor access   | `project:read`, `environment:create`, `environment:read`, `environment:update`, `flag:create`, `flag:update`, `attribute:manage`, `rollout_strategy:manage` and `segment:manage` on `project/*` |
| `VIEWER`      | Viewer access   | `project:read` and `environment:read` on `project/*`                                                                                                                                            |

A request is decided in this order (`decide` in `internal/core/service/policy.go`):

1. Neither a member of the project nor an `OWNER` or `ADMIN` of its organization: `404`, so others can't tell whether
   it exists.
2. The user holds the built-in `OWNER` role, or is an `OWNER` or `ADMIN` of the project's organization: allowed,
   whatever any `DENY` says, so an owner can always manage the project.
3. An action outside the catalog, such as the owner-only `role:manage`, `policy:manage` and `member:manage`: `403`. No
   policy can grant one, not even `*`.
4. A `DENY` statement matching the action and resource: `403`. It beats every `ALLOW`.
5. Allowed if an `ALLOW` statement matches. Otherwise `403 permission denied: <action>`.

### Actions and resources

`GET /actions` lists the actions policies can name, as `{id, name, description, resource_type}` by `id`.
`resource_type` (`ActionResourceTypes` in `internal/core/domain/domain.go`) says what the action acts on:

| Resource type | Actions                                                                                                                                                                                               | Resource                                    |
|---------------|-------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|---------------------------------------------|
| `PROJECT`     | `project:read`, `project:update`, `project:delete`, `environment:create`, `member:invite`, `member:remove`, `attribute:manage`, `rollout_strategy:manage`, `segment:manage`, `project_audit_log:read` | `project/<projectKey>`                      |
| `ENVIRONMENT` | `environment:read`, `environment:update`, `environment:delete`, `flag:create`, `flag:update`, `flag:delete`, `change_request:approve`                                                                 | `project/<projectKey>/environment/<envKey>` |

- Resources are paths from the root of Beacon, so resources outside projects can sit beside `project/...` later.
- A route with `:environmentId`, or `:environmentKey` on the [SDK](#sdk) routes, acts on that environment's resource
  and needs an `ENVIRONMENT` action; every other project route acts on the project's. Creating something acts on its
  parent: `environment:create` on the project.
- `environment:read` reads an environment's flags; listing environments needs only `project:read`.
- [Promotion](#promoting-flags) acts on the target environment's resource and checks the source environment's in the
  service.
- [Approving a change request](#change-requests) has no environment in its route, so its guard checks `project:read` and
  the service checks `change_request:approve` on each environment's resource.
- `role:manage`, `policy:manage`, `member:manage`, `api_key:read`, `api_key:create`, `api_key:revoke` and
  `environment:protect` aren't in the catalog: they belong to owners alone.

### Policy documents

```json
{"schema": "v1", "statements": [
  {"effect": "ALLOW", "actions": ["environment:read", "flag:*"], "resources": ["project/*"]},
  {"effect": "DENY", "actions": ["flag:delete"], "resources": ["project/*/environment/production"]}]}
```

- `schema` is `v1`. A document has 1 to 20 statements, and a statement 1 to 20 actions and 1 to 20 resources.
- `effect` is exactly `ALLOW` or `DENY`. Unknown keys, such as `NotAction` or `condition`, are rejected, so a document
  never grants more than it says.
- An action is a name from `GET /actions` or a pattern such as `flag:*` or `*`, at most 128 characters.
- A resource is `*`, `project/<project>` or `project/<project>/environment/<environment>`, at most 160 characters,
  where each part may contain `*`. In a project's policy or a member's inline policy, `<project>` must match that
  project's key, so `project/*` means "this project".
- `*` matches within one path segment and never crosses `/`; a resource of just `*` matches everything.
- A statement on a resource covers everything under it: `project/*` covers every environment, and an environment will
  cover its flags once flags are resources of their own.
- Each action pattern must match an action that one of the statement's resources can reach, so a statement that could
  never apply is rejected: `project:delete` on an environment, for example.
- Documents are validated when written and evaluated in Go; a stored document whose `schema` isn't `v1` answers `500`
  rather than being skipped.

### Access endpoints

`GET /projects/:projectKey/access` tells clients what the user can do, so they can hide what they can't:

```json
{"data": {"project_id": 1, "owner": false, "roles": ["EDITOR"], "statements": [
  {"effect": "ALLOW", "actions": ["project:read", "environment:create", "environment:read", "environment:update",
    "flag:create", "flag:update", "attribute:manage", "rollout_strategy:manage", "segment:manage"],
   "resources": ["project/*"]}]}}
```

- `owner` is `true` when the user holds `OWNER` or is an `OWNER` or `ADMIN` of the project's organization; an owner may
  do everything, whatever the statements say. An organization owner or admin who isn't a project member has no
  `roles` or `statements`.
- `roles` names the user's roles, and `statements` holds every statement from their roles' policies and inline policy.
  Clients evaluate them as in [Authorization](#authorization), with resources built from the project and environment
  keys.
- `GET /projects/access` returns the same for every project the user may read, ordered by `project_id`, from one
  query (`AccessRepository.FindAccess`). `GET /projects/:projectKey/access` returns the access its guard loaded, with
  no query of its own.
- Every request is still decided on its own.

### How a route is guarded

- `decide` in `internal/core/service/policy.go` makes the decision from the owner flag and documents of the user's
  access to the project.
- `rest/routes.go` wraps the `RequirePermission` middleware as `can(action)`. In one query
  (`AccessRepository.FindTarget`) it loads the project by `:projectKey`, on a route with `:environmentId` or
  `:environmentKey` the live environment with that id or key within that project, and the user's access to the
  project. It answers `404` before authorizing if the
  project or environment is missing or the user isn't a project member or an `OWNER` or `ADMIN` of its organization.
- With a [project API key](#api-key-authentication) it loads the project and environment instead with
  `AccessRepository.FindProjectTarget`, after checking `:projectKey` is the key's project, and takes the key's
  scopes as the access.
- It builds the resource from their keys and decides with `AuthorizationService.Authorize`. It puts the project, the
  environment and the access in the request context. Handlers read them with `ContextProject`, `ContextEnvironment`
  and `ContextAccess`, take the acting user's id from `ContextUserId` (a project key's creator), and work with the
  numeric ids. `ContextUser` refuses a project key, so every route that needs the user does too.
- Every route with `:projectKey` must name its action with `can(...)`, and a route has `:environmentId` or
  `:environmentKey` exactly when its action is an `ENVIRONMENT` action. `TestRegisterRoutes_GuardsProjectRoutes`
  fails otherwise. The exception is `DELETE /projects/:projectKey/members/me`, which needs only membership, so any
  member can leave.
- `rest/routes.go` wraps the `RequireOrganizationPermission` middleware as `orgCan(action)`. It looks the organization
  up by `:orgKey`, answering `404` if it's missing, checks the role with `AuthorizationService.AuthorizeOrganization`,
  and puts the organization in the request context for `ContextOrganization`.
- Every route with `:orgKey` must name its action with `orgCan(...)`, or `TestRegisterRoutes_GuardsOrganizationRoutes`
  fails. Every role holds `organization:read`, so any member can leave.

### Organization roles

Organization routes check the member's role against `OrganizationRoleActions` in `internal/core/domain/domain.go`:

| Role     | Actions                                                                                                                                          |
|----------|--------------------------------------------------------------------------------------------------------------------------------------------------|
| `OWNER`  | `organization:read`, `organization:update`, `organization:delete`, `organization_member:manage`, `organization_audit_log:read`, `project:create` |
| `ADMIN`  | Every `OWNER` action except `organization:delete`                                                                                                |
| `MEMBER` | `organization:read`                                                                                                                              |

- A non-member gets `404`, and a role without the action `403 permission denied: <action>`.
- These actions aren't in the catalog, so `GET /actions` doesn't list them and no policy can grant them.
- The owner-only rules on members and invitations are in [Organizations](#organizations).

## Logging

Console logs use the Spring Boot layout. The logger name is the calling function, with its package path abbreviated to
one letter per segment:

```
2026-10-28T03:04:12.517+05:30  INFO 10460 --- [control-plane-server] cation.FlagApplicationService.DeleteFlag : Deleted flag environment_id=1 flag_id=1 request_id=knuaAGfETMHhEUrQItUFtsZgVQmWKvaZ user_id=1 action=flag:delete resource=project/R8ErnK0pT6GiKj_PCUj9yA/environment/production
2026-10-28T03:04:12.518+05:30  INFO 10460 --- [control-plane-server] g.C.b.c.i.a.i.rest.LoggingMiddleware     : DELETE /projects/R8ErnK0pT6GiKj_PCUj9yA/environments/1/flags/1 → 200 9.2121ms remote_ip=127.0.0.1 request_id=knuaAGfETMHhEUrQItUFtsZgVQmWKvaZ user_id=1 action=flag:delete resource=project/R8ErnK0pT6GiKj_PCUj9yA/environment/production
```

When `api.log_file` is set, the same records also go to that file as JSON lines. `config-dev.yaml` leaves it unset.

- **Colors.** On a terminal the console uses Spring Boot's colors: a faint timestamp, the level in green, yellow or red
  (`DEBUG` faint), a magenta pid and a cyan logger name. Field keys are faint, `error=` is red, and a request's status
  is green, cyan, yellow or red by class. `NO_COLOR` turns colors off; `FORCE_COLOR` turns them on where stdout isn't a
  terminal but renders them, such as an IDE console. Files, pipes and `docker logs` stay plain otherwise.
- **Request line.** `LoggingMiddleware` logs every request once. Its `method`, `uri`, `status` and `latency` are in an
  `http` group, which the console prints as the message, `DELETE /path → 200 9.2ms`, and the JSON file keeps as
  fields. Then come `remote_ip` and `error=...` if it failed. Server errors log at `ERROR`. A bad body's error keeps
  the decoder's reason, though the response says only `invalid request body`. A panic logs its value as `error` and its
  stack on the lines below.
- **Request attributes.** Every line logged during a request carries what is known about it: `request_id` (the
  `X-Request-Id` header), `user_id` once the access token, personal key or OAuth token is verified, `user_api_key_id`
  for a personal key, `oauth_grant_id` for an OAuth token, `api_key_id` for a project key, and on guarded routes the
  `action` and the `resource` it was authorized on. Code adds them to the context with `logging.With`, and
  `logging.ContextHandler` appends them, so a line logged with `slog.*Context(ctx, ...)` gets them.
- **MCP calls.** A [tool call](#mcp) logs two request lines with one `request_id`: the route it ran, with its `action`
  and `resource`, then `POST /mcp`. The route's line has an empty `remote_ip`, since it never crossed the network;
  the `/mcp` line has the caller's.
- **Events.** Application services log one `INFO` line after each create, update or delete commits, naming what changed
  by id: `Created flag`, `Removed member`, `Revoked API key`. Auth logs sign-up, sign-in, refused and failed sign-ins
  with the IP's and the account's attempt counts, the sign-in block and the limit it hit (`WARN`), Google accounts
  created or linked (linking an unverified account is a `WARN`, as it removes the password), Google sign-ins retried
  after a race, sign-ins that need a code, wrong codes with the attempt count and the code block (`WARN`), TOTP setup,
  turning it on or off, password resets and changes, signing out everywhere, profile updates, account deletions with
  the organizations deleted and left, and every email sent, skipped or failed. [OAuth](#oauth) logs
  `Registered OAuth client`, `Authorized OAuth client`, `Connected OAuth client`, `Refreshed OAuth tokens` and
  `Revoked OAuth grant`; a refused token request shows only on its request line, with the OAuth error.
- **Side effects.** Domain services log at `INFO` what a request changes beyond its target: an invitation revoking the
  pending one to the same email, accepting a project invitation adding the user to the organization, and leaving or
  removal from an organization taking the user out of its projects. These run inside the transaction, so they read
  `Revoking ...`, `Adding ...`, `Removing ...`: a rollback can still undo them, and the request line says how it ended.
- **Authorization.** Each `can(...)` and `orgCan(...)` check logs `Authorization decided` at `DEBUG` with `allowed` and
  why: `owner`, `action not in catalog`, `matched DENY` or `matched ALLOW` with the statement's actions and resources,
  `no matching ALLOW`, or not being a member. Project checks add the user's `roles`, organization checks their `role`.
  `judge` in `internal/core/service/policy.go` gives the reason; `decide` keeps only the error.
- **SQL.** With `api.debug_mode`, each query logs its SQL, duration and row count at `DEBUG`. A query taking
  `slowQueryThreshold` (500 ms, in `internal/adapter/outbound/postgres/tracer.go`) or longer logs at `WARN` whatever
  the level.
- **Startup.** The server logs the database host, name and pool size, and warns when `api.oauth.google.client_id` is
  empty, since Google sign-in can't succeed without it.
- Lines name people and records by id, not by email, and hold no passwords, hashes, tokens, API key secrets or query
  arguments. The configuration logged at startup [masks its secrets](#configuration).

## Architecture

Ports and adapters (hexagonal).

| Path                                      | Role                                                                                                                                                                             |
|-------------------------------------------|----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `cmd/`                                    | Composition root: builds and connects services, adapters and the Echo server                                                                                                     |
| `cmd/migrate/`                            | Applies or rolls back the SQL migrations                                                                                                                                         |
| `internal/core/domain/`                   | Domain types and errors                                                                                                                                                          |
| `internal/core/port/`                     | Inbound ports that adapters call; outbound ports that core depends on                                                                                                            |
| `internal/core/service/`                  | Domain services: business rules over outbound ports                                                                                                                              |
| `internal/application/`                   | Inbound port implementations: orchestrate domain services, transactions and tokens                                                                                               |
| `internal/adapter/inbound/rest/`          | Routes, and middleware for logging, body size, access tokens, authorization and rate limits                                                                                      |
| `internal/adapter/inbound/rest/handlers/` | Handlers, request and response types, and the error handler that maps errors to HTTP                                                                                             |
| `internal/adapter/inbound/mcp/`           | The [MCP](#mcp) server: tools that each run one REST route in-process, marked as tool calls, and the instructions sent to clients                                                |
| `internal/adapter/outbound/`              | `postgres`, `passwordhasher` (bcrypt), `tokenissuer` (JWT), `googleidentity`, `mailer`, `evaluationengine`, `otpgenerator` (TOTP), `secretcipher` (AES-GCM), `distributionplane` |
| `internal/adapter/outbound/mailer/`       | The emails, sent by `resendsender` (Resend) or `smtpsender` (SMTP) as `mail.provider` says                                                                                       |
| `migrations/`                             | SQL migrations in [golang-migrate](https://github.com/golang-migrate/migrate) format                                                                                             |

`cmd/init.go` wires the layers, and dependencies flow one way:

```
outbound adapters ──▶ service.New ──▶ application.New ──▶ port.Services ──▶ NewServer
```

- `service.Dependencies` holds the outbound ports domain services need. `service.New` gives each service only what it
  uses.
- `application.Dependencies` adds the ports only orchestration needs: the database (for the health check),
  transactor, token issuer, identity verifier, mailer, task executor and distribution plane. `application.New` returns
  every application service as `port.Services`.
- Inbound adapters take `port.Services`, so adding a service never changes their constructors. The MCP adapter takes
  the Echo router instead, as an `http.Handler`, and calls only routes.
- `rest/routes.go` is the single list of HTTP routes, `POST /mcp` included.
- The task executor is the [shared executor](../shared/README.md#executor) for work the response doesn't wait for,
  such as the forgot-password email: 4 workers, 64 queued tasks, 30 seconds per task (`NewApp` in `cmd/init.go`).
- On shutdown `App.Run` gives running requests 60 seconds, the same as the write timeout, so every request that can
  still answer does. Then it gives the background tasks up to 10 more and closes the database pool last. Both are
  limits, not delays: an idle server exits at once. A host that sends `SIGKILL` sooner than 70 seconds after `SIGTERM`
  cuts off whatever is still running.

Two rules keep the layers apart. Both commands print nothing while they hold:

- `internal/core/` never imports an adapter, `config`, `logging` or Echo.
- Adapters depend on `port` interfaces, never on `service` types.

```sh
go list -deps ./internal/core/... | grep -E 'control-plane-server/internal/(adapter|config|logging)|labstack'
go list -deps ./internal/adapter/... | grep 'control-plane-server/internal/core/service'
```

The evaluation engine sits behind the `EvaluationEngine` outbound port, whose adapter translates engine errors into
`domain` errors. The distribution plane sits behind the `DistributionPlane` port, whose `distributionplane` adapter
maps flags into the [`distribution-plane`](../distribution-plane/README.md) library's types. `cmd/init.go` wires
`distributionplane.Disabled` instead while `distribution.enabled` is `false`.

### Concurrency

A write locks the scope it works in before it checks anything, so two writes in one scope never interleave. The lock
is on the scope's own row, and only the transactor takes it (`internal/adapter/outbound/postgres/postgres.go`):

| Scope        | Transactor                                 | Taken by                                                                                                                                            |
|--------------|--------------------------------------------|-----------------------------------------------------------------------------------------------------------------------------------------------------|
| Project      | `WithinProjectTx`, `LockProject`           | Every write under `/projects/:projectKey`, change requests included                                                                                 |
| Organization | `WithinOrganizationTx`, `LockOrganization` | Every write under `/organizations/:orgKey`, creating a project included                                                                             |
| User         | `LockUser`                                 | Inviting (the inviter's email count), accepting either invitation, creating an organization and `DELETE /me` (the user's set of organizations)      |

- The lock is `SELECT id ... WHERE id = $1 AND NOT is_deleted FOR NO KEY UPDATE`. Reads, Evaluate included, never wait
  on it, and foreign-key checks don't conflict with it. A write that waited on a scope deleted meanwhile answers `404`.
- Under Postgres's default `READ COMMITTED`, every statement after the lock sees what earlier holders committed, so a
  check made under the lock holds until the transaction commits. Domain services read and write; they never lock.
- A request that crosses scopes runs in `WithinTx` and takes its locks in one order: the user, then each organization
  in id order followed by its own projects in id order. Nothing locks a user after anything else, or an organization
  after one of its own projects, so these locks can't deadlock.
  - Inviting: the inviter, then the project or organization.
  - Accepting a project invitation: the invitee, then the organization and the project, once the token has named them.
  - Accepting an organization invitation: the invitee, then the organization.
  - Leaving a project: the project, once its key has named it.
  - Deleting an organization: the organization, then all its projects in id order in one statement
    (`LockOrganizationProjects`); a project deleted meanwhile drops out.
  - `DELETE /me`: the user, then each organization and the projects of any it deletes.
- In those loops, a lock that answers `404` means the scope is already gone, and the loop skips it. Any other error
  aborts the request.
- Plain `WithinTx` is only for user flows and the requests above. `grep -n 'WithinTx(' internal/application/*.go` lists
  `account.go`, `auth.go`, `invitation.go`, `member.go`, `organization.go`, `organization_invitation.go` and `totp.go`.
- Every pooled connection has `database.lock_timeout` (500 ms, see [Configuration](#configuration)), so it bounds
  every lock wait, scope locks and row locks alike. A lock still waiting after that, or a deadlock Postgres breaks,
  answers `409 a concurrent change got in the way, try again` (`domain.ErrConcurrentChange`).
- Writes in one project run one at a time, so a slow one holds up every other write in the project, turning a flag off
  included. Batch writes run a fixed number of statements whatever their size: promote, archive, attribute import,
  API key scopes and organization delete write all their rows and audit events in multi-row `unnest` or
  `= ANY(...)` statements. A queued write waits at most `database.lock_timeout` for each lock, and every write,
  organization delete and `DELETE /me` included, must fit in `database.transaction_timeout` (1 s) or answer `503`.
- Removing an organization member removes their project memberships in one statement under the organization's lock,
  without the projects' locks. It's the only write that changes another scope's rows without that scope's lock. It's
  safe because every project membership is created under the organization's lock.
- Authorization is checked when the request arrives, before the lock, so a permission removed while a request waits
  doesn't stop it. Creating a project is the exception: it checks again under the organization's lock that the caller
  is still a member, so a removed member can't leave a project behind.
- Not every guard is a lock. A `version` in the body catches a stale client, conditional `UPDATE`s catch a row changed
  since it was read, and unique indexes catch two inserts of one key. Bookkeeping, such as a key's `last_used_at` or
  the sign-in counters, takes no lock.
- The per-address [invitation](#invitations) limit has no row to lock, so it isn't serialized.

### Adding a service

1. Define its interface in `internal/core/port/inbound.go` and add a field to `port.Services`.
2. Put its business rules in a domain service in `internal/core/service/`, with a constructor that takes only what it
   uses. Construct it in `service.New`.
3. Implement the inbound port in `internal/application/`, running each write in the transactor method of its
   [scope](#concurrency): `WithinProjectTx` in a project, `WithinOrganizationTx` in an organization, and `WithinTx`
   only for user flows. Construct it in `application.New`. A write in a project or an organization records its
   [audit event](#audit-log) here, through `AuditDomainService`, in the same transaction after the domain call
   succeeds. Domain services never record events, so their write methods return the row they touched for the event to
   name.
4. Add a handler in `internal/adapter/inbound/rest/handlers/` and its routes, wrapped in `v1(...)`, in `rest/routes.go`.
   Handlers return errors instead of writing error responses; map new domain errors to status codes in `statusFor` in
   `handlers/errors.go`.

### Adding a repository

1. Define its interface in `internal/core/port/outbound.go`, using `domain` types only.
2. Implement it in `internal/adapter/outbound/<technology>/`, such as `postgres/`:
   - Use `queryOne` for one row, `queryAll` for many (it returns an empty slice, never `nil`), `queryPage` for a page
     of a [list](#lists) and `exec` for no rows. They join an open transaction through `conn(ctx, pool)` and turn
     driver errors, such as `pgx.ErrNoRows` or text Postgres can't hold, into `domain` errors through `translate`.
   - `queryPage` appends `page.Cursor` and `page.Limit + 1` to the query's arguments, so a list query ends with
     `<keyset> > $n ORDER BY <keyset> LIMIT $n+1` on the next two placeholders. It drops the extra row and takes
     `NextCursor` from the last row it keeps, through the `cursorOf` function it's given.
   - To report a unique constraint as a `domain` error, add the index name and error to `uniqueErrors` in `postgres.go`.
3. Add a field to `service.Dependencies` and pass it to the services that use it in `service.New`.
4. Construct it with the others in `postgres.New` (`postgres/repository.go`), which `cmd/init.go` calls with the pool.
   A repository on another technology is constructed in `cmd/init.go`; if it holds a resource such as a connection,
   close it with a `defer` in `App.Run`, which returns after the HTTP server and the background tasks have shut down.
