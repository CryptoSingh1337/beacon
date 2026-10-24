# Control plane

The Beacon server is an HTTP API built on [Echo](https://echo.labstack.com/). It handles authentication and
authorization, stores users, projects and environments in PostgreSQL and evaluates rules with the
[evaluation engine](../evaluation-engine/README.md).

## Prerequisites

- Go 1.27+
- Docker with Compose, for PostgreSQL

## Getting started

Start PostgreSQL:

```sh
docker compose up -d
```

This starts PostgreSQL 18 on `localhost:5432` in the `beacon-db` container, with its data in `volume/postgres`.
`docker compose down` keeps the data. To start over, run it and then delete `volume/postgres`.

Apply the migrations from `migrations/`:

```sh
go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon?sslmode=disable'
```

`-database_url` defaults to `DATABASE_URL`. Rerun the command after adding a migration, or pass `-down` to roll back
every migration.

Then run the server:

```sh
GO_ENV=dev go run ./cmd
```

With `config-dev.yaml` the server listens on `localhost:8080`. Check it with:

```sh
curl localhost:8080/healthz
```

To run the repository tests against a database, set `BEACON_TEST_DATABASE_URL`. They truncate the user, project,
environment, role assignment, override and invitation tables, so point them at a separate, migrated database such as
`beacon_test`.
Without it, they are skipped.

```sh
docker exec beacon-db psql -U beacon -c 'CREATE DATABASE beacon_test'
go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon_test?sslmode=disable'
BEACON_TEST_DATABASE_URL='postgres://beacon:beacon@localhost:5432/beacon_test?sslmode=disable' go test ./internal/adapter/outbound/postgres/
```

## Docker

Build the image from the repository root, since the server depends on `../evaluation-engine`:

```sh
docker build -f control-plane-server/Dockerfile -t beacon-control-plane-server .
```

The image holds the server and the `config-*.yaml` files in `/app`, and listens on `0.0.0.0:8080`. It doesn't include
the migrations, so apply them with `go run ./cmd/migrate` first. Set `GO_ENV` to pick a config file and override its
keys with environment variables as described in [Configuration](#configuration). To use a config file that isn't in
the image, mount it into `/app`. Against the Compose database:

```sh
docker run --rm --network beacon_default -p 8080:8080 -e GO_ENV=dev -e DATABASE_URL='postgres://beacon:beacon@beacon-db:5432/beacon?sslmode=disable' beacon-control-plane-server
```

## Configuration

Settings are read from `config-$GO_ENV.yaml` in the working directory, for example `config-dev.yaml`. An environment
variable can override any key that appears in that file: uppercase the key and replace dots with underscores, so
`database.url` becomes `DATABASE_URL`. Use this for secrets in deployed environments. A key missing from the file
ignores its environment variable, so list it in the file, even with an empty value, to set it from the environment.

`config-prod.yaml` leaves secrets and deployment-specific values empty. With `GO_ENV=prod`, set `API_JWT_AUDIENCE`,
`API_JWT_ACCESS_TOKEN_SECRETS`, `API_JWT_REFRESH_TOKEN_SECRETS`, `API_JWT_EMAIL_VERIFICATION_SECRETS`,
`API_JWT_PASSWORD_RESET_SECRETS`, `DATABASE_URL`, `MAIL_HOST`, `MAIL_FROM`, `MAIL_VERIFY_URL`,
`MAIL_RESET_PASSWORD_URL`, `MAIL_FORGOT_PASSWORD_URL` and `MAIL_ACCEPT_INVITATION_URL`, or the server refuses to start. Set
`API_OAUTH_GOOGLE_CLIENT_ID` for Google sign-in and `MAIL_USERNAME` and `MAIL_PASSWORD` if the SMTP server needs them.
Every other `GO_ENV` logs the loaded configuration, secrets included, at startup; `prod` doesn't.

| Key                                          | Description                                                                                             |
|----------------------------------------------|---------------------------------------------------------------------------------------------------------|
| `api.server.addr`, `api.server.port`         | Address and port to listen on                                                                           |
| `api.debug_mode`                             | Enable debug-level logging                                                                              |
| `api.log_file`                               | File that logs are also appended to, as JSON lines                                                      |
| `api.whitelisted_path`                       | Paths that don't need an access token                                                                   |
| `api.version_header`                         | Header that selects the API version                                                                     |
| `api.jwt.issuer`, `api.jwt.audience`         | `iss` and `aud` of issued tokens                                                                        |
| `api.jwt.access_token.secrets`, `.exp`       | Access token signing secrets, newest first (see [Key rotation](#key-rotation)), and lifetime in seconds |
| `api.jwt.refresh_token.secrets`, `.exp`      | Refresh token signing secrets, newest first, and lifetime in seconds                                    |
| `api.jwt.email_verification.secrets`, `.exp` | Email verification token signing secrets, newest first, and lifetime in seconds                         |
| `api.jwt.password_reset.secrets`, `.exp`     | Password reset token signing secrets, newest first, and lifetime in seconds                             |
| `api.oauth.google.client_id`                 | Google OAuth client ID that ID tokens must be issued for                                                |
| `database.url`                               | PostgreSQL connection URL                                                                               |
| `database.max_conns`                         | Most connections the pool opens                                                                         |
| `database.min_conns`                         | Connections the pool keeps open even when idle                                                          |
| `database.max_conn_lifetime`                 | Seconds a connection is used before it's replaced                                                       |
| `database.max_conn_idle_time`                | Seconds an idle connection is kept before it's closed                                                   |
| `database.health_check_period`               | Seconds between health checks of idle connections                                                       |
| `mail.host`, `mail.port`                     | SMTP server that sends emails                                                                           |
| `mail.username`, `mail.password`             | SMTP credentials, usually from `MAIL_USERNAME` and `MAIL_PASSWORD`                                      |
| `mail.from`                                  | Sender of emails, such as `Beacon <no-reply@beacon.dev>`                                                |
| `mail.verify_url`                            | Client page that verification links open, with `?token=` appended                                       |
| `mail.reset_password_url`                    | Client page that password reset links open, with `?token=` appended                                     |
| `mail.forgot_password_url`                   | Client page that the password changed email links to                                                    |
| `mail.accept_invitation_url`                 | Client page that invitation links open, with `?token=` appended                                         |

A pool setting that is missing or `0` keeps the pgx default.

## API

Every route except `GET /healthz` needs the `X-API-Version: 1.0` header (named by `api.version_header`). Without it,
the server answers `400` with `Unsupported API version`.

Successful responses put their payload in `data`. Every error, including an unknown route (`404`) or wrong method
(`405`), has the shape `{"error": {"message": "..."}}` with no `data`. A `500` always says `internal server error`;
the cause is in the server log.

### Evaluating a rule

`POST /evaluate` compiles a rule and evaluates it against the given data:

```sh
curl -X POST localhost:8080/evaluate \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"rule": "Rider.city == \"Bangalore\" and Rider.age > 20", "data": {"Rider": {"city": "Bangalore", "age": 40}}}'
```

```json
{"data": {"result": true}}
```

| Status | When                                                                          |
|--------|-------------------------------------------------------------------------------|
| `200`  | The rule was evaluated; `data.result` holds the outcome                       |
| `400`  | The body is not valid JSON, `rule` is missing, or the rule has a syntax error |
| `422`  | An identifier is missing from `data`, or a value has the wrong type           |

### Authentication

Every route except those in `api.whitelisted_path` needs an access token in `Authorization: Bearer <token>`. Of the
auth routes, `GET /me`, `POST /change-password` and `POST /sign-out-all` need one; the others are whitelisted. Bodies
are JSON.

| Route                   | Body                                                      | Success                                                |
|-------------------------|-----------------------------------------------------------|--------------------------------------------------------|
| `POST /sign-up`         | `{name, email, password}`                                 | `201` with the user (never the password)               |
| `POST /sign-in`         | `{email, password}`                                       | `200` with `{access_token, refresh_token, token_type}` |
| `POST /sign-in/google`  | `{id_token}`                                              | `200` with a token pair                                |
| `POST /refresh-token`   | `{refresh_token}`                                         | `200` with a new token pair                            |
| `GET /me`               | None. Needs an access token                               | `200` with the signed-in user                          |
| `POST /verify-email`    | `{token}`                                                 | `200` with the verified user                           |
| `POST /forgot-password` | `{email}`                                                 | `200`, even if no account has that email               |
| `POST /reset-password`  | `{token, password}`                                       | `200` with the user                                    |
| `POST /change-password` | `{current_password, new_password}`. Needs an access token | `200` with a new token pair                            |
| `POST /sign-out-all`    | None. Needs an access token                               | `200` with no data                                     |

```sh
curl -X POST localhost:8080/sign-in \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"email": "alice@example.com", "password": "correct-horse"}'
```

| Status | When                                                                                                                                          |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | The body is not valid JSON, a field is missing, the email is invalid, the password is not 8 to 72 bytes, or the current password is incorrect |
| `401`  | Wrong email or password, or an invalid or expired token                                                                                       |
| `403`  | The account is locked, or its email (for Google sign-in, the Google account's email) is not verified                                          |
| `404`  | Google sign-in for an account that was deleted                                                                                                |
| `409`  | The email is already registered                                                                                                               |
| `429`  | Too many sign-in attempts for the account, or too many requests from one IP                                                                   |

- Emails are compared case-insensitively and stored lowercased. Passwords are hashed with bcrypt.
- Access and refresh tokens are HS256 JWTs signed with separate secrets (see [Key rotation](#key-rotation)). Each
  carries a `token_type` claim, so one can't be used as the other, and the user's `version` (see
  [Password reset](#password-reset)). Refreshing doesn't revoke the old refresh token: it stays valid until it
  expires, the password changes or the user signs out everywhere.
- For Google sign-in, the client gets an ID token from
  [Google Identity Services](https://developers.google.com/identity/gsi/web) and posts it. The server checks the
  signature, issuer, audience (`api.oauth.google.client_id`) and expiry against Google's published keys.
  - The first Google sign-in creates a user, or links to an existing account with the same email. Linking to an
    account whose email was never verified removes that account's password, so whoever registered the email first
    can't keep access.

### Email verification

A password account can't sign in until its email is verified.

1. `POST /sign-up` emails an HTML link to `mail.verify_url?token=<jwt>`. The token is an HS256 JWT with
   `token_type: email_verification` and the user's `email`, signed with `api.jwt.email_verification.secret`, and it
   expires after `api.jwt.email_verification.exp` seconds.
2. The server stores that expiry in `user_metadata` under `email_verification_expires_at`, and sends no other email
   until it passes. A failed send is logged and doesn't fail sign-up.
3. Signing in with the right password before verifying answers `403`. If the last link has expired, it also emails a
   new one.
4. The client page posts the token to `POST /verify-email`, which sets `email_verified_at`. Verifying twice succeeds;
   a bad or expired token answers `401`.

### Password reset

Every user has a `version`, starting at 1. Access, refresh and password reset tokens carry the `version` they were
issued for. When the server validates one of them, it compares that `version` with the user's in the database and
answers `401` if they differ. Every password change increments `version`, so every token issued before it stops
working, which signs the user out of every session. The only query that writes `password` is
`UserRepository.UpdatePassword`, which also runs `version = version + 1`. It only updates the row if `version` is
still the one the caller read, so two concurrent requests with the same reset link can't both succeed. Password
changes are a reset, a [change while signed in](#changing-the-password-and-signing-out-everywhere), or Google sign-in
removing the password of an unverified account.

1. `POST /forgot-password` emails an HTML link to `mail.reset_password_url?token=<jwt>` if a password account has that
   email. It answers `200` either way, so it doesn't reveal which emails are registered. Every request sends a new
   link, and a failed send is logged.
2. The token is an HS256 JWT with `token_type: password_reset`, the user's id in `sub` and their `version`, signed with
   `api.jwt.password_reset.secret`. It expires after `api.jwt.password_reset.exp` seconds.
3. The client page posts the token and a new password to `POST /reset-password`. The server saves the password, sets
   `password_changed_at`, and increments `version` in SQL (`version = version + 1`). It also sets `email_verified_at`
   if it was empty, since opening the link proves the user owns the inbox. The new password also lifts a sign-in block
   (see [Sign-in protection](#sign-in-protection)).
4. A bad or expired token, or one whose `version` is no longer current, answers `401`. A reset link therefore works
   once, and also stops working after any other reset.

### Changing the password and signing out everywhere

- `POST /change-password` takes `{current_password, new_password}` and an access token.
  - The current password is checked like a sign-in, so wrong guesses count toward the
    [lockout](#sign-in-protection). A wrong one answers `400` with `current password is incorrect`, not `401`, which
    clients treat as an expired token.
  - The new password is saved the same way as in a reset, which increments `version`. The response is a new token pair
    for the new `version`, so the caller stays signed in and every other session is signed out.
  - Accounts that only use Google sign-in have no password, so they always get `current password is incorrect`.
- `POST /sign-out-all` increments `version` with `UserRepository.IncrementVersion`. Every access and refresh token of
  the user stops working, including the one that made the request.
- After a reset or a change, the server emails a "Your Beacon password was changed" notice that links to
  `mail.forgot_password_url`, so an owner who didn't make the change can take the account back. A failed send is
  logged.

### Sign-in protection

Password sign-in is limited per account:

- Attempts are counted in `user_metadata` under `failed_sign_in_attempts`. The count goes up in one SQL statement before
  the password is checked, so parallel requests can't get past the limit.
- After 5 attempts, `POST /sign-in` answers `429` without checking the password. An attempt within 15 minutes of the
  previous one adds to the count; after 15 minutes with no attempt, it starts again at 1.
- A successful sign-in sets the count back to 0. Attempts made before the password last changed don't count, so a reset
  lifts the block.
- Only password sign-in is blocked. Existing tokens and Google sign-in keep working. `users.locked_until`, which blocks
  everything with `403`, is separate and is never set by this.
- Unknown emails aren't counted, but a `429` does reveal that an account exists.

`POST /sign-up`, `POST /sign-in` and `POST /forgot-password` are also limited per IP: together, 10 requests a minute.
Past that they answer `429` with `rate limit exceeded` and a `Retry-After` header. The counts are kept in memory, so
with several server instances each one limits separately.

The client IP is read from `X-Forwarded-For` only through peers on loopback, link-local or private addresses (Echo's
`ExtractIPFromXFFHeader`). It is the nearest address that isn't one of those, so a client that connects directly
can't spoof it. The Nuxt server forwards the browser's IP this way.

The limits are constants: `maxSignInAttempts` and `signInLockDuration` in `internal/core/service/auth.go`, and
`authRequestsPerMinute` in `internal/adapter/inbound/rest/routes.go`.

### Key rotation

Each token type has its own list of secrets in `api.jwt.<type>.secrets`. The first secret signs new tokens, and every
secret in the list verifies them. A token's header carries a `kid`: the first 6 bytes of its secret's SHA-256,
base64url-encoded, so the server knows which secret to check it with. A token without a `kid`, or with one that
matches no listed secret, answers `401`.

To rotate a secret without signing anyone out:

1. Put the new secret first and keep the old one after it, for example
   `API_JWT_ACCESS_TOKEN_SECRETS=new-secret,old-secret`. Tokens signed with the old secret keep working.
2. Once that token type's `exp` has passed, every old token has expired, so remove the old secret.

In an environment variable, separate the secrets with commas and no spaces. A secret can't contain a comma.

### Projects and environments

Every route here needs an access token. Bodies are JSON, and `description` is optional.

| Route                                                      | Body                    | Permission           | Success                                                       |
|------------------------------------------------------------|-------------------------|----------------------|---------------------------------------------------------------|
| `POST /projects`                                           | `{name, description}`   | None                 | `201` with the project. The creator becomes its `OWNER`       |
| `GET /projects`                                            | None                    | None                 | `200` with every project the user has a role in, `[]` if none |
| `GET /projects/:projectKey`                                | None                    | `project:read`       | `200` with the project                                        |
| `PUT /projects/:projectKey`                                | `{name, description}`   | `project:update`     | `200` with the project                                        |
| `DELETE /projects/:projectKey`                             | None                    | `project:delete`     | `200` with no data                                            |
| `GET /projects/access`                                     | None                    | None                 | `200` with the user's access on each of their projects        |
| `GET /projects/:projectKey/access`                         | None                    | `project:read`       | `200` with the user's `role` and `permissions` on it          |
| `POST /projects/:projectKey/environments`                  | `{name, description}`   | `environment:create` | `201` with the environment                                    |
| `GET /projects/:projectKey/environments`                   | None                    | `project:read`       | `200` with the project's environments                         |
| `PUT /projects/:projectKey/environments/:environmentId`    | `{name, description}`   | `environment:update` | `200` with the environment                                    |
| `DELETE /projects/:projectKey/environments/:environmentId` | None                    | `environment:delete` | `200` with no data                                            |

```sh
curl -X POST localhost:8080/projects \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"name": "Checkout", "description": "Payments and carts"}'
```

| Status | When                                                                                                                     |
|--------|--------------------------------------------------------------------------------------------------------------------------|
| `400`  | The body is not valid JSON, `name` is missing or longer than 255 bytes, or the environment id in the path isn't a number |
| `403`  | The user is a member of the project but lacks the permission (see [Authorization](#authorization))                       |
| `404`  | The user has no role in the project, or the project or environment doesn't exist                                         |
| `409`  | The project already has an environment with that key                                                                     |

- A project is `{id, key, name, description, created_at, updated_at}`. Its `key` is generated when it is created: a
  random version 4 UUID encoded as unpadded base64url, so 22 characters of `A-Z`, `a-z`, `0-9`, `-` and `_`. It is
  unique among all projects, deleted ones included, and never changes. Routes take the key, so URLs never show the
  numeric `id`; responses keep `id` and `project_id` for clients to use internally. An unknown key answers `404`.
- An environment's `key` is derived from its name when it is created: lowercased, with each run of whitespace replaced by
  `_`. It may only contain `a-z`, `0-9`, `_` and `-`, is at most 64 characters, is unique among the project's
  environments and never changes, even when the environment is renamed.
- Deleting is a soft delete. Deleting a project also deletes its environments, its pending
  [invitations](#invitations) and every role and override on the project and its environments. Deleting an environment
  also deletes the roles and overrides on it, and frees its key.
- An environment id in the path must belong to the project in the path; otherwise the route answers `404`.

### Invitations

People join a project by invitation. Every route here needs an access token, and bodies are JSON.

| Route                                                    | Body            | Permission      | Success                                                             |
|----------------------------------------------------------|-----------------|-----------------|---------------------------------------------------------------------|
| `POST /projects/:projectKey/invitations`                 | `{email, role}` | `member:invite` | `201` with the invitation and `email_sent`                          |
| `GET /projects/:projectKey/invitations`                  | None            | `member:invite` | `200` with the project's pending invitations, expired ones included |
| `DELETE /projects/:projectKey/invitations/:invitationId` | None            | `member:invite` | `200` with no data                                                  |
| `POST /accept-invitation`                                | `{token}`       | None            | `200` with the project                                              |

`role` is `OWNER`, `EDITOR` or `VIEWER`. An invitation is `{id, project_id, email, role, invited_by, expires_at,
created_at}`, where `invited_by` is the inviter's name.

```sh
curl -X POST localhost:8080/projects/x7Qm3kV2T0ab9LwZp4R1sA/invitations \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"email": "bob@example.com", "role": "EDITOR"}'
```

| Status | When                                                                                                                                                          |
|--------|---------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | The body is not valid JSON, `email`, `role` or `token` is missing, the email is invalid, the role is unknown, or the invitation id in the path isn't a number |
| `403`  | The user lacks `member:invite`, or accepts an invitation that was sent to another email                                                                       |
| `404`  | The user has no role in the project, or the invitation doesn't exist, was revoked or accepted, or has expired                                                 |
| `409`  | The email belongs to a member of the project, or another invitation to it was created at the same time                                                        |

- Inviting emails a link to `mail.accept_invitation_url?token=<token>`. The token is 26 random characters. Only its
  SHA-256 is stored, so it can't be read back. It expires after 7 days (`invitationLifetime` in
  `internal/core/service/invitation.go`).
- The email is sent after the invitation is saved, outside the transaction. If sending fails, the invitation is kept,
  the error is logged and the response has `email_sent: false`. Whether the email was sent isn't stored, so only that
  response reports it.
- Inviting an email that already has a pending invitation to the project revokes that one and creates a new one, with
  a new link, role and expiry. To retry a failed email or resend an expired invitation, post the same invitation again.
  Emails are compared case-insensitively and stored lowercased.
- The invitee accepts while signed in with the invited email, so someone without an account signs up with that email
  first. Accepting gives the user the invitation's role on the project, with the inviter as its `created_by`, and works
  once. A bad invitation answers `404` or `403`, never `401`, which clients treat as an expired session.
- Revoking is a soft delete and only applies to pending invitations.

### Members

A project's members are the users with a role on it. Every route here needs an access token, and bodies are JSON.

| Route                                                     | Body or query                            | Permission      | Success                                                              |
|-----------------------------------------------------------|------------------------------------------|-----------------|----------------------------------------------------------------------|
| `GET /permissions`                                        | None                                     | None            | `200` with every permission's `{id, name, description}`, by `id`     |
| `GET /projects/:projectKey/members`                       | None                                     | `project:read`  | `200` with the project's members, in the order they joined           |
| `PUT /projects/:projectKey/members/:userId`               | `{role}`                                 | `member:update` | `200` with the member                                                |
| `DELETE /projects/:projectKey/members/:userId`            | None                                     | `member:remove` | `200` with no data                                                   |
| `POST /projects/:projectKey/members/:userId/permissions`   | `{overrides: [{permission_id, effect}]}` | `member:update` | `200` with the member                                                |
| `DELETE /projects/:projectKey/members/:userId/permissions` | `?permission_ids=3&permission_ids=5`     | `member:update` | `200` with the member                                                |

A member is `{user_id, name, email, image, role, overrides, joined_at}`, and `:userId` is its `user_id`. `overrides`
lists the member's project [overrides](#authorization) as `{permission_id, permission, effect}`, sorted by permission
name, and is `[]` when there are none. `role` is `OWNER`, `EDITOR` or `VIEWER`, and `effect` is `ALLOW` or `DENY`.
Overrides name permissions by the ids `GET /permissions` lists.

```sh
curl -X POST localhost:8080/projects/x7Qm3kV2T0ab9LwZp4R1sA/members/7/permissions \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"overrides": [{"permission_id": 6, "effect": "DENY"}, {"permission_id": 4, "effect": "ALLOW"}]}'
```

| Status | When                                                                                                                                                                                                                      |
|--------|---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | The body is not valid JSON, `role`, `overrides` or `permission_ids` is missing, the role is unknown, an effect isn't `ALLOW` or `DENY`, a permission id is unknown or listed twice, or the user id in the path isn't a number |
| `403`  | The user lacks the route's permission                                                                                                                                                                                     |
| `404`  | The user has no role in the project, or the user in the path isn't a member of it                                                                                                                                         |
| `409`  | The change would leave the project without an `OWNER`                                                                                                                                                                    |

- A project always keeps at least one `OWNER`, so demoting or removing its last owner answers `409`. Both first lock
  the project's owner rows (`AccessRepository.LockProjectOwners`, a `SELECT ... FOR UPDATE`) inside the transaction, so
  two owners demoting each other at the same time can't both succeed.
- Changing the role updates the member's project role in place, so `joined_at` stays the same.
- Adding overrides upserts each one: a permission that already has an override on the project gets the new `effect`.
  The request applies all of them or none.
- Removing overrides soft-deletes the listed ones. Ids the member has no override for are ignored.
- Removing a member soft-deletes their roles and overrides on the project and on its environments. A member with
  `member:remove` can remove themselves, unless they are the last owner.
- These routes manage project roles and overrides only. Environment roles and overrides are still changed with SQL.
- Owners ignore `DENY` overrides (see [Authorization](#authorization)), so the last owner can always manage members. A
  `DENY` stored for an owner is kept and applies once they are demoted.

### Authorization

Access is attribute-based. Each guarded request is decided from the user (their roles and overrides), the resource (the
project and, for environment routes, the environment) and the action (a permission name).

- **Roles** are global and seeded by the migrations. A user has at most one role per project and one per environment.
  An environment role replaces the user's project role inside that environment, and only counts if the user also has a
  role on the project.
- **Overrides** allow or deny one permission to one user on a project or an environment. A project override also
  applies in every environment of the project.

| Permission           | `OWNER` | `EDITOR` | `VIEWER` |
|----------------------|---------|----------|----------|
| `project:read`       | ✓       | ✓        | ✓        |
| `project:update`     | ✓       |          |          |
| `project:delete`     | ✓       |          |          |
| `environment:create` | ✓       | ✓        |          |
| `environment:update` | ✓       | ✓        |          |
| `environment:delete` | ✓       |          |          |
| `member:invite`      | ✓       |          |          |
| `member:update`      | ✓       |          |          |
| `member:remove`      | ✓       |          |          |

A request is decided in this order:

1. No role on the project answers `404`, so non-members can't tell whether a project exists.
2. A `DENY` override for the permission, on the project or the environment, answers `403`. A deny wins over roles and
   `ALLOW` overrides, except when the applicable role (see 3) is `OWNER`: owners ignore denies.
3. The permission is allowed if the applicable role grants it (the environment role if the user has one there,
   otherwise the project role), or if an `ALLOW` override grants it on the project or the environment.
4. Otherwise the request answers `403` with `permission denied: <permission>`.

Roles and overrides are read from the database on every request, so a change applies to the next request without
signing in again. Members join through [invitations](#invitations), and the [member routes](#members) change their
project role and overrides or remove them. Environment roles and overrides have no routes yet, so those rows are
changed with SQL. Two known gaps:
`GET /projects` lists every project the user has a role in, even one where a `DENY` on `project:read` stops them opening
it, and an environment override on a project permission such as `project:read` has no effect.

`GET /projects/:projectKey/access` tells clients what the user can do in a project, so they can hide what they can't:

```json
{"data": {"project_id": 1, "role": "EDITOR", "permissions": ["environment:create", "environment:update", "project:read"]}}
```

`permissions` is sorted and holds every permission that the role or an override names and that `decide` allows on the
project, so a `DENY` removes one and an `ALLOW` adds one. It covers the project only: inside an environment, an
environment role or override can still change the answer. Every request is still decided on its own.

`GET /projects/access` answers the same for every project the user has a role in, ordered by `project_id`, from one
query (`AccessRepository.FindProjectGrants`). Like `GET /projects`, it includes a project where a `DENY` on
`project:read` stops the user opening it; that project's `permissions` lack `project:read`.

The decision is made by `decide` in `internal/core/service/authorization.go`, from the grants
`AccessRepository.FindGrants` loads in one query. Routes ask for it with the `RequirePermission` middleware, which
`rest/routes.go` wraps as `can(permission)`. It reads `:projectKey` and, if the route has one, `:environmentId`, looks
the project up by its key and puts it in the request context, where handlers read it with `ContextProject` and work
with its numeric id. Every route with a `:projectKey` must name its permission with `can(...)`;
`TestRegisterRoutes_GuardsProjectRoutes` fails for one that doesn't.

## Logging

Console logs use the Spring Boot layout:

```
2026-10-15T02:11:30.259+05:30  INFO 19896 --- [control-plane-server] g.C.b.c.i.a.i.rest.LoggingMiddleware     : Request method=POST uri=/evaluate status=200 latency=1.058ms
```

The logger name is the calling function, with its package path abbreviated to one letter per segment. Every request is
logged once, with `error=...` when it failed; server errors are logged at `ERROR`.

When `api.log_file` is set, the same records are also appended to that file as JSON lines. `config-dev.yaml` leaves it
out, so local development logs only to the console.

## Architecture

The server uses the ports and adapters (hexagonal) pattern.

| Path                                      | Role                                                                                                                                |
|-------------------------------------------|-------------------------------------------------------------------------------------------------------------------------------------|
| `cmd/`                                    | Composition root: builds dependencies, services, adapters and the Echo server and connects them                                     |
| `cmd/migrate/`                            | Applies or rolls back the SQL migrations                                                                                            |
| `internal/core/domain/`                   | Domain types and errors                                                                                                             |
| `internal/core/port/`                     | Inbound ports that adapters call, and outbound ports that core depends on                                                           |
| `internal/core/service/`                  | Domain services: business rules, using outbound ports                                                                               |
| `internal/application/`                   | Implementations of the inbound ports: orchestrate domain services, transactions and tokens                                          |
| `internal/adapter/inbound/rest/`          | Routes, and middleware for request logging, access tokens and permissions                                                           |
| `internal/adapter/inbound/rest/handlers/` | Handlers, request and response types, and the error handler that turns errors into HTTP responses                                   |
| `internal/adapter/outbound/`              | Implementations of outbound ports: `postgres`, `passwordhasher` (bcrypt), `tokenissuer` (JWT), `googleidentity`, `evaluationengine` |
| `migrations/`                             | SQL migrations in [golang-migrate](https://github.com/golang-migrate/migrate) format                                                |

`cmd/init.go` connects the layers, and dependencies only flow one way:

```
outbound adapters ──▶ service.New ──▶ application.New ──▶ port.Services ──▶ NewServer
```

- `service.Dependencies` holds the outbound ports domain services need: the evaluation engine, repositories and the
  password hasher. `service.New` passes each domain service only what it uses.
- `application.Dependencies` holds the domain services plus the ports only orchestration needs: the transactor, token
  issuer and identity verifier. `application.New` returns every application service together as `port.Services`.
- `port.Services` holds every inbound port. Inbound adapters take this one value, so adding a service never changes
  their constructors.
- `rest/routes.go` is the single list of HTTP routes.

Two rules keep the layers apart: code under `internal/core/` never imports an adapter, `config`, `logging` or Echo,
and adapters depend on `port` interfaces, never on `service` types. To check, run these; they print nothing when the
rules hold:

```sh
go list -deps ./internal/core/... | grep -E 'control-plane-server/internal/(adapter|config|logging)|labstack'
go list -deps ./internal/adapter/... | grep 'control-plane-server/internal/core/service'
```

The evaluation engine sits behind the `EvaluationEngine` outbound port. Its adapter translates engine errors into
`domain` errors, so core and inbound adapters depend only on core.

### Adding a service

1. Define its interface in `internal/core/port/inbound.go` and add a field for it to `port.Services`.
2. Put its business rules in a domain service in `internal/core/service/`, with a constructor that takes only what it
   uses, and construct it in `service.New`.
3. Implement the inbound port in `internal/application/`, calling the domain service and wrapping work that must be
   atomic in `Transactor.WithinTx`. Construct it in `application.New`.
4. Add a handler in `internal/adapter/inbound/rest/handlers/` and register its routes, wrapped in `v1(...)`, in
   `rest/routes.go`. Return errors from the handler instead of writing error responses. If the service returns new
   domain errors, map them to status codes in `statusFor` in `handlers/errors.go`.

### Adding a repository

1. Define its interface in `internal/core/port/outbound.go`, using `domain` types only.
2. Implement it in `internal/adapter/outbound/<technology>/`, for example `postgres/`. Run single-row queries through
   `queryOne`, multi-row queries through `queryAll` (which returns an empty slice, never `nil`) and statements without
   rows through `exec`. They use `conn(ctx, pool)` to join a transaction when one is open and `translate` to turn
   driver errors, such as `pgx.ErrNoRows`, into `domain` errors so core never sees them. To report a unique
   constraint as a `domain` error, add the index name and the error to `uniqueErrors` in `postgres.go`.
3. Add a field for it to `service.Dependencies` and pass it to the services that use it in `service.New`.
4. Construct it in `cmd/init.go`. If it holds a resource such as a connection pool, close it with a `defer` in
   `App.Run`, which returns after the HTTP server has shut down.
