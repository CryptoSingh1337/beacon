# Control plane server

The Beacon HTTP API, built on [Echo](https://echo.labstack.com/). It authenticates users, authorizes them per project,
stores users, projects, environments, flags and API keys in PostgreSQL, and evaluates rules with the
[evaluation engine](../evaluation-engine/README.md).

## Quick start

Needs Go 1.27+ and Docker with Compose.

```sh
docker compose up -d
go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon?sslmode=disable'
GO_ENV=dev go run ./cmd
curl localhost:8080/healthz
```

- Compose starts PostgreSQL 18 on `localhost:5432` in the `beacon-db` container, with data in `volume/postgres`.
  `docker compose down` keeps the data; delete the folder to start over.
- `cmd/migrate` applies `migrations/`. `-database_url` defaults to `DATABASE_URL`; `-down` rolls back every migration.
  Rerun it after adding a migration.
- With `config-dev.yaml` the server listens on `localhost:8080`.

### Tests

`go test ./...` runs everything. The repository tests in `internal/adapter/outbound/postgres/` are skipped unless
`BEACON_TEST_DATABASE_URL` points at a migrated database. They truncate its tables, so give them their own:

```sh
docker exec beacon-db psql -U beacon -c 'CREATE DATABASE beacon_test'
go run ./cmd/migrate -database_url 'postgres://beacon:beacon@localhost:5432/beacon_test?sslmode=disable'
BEACON_TEST_DATABASE_URL='postgres://beacon:beacon@localhost:5432/beacon_test?sslmode=disable' go test ./internal/adapter/outbound/postgres/
```

### Docker

Build from the repository root, because the server depends on `../evaluation-engine`:

```sh
docker build -f control-plane-server/Dockerfile -t beacon-control-plane-server .
docker run --rm --network beacon_default -p 8080:8080 -e GO_ENV=dev \
  -e DATABASE_URL='postgres://beacon:beacon@beacon-db:5432/beacon?sslmode=disable' beacon-control-plane-server
```

The image holds the server and the `config-*.yaml` files in `/app` and listens on `0.0.0.0:8080`. It has no
migrations, so run `cmd/migrate` first. To use another config file, mount it into `/app`.

## Configuration

The server reads `config-$GO_ENV.yaml` from the working directory.

- An environment variable overrides a key **that is present in the file**: uppercase it and replace dots with
  underscores (`database.url` → `DATABASE_URL`). To set a key from the environment, list it in the file, even empty.
- The server refuses to start if a required key is empty: the server address and port, `database.url`,
  `api.jwt.audience`, the four `api.jwt.*.secrets`, and every `mail.*` key except the credentials.
  `config-prod.yaml` leaves these empty, so they come from the environment in production.
- Every `GO_ENV` except `prod` logs the loaded configuration at startup, secrets included.

| Key                                  | Description                                                       |
|--------------------------------------|-------------------------------------------------------------------|
| `api.server.addr`, `api.server.port` | Address and port to listen on                                     |
| `api.debug_mode`                     | Debug-level logging                                               |
| `api.log_file`                       | Also append logs to this file as JSON lines                       |
| `api.whitelisted_path`               | Paths that don't need an access token                             |
| `api.version_header`                 | Header that selects the API version                               |
| `api.jwt.issuer`, `api.jwt.audience` | `iss` and `aud` of issued tokens                                  |
| `api.jwt.<type>.secrets`             | Signing secrets, newest first (see [Key rotation](#key-rotation)) |
| `api.jwt.<type>.exp`                 | Lifetime in seconds                                               |
| `api.oauth.google.client_id`         | Google OAuth client that ID tokens must be issued for             |
| `database.url`                       | PostgreSQL connection URL                                         |
| `database.max_conns`, `.min_conns`   | Pool size limits                                                  |
| `database.max_conn_lifetime`         | Seconds before a connection is replaced                           |
| `database.max_conn_idle_time`        | Seconds before an idle connection is closed                       |
| `database.health_check_period`       | Seconds between health checks of idle connections                 |
| `mail.host`, `mail.port`             | SMTP server                                                       |
| `mail.username`, `mail.password`     | SMTP credentials, if the server needs them                        |
| `mail.from`                          | Sender, such as `Beacon <no-reply@beacon.dev>`                    |
| `mail.verify_url`                    | Client page for email verification links (`?token=` appended)     |
| `mail.reset_password_url`            | Client page for password reset links (`?token=` appended)         |
| `mail.forgot_password_url`           | Client page the "password changed" email links to                 |
| `mail.accept_invitation_url`         | Client page for invitation links (`?token=` appended)             |

`<type>` is `access_token`, `refresh_token`, `email_verification` or `password_reset`. A pool setting that is missing or
`0` keeps the pgx default. In an environment variable, separate secrets with commas and no spaces
(`API_JWT_ACCESS_TOKEN_SECRETS=new,old`), so a secret can't contain a comma.

## API

Conventions that hold for every route:

- Every route except `GET /healthz` needs `X-API-Version: 1.0`, or it answers `400 Unsupported API version`.
- Bodies are JSON. A success puts its payload in `data`. Every error, including an unknown route or wrong method, is
  `{"error": {"message": "..."}}`. A `500` always says `internal server error`; the cause is in the log.
- Routes need `Authorization: Bearer <access token>` unless they are in `api.whitelisted_path`.
- `401` means "your session is over" to clients. Other failures, such as a wrong current password or a bad invitation,
  answer `400`, `403` or `404` instead.
- Emails are sent after the database work commits. A failed send is logged and the request still succeeds.
- Every response has `Cache-Control: no-store`, so nothing, including a one-time API key secret, is cached.

### Evaluate

`POST /evaluate` compiles a rule and evaluates it against `data`:

```sh
curl -X POST localhost:8080/evaluate \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' \
  -d '{"rule": "Rider.city == \"Bangalore\" and Rider.age > 20", "data": {"Rider": {"city": "Bangalore", "age": 40}}}'
```

```json
{"data": {"result": true}}
```

| Status | When                                                                |
|--------|---------------------------------------------------------------------|
| `200`  | Evaluated; `data.result` holds the outcome                          |
| `400`  | Invalid JSON, `rule` is missing, or the rule has a syntax error     |
| `422`  | An identifier is missing from `data`, or a value has the wrong type |

### Authentication

| Route                   | Body                               | Token | Success                                                |
|-------------------------|------------------------------------|-------|--------------------------------------------------------|
| `POST /sign-up`         | `{name, email, password}`          |       | `201` with the user                                    |
| `POST /sign-in`         | `{email, password}`                |       | `200` with `{access_token, refresh_token, token_type}` |
| `POST /sign-in/google`  | `{id_token}`                       |       | `200` with a token pair                                |
| `POST /refresh-token`   | `{refresh_token}`                  |       | `200` with a new token pair                            |
| `POST /verify-email`    | `{token}`                          |       | `200` with the verified user                           |
| `POST /forgot-password` | `{email}`                          |       | `200`, even if no account has that email               |
| `POST /reset-password`  | `{token, password}`                |       | `200` with the user                                    |
| `GET /me`               |                                    | ✓    | `200` with the signed-in user                          |
| `POST /change-password` | `{current_password, new_password}` | ✓    | `200` with a new token pair                            |
| `POST /sign-out-all`    |                                    | ✓    | `200` with no data                                     |

| Status | When                                                                                                                              |
|--------|-----------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field, an invalid email, a password outside 8–20 characters or over 72 bytes, or a wrong current password |
| `401`  | Wrong email or password, or an invalid or expired token                                                                           |
| `403`  | The account is locked, or its email (for Google, the Google account's email) isn't verified                                       |
| `404`  | Google sign-in for a deleted account                                                                                              |
| `409`  | The email is already registered                                                                                                   |
| `429`  | Too many sign-in attempts for the account, or too many requests from one IP                                                       |

Emails are stored lowercased and compared case-insensitively. Passwords are 8 to 20 characters and at most 72 bytes,
bcrypt's limit, which only 4-byte characters such as emoji can reach. They are hashed with bcrypt; sign-in still accepts
longer passwords set earlier.

#### Tokens and `version`

- Access and refresh tokens are HS256 JWTs signed with separate secrets. A `token_type` claim stops one being used as
  the other. Refreshing doesn't revoke the old refresh token.
- Every user has a `version`, starting at 1. Access, refresh and password reset tokens carry it, and a token whose
  `version` isn't the user's current one answers `401`. Incrementing it signs the user out of every session.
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

#### Email verification

A password account can't sign in until its email is verified.

1. `POST /sign-up` emails a link to `mail.verify_url?token=<jwt>`. The JWT has `token_type: email_verification` and the
   user's `email`, and expires after `api.jwt.email_verification.exp` seconds.
2. After a successful send, that expiry is stored in `user_metadata.email_verification_expires_at`, and no new link is
   sent until it passes.
3. Signing in with the right password before verifying answers `403`, and emails a new link if the last one expired.
4. `POST /verify-email` sets `email_verified_at`. Verifying twice succeeds; a bad or expired token answers `401`.

#### Password reset, change and sign out everywhere

- `POST /forgot-password` answers `200` either way, so it doesn't reveal which emails exist. If a password account has
  the email, every request sends a new link to `mail.reset_password_url?token=<jwt>`: `token_type: password_reset`,
  the user id in `sub`, and their `version`.
- `POST /reset-password` saves the password, sets `password_changed_at` and increments `version`, so the link works
  once and dies after any other reset. It also sets `email_verified_at` if empty (the link proves the user owns the
  inbox) and lifts the [sign-in block](#sign-in-protection).
- `POST /change-password` checks the current password like a sign-in, so wrong guesses count toward the lockout. A
  wrong one answers `400 current password is incorrect`, as it always does for Google-only accounts. It returns a token
  pair for the new `version`: the caller stays signed in and every other session ends.
- `POST /sign-out-all` increments `version`, ending every session, including the caller's.
- After a reset or change, the user gets a "Your Beacon password was changed" email linking to
  `mail.forgot_password_url`, so an owner who didn't make the change can take the account back.

#### Google sign-in

- The client gets an ID token from [Google Identity Services](https://developers.google.com/identity/gsi/web) and
  posts it. The server checks its signature, issuer, audience (`api.oauth.google.client_id`) and expiry against
  Google's published keys.
- The first Google sign-in creates a user, or links to the account with the same email. Linking to an unverified
  account removes its password, so whoever registered the email first can't keep access.

#### Sign-in protection

Per account, for password sign-in only:

- Failed attempts are counted in `user_metadata.failed_sign_in_attempts`, incremented in one SQL statement before the
  password check, so parallel requests can't get past the limit.
- After 5 attempts, `POST /sign-in` answers `429` without checking the password. Attempts within 15 minutes of the
  previous one add up; after 15 quiet minutes the count starts again at 1.
- A successful sign-in resets the count. Attempts made before the last password change don't count, so a reset lifts
  the block.
- Existing tokens and Google sign-in keep working. `users.locked_until`, which answers `403` to everything, is separate
  and never set by this.
- Unknown emails aren't counted, but a `429` does reveal that an account exists.

Per IP, `POST /sign-up`, `/sign-in` and `/forgot-password` share 10 requests a minute, then answer
`429 rate limit exceeded` with `Retry-After`. Counts are in memory, so each server instance limits separately. The IP
comes from `X-Forwarded-For` only through loopback, link-local or private peers (Echo's `ExtractIPFromXFFHeader`), so a
direct client can't spoof it. The Nuxt server forwards the browser's IP this way.

The limits are constants: `maxSignInAttempts` and `signInLockDuration` in `internal/core/service/auth.go`, and
`authRequestsPerMinute` in `internal/adapter/inbound/rest/routes.go`.

### Projects and environments

| Route                                                      | Body                  | Permission           | Success                                            |
|------------------------------------------------------------|-----------------------|----------------------|----------------------------------------------------|
| `POST /projects`                                           | `{name, description}` |                      | `201` with the project; the creator is its `OWNER` |
| `GET /projects`                                            |                       |                      | `200` with every project the user has a role in    |
| `GET /projects/:projectKey`                                |                       | `project:read`       | `200` with the project                             |
| `PUT /projects/:projectKey`                                | `{name, description}` | `project:update`     | `200` with the project                             |
| `DELETE /projects/:projectKey`                             |                       | `project:delete`     | `200` with no data                                 |
| `GET /projects/access`                                     |                       |                      | `200` with the user's access on each project       |
| `GET /projects/:projectKey/access`                         |                       | `project:read`       | `200` with the user's access on the project        |
| `POST /projects/:projectKey/environments`                  | `{name, description}` | `environment:create` | `201` with the environment                         |
| `GET /projects/:projectKey/environments`                   |                       | `project:read`       | `200` with the project's environments              |
| `PUT /projects/:projectKey/environments/:environmentId`    | `{name, description}` | `environment:update` | `200` with the environment                         |
| `DELETE /projects/:projectKey/environments/:environmentId` |                       | `environment:delete` | `200` with no data                                 |

| Status | When                                                                                 |
|--------|--------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name` missing or over 255 characters, or a non-numeric environment id |
| `403`  | The user is a member but lacks the permission                                        |
| `404`  | The user has no role in the project, or the project or environment doesn't exist     |
| `409`  | The project already has an environment with that key                                 |

- A project is `{id, key, name, description, created_at, updated_at}`. `description` is optional.
- A project `key` is a random UUID v4 encoded as unpadded base64url: 22 characters of `A-Z a-z 0-9 - _`. It is unique
  across all projects, deleted ones included, and never changes. Routes take the key so URLs never show the numeric
  `id`; responses keep `id` and `project_id` for clients to use internally.
- An environment `key` is derived from its name on creation: lowercased, with each whitespace run replaced by `_`. It
  allows only `a-z 0-9 _ -`, is at most 64 characters, is unique within the project and never changes, even on rename.
- An `:environmentId` must belong to `:projectKey`, or the route answers `404` before any permission check.
- Deletes are soft. Deleting a project also deletes its environments, flags, pending invitations, API keys, and every
  role and override on it and its environments. Deleting an environment deletes its flags, roles and overrides and
  frees its key.

### Flags

A flag lives in one environment. Flag routes take the environment's numeric id, like the environment routes.

| Route                                                                    | Body                                                                             | Permission         | Success                                     |
|--------------------------------------------------------------------------|----------------------------------------------------------------------------------|--------------------|---------------------------------------------|
| `POST /projects/:projectKey/environments/:environmentId/flags`           | `{key, name, description, type, enabled, expression, value, starts_at, ends_at}` | `flag:create`      | `201` with the flag                         |
| `GET /projects/:projectKey/environments/:environmentId/flags`            |                                                                                  | `environment:read` | `200` with the environment's flags, by `id` |
| `GET /projects/:projectKey/environments/:environmentId/flags/:flagId`    |                                                                                  | `environment:read` | `200` with the flag                         |
| `PUT /projects/:projectKey/environments/:environmentId/flags/:flagId`    | `{version, name, description, enabled, expression, value, starts_at, ends_at}`   | `flag:update`      | `200` with the flag                         |
| `DELETE /projects/:projectKey/environments/:environmentId/flags/:flagId` |                                                                                  | `flag:delete`      | `200` with no data                          |

```sh
curl -X POST localhost:8080/projects/x7Qm3kV2T0ab9LwZp4R1sA/environments/2/flags \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"key": "new-checkout", "name": "New checkout", "type": "BOOLEAN", "value": true, "expression": "Rider.age > 20"}'
```

| Status | When                                                                                                                                                                                                                                                                                                 |
|--------|------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field (`key`, `name`, `type`, `value` on create; `version`, `name`, `value`, `starts_at` on update), an invalid key, an unknown type, a value of another type, a rule with a syntax error, `ends_at` not after `starts_at`, `name` over 255 characters, or a non-numeric id  |
| `403`  | The user lacks the route's permission in the environment                                                                                                                                                                                                                                             |
| `404`  | The user has no role in the project, or the environment or flag doesn't exist                                                                                                                                                                                                                        |
| `409`  | The environment already has a flag with that key, or `version` isn't the flag's current one (`flag was changed since you read it`)                                                                                                                                                                   |

- A flag is `{id, environment_id, key, name, description, type, enabled, expression, value, starts_at, ends_at,
  last_evaluated_at, version, created_at, updated_at}`. Nothing reports usage yet, so `last_evaluated_at` stays `null`.
- `key` allows only `a-z 0-9 _ -`, is at most 64 characters and is unique within the environment. It and `type` are
  set on create and never change.
- `type` is `BOOLEAN`, `STRING`, `NUMBER` or `JSON`. `value` is a JSON value of that type: `true`, `"blue"`, `4.5`, or
  an object or array for `JSON`. It is stored compacted and returned as JSON, not as a string.
- `expression` is an optional [rule](../evaluation-engine/README.md#rule-language). Saving checks its syntax with the
  engine's `Validate`, so a malformed rule answers `400 invalid rule: ...`. A blank one is stored as `null`.
- `starts_at` defaults to the time of creation. `ends_at` is optional and must be after `starts_at`.
- PUT replaces every field except `key` and `type`, so an omitted `description`, `expression` or `ends_at` becomes
  `null` and an omitted `enabled` becomes `false`.
- PUT must send the `version` it read. Each update adds 1 in the same conditional `UPDATE` (`FlagRepository.Update`),
  so of two concurrent edits from one version, the second answers `409` instead of overwriting the first.
- A `:flagId` must belong to `:environmentId`, or the route answers `404`.
- Deletes are soft and free the key.

### Invitations

| Route                                                    | Body            | Permission      | Success                                               |
|----------------------------------------------------------|-----------------|-----------------|-------------------------------------------------------|
| `POST /projects/:projectKey/invitations`                 | `{email, role}` | `member:invite` | `201` with the invitation and `email_sent`            |
| `GET /projects/:projectKey/invitations`                  |                 | `member:invite` | `200` with pending invitations, expired ones included |
| `DELETE /projects/:projectKey/invitations/:invitationId` |                 | `member:invite` | `200` with no data                                    |
| `POST /accept-invitation`                                | `{token}`       |                 | `200` with the project                                |

| Status | When                                                                                                                |
|--------|---------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `email`, `role` or `token` missing, an invalid email, an unknown role, or a non-numeric invitation id |
| `403`  | The user lacks `member:invite`, or accepts an invitation sent to another email                                      |
| `404`  | The user has no role in the project, or the invitation doesn't exist, was revoked or accepted, or has expired       |
| `409`  | The email belongs to a project member, or another invitation to it was created at the same moment                   |

- An invitation is `{id, project_id, email, role, invited_by, expires_at, created_at}`. `role` is `OWNER`, `EDITOR` or
  `VIEWER`; `invited_by` is the inviter's name.
- The email links to `mail.accept_invitation_url?token=<token>`. The token is 26 random characters, stored only as its
  SHA-256, and expires after 7 days (`invitationLifetime` in `internal/core/service/invitation.go`).
- If the email fails to send, the invitation is kept and the response has `email_sent: false`; nothing else records
  it.
- Inviting an email that already has a pending invitation revokes it and creates a new one with a new link, role and
  expiry. That is how to resend.
- The invitee accepts while signed in with the invited email, so a new user signs up with it first. Accepting grants
  the role, with the inviter as `created_by`, and works once.
- Revoking soft-deletes a pending invitation.

### Members

A project's members are the users with a role on it.

| Route                                                                                  | Body or query                            | Permission      | Success                                                           |
|----------------------------------------------------------------------------------------|------------------------------------------|-----------------|-------------------------------------------------------------------|
| `GET /permissions`                                                                     |                                          |                 | `200` with every `{id, name, description, subject_type}`, by `id` |
| `GET /projects/:projectKey/members`                                                    |                                          | `project:read`  | `200` with the members, in the order they joined                  |
| `PUT /projects/:projectKey/members/:userId`                                            | `{role}`                                 | `member:update` | `200` with the member                                             |
| `DELETE /projects/:projectKey/members/:userId`                                         |                                          | `member:remove` | `200` with no data                                                |
| `POST /projects/:projectKey/members/:userId/permissions`                               | `{overrides: [{permission_id, effect}]}` | `member:update` | `200` with the member                                             |
| `DELETE /projects/:projectKey/members/:userId/permissions`                             | `?permission_ids=3&permission_ids=5`     | `member:update` | `200` with the member                                             |
| `PUT /projects/:projectKey/members/:userId/environments/:environmentId`                | `{role}`                                 | `member:update` | `200` with the member                                             |
| `DELETE /projects/:projectKey/members/:userId/environments/:environmentId`             |                                          | `member:update` | `200` with the member                                             |
| `POST /projects/:projectKey/members/:userId/environments/:environmentId/permissions`   | `{overrides: [{permission_id, effect}]}` | `member:update` | `200` with the member                                             |
| `DELETE /projects/:projectKey/members/:userId/environments/:environmentId/permissions` | `?permission_ids=3&permission_ids=5`     | `member:update` | `200` with the member                                             |

```sh
curl -X POST localhost:8080/projects/x7Qm3kV2T0ab9LwZp4R1sA/members/7/permissions \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"overrides": [{"permission_id": 6, "effect": "DENY"}, {"permission_id": 4, "effect": "ALLOW"}]}'
```

| Status | When                                                                                                                                                                                                                                          |
|--------|-----------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, a missing field, an unknown role or effect, an unknown or repeated permission id, an environment role other than `EDITOR` or `VIEWER`, a project permission in an environment override, or a non-numeric user or environment id |
| `403`  | The user lacks the route's permission                                                                                                                                                                                                         |
| `404`  | The user has no role in the project, the user in the path isn't a member, or the environment isn't one of the project's                                                                                                                       |
| `409`  | The change would leave the project without an `OWNER`                                                                                                                                                                                         |

- A member is `{user_id, name, email, image, role, overrides, environments, joined_at}`; `:userId` is its `user_id`.
  `overrides` is the member's project overrides as `{permission_id, permission, effect}`, sorted by permission name,
  `[]` if none. Overrides name permissions by the ids from `GET /permissions`.
- `environments` lists, by `environment_id`, each of the project's environments where the member has a role or an
  override, as `{environment_id, role, overrides}`. `role` is `null` when the member follows their project role there.
- A project always keeps an `OWNER`. Demoting or removing one first locks the project's owner rows
  (`AccessRepository.LockProjectOwners`, `SELECT ... FOR UPDATE`), so two owners demoting each other can't both
  succeed.
- Changing the role updates it in place, so `joined_at` stays.
- Adding overrides upserts each one, all or none. Removing soft-deletes the listed ones and ignores ids the member has
  no override for.
- Removing a member soft-deletes their roles and overrides on the project and its environments. A member with
  `member:remove` can remove themselves, unless they are the last owner.
- The `/environments/:environmentId` routes set a member's role and overrides in one environment of the project. The
  member needs a project role first. An environment role is `EDITOR` or `VIEWER` and replaces the project role there;
  setting it again updates it in place. Removing it returns the member to their project role and keeps their overrides
  in that environment. An environment override may name only an environment permission (see
  [Authorization](#authorization)). Both removals ignore what isn't there.
- `member:update` is a project permission, so an environment role never affects these routes. An owner who makes
  themselves a Viewer on production can still remove that role.

### Personal API keys

Personal API keys belong to a user, not a project. Every signed-in user can manage their own keys without a project
permission. API key authentication is not implemented: these routes manage keys for future automation only.

| Route                           | Body                 | Permission | Success                                                    |
|---------------------------------|----------------------|------------|------------------------------------------------------------|
| `POST /me/api-keys`             | `{name, expires_at}` |            | `201` with the key and its secret `key`                    |
| `GET /me/api-keys`              |                      |            | `200` with the user's keys, expired ones included, by `id` |
| `DELETE /me/api-keys/:apiKeyId` |                      |            | `200` with no data                                         |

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
- Personal keys have no stored permission scopes. The intended authentication model uses the owner's current roles
  and overrides per request, not a snapshot of the permissions at creation.
- Neither personal nor project keys authenticate requests; routes still require access tokens. `last_used_at` stays
  `null`. Password changes and signing out everywhere end sessions without revoking stored personal keys.

### API keys

A project's API keys are for services. Each key is scoped to the project permissions it may use.

| Route                                             | Body                                 | Permission       | Success                                             |
|---------------------------------------------------|--------------------------------------|------------------|-----------------------------------------------------|
| `POST /projects/:projectKey/api-keys`             | `{name, permission_ids, expires_at}` | `api_key:create` | `201` with the key and its secret `key`             |
| `GET /projects/:projectKey/api-keys`              |                                      | `api_key:read`   | `200` with the keys, expired ones included, by `id` |
| `DELETE /projects/:projectKey/api-keys/:apiKeyId` |                                      | `api_key:revoke` | `200` with no data                                  |

```sh
curl -X POST localhost:8080/projects/x7Qm3kV2T0ab9LwZp4R1sA/api-keys \
  -H 'Content-Type: application/json' -H 'X-API-Version: 1.0' -H "Authorization: Bearer $ACCESS_TOKEN" \
  -d '{"name": "checkout-service", "permission_ids": [1, 4], "expires_at": "2027-01-22T00:00:00Z"}'
```

| Status | When                                                                                                                                                                           |
|--------|--------------------------------------------------------------------------------------------------------------------------------------------------------------------------------|
| `400`  | Invalid JSON, `name` or `permission_ids` missing, `name` over 255 characters, an unknown or repeated permission id, an `expires_at` not in the future, or a non-numeric key id |
| `403`  | The user lacks the route's permission, or on create one of the permissions asked for (`permission denied: <permission>`)                                                       |
| `404`  | The user has no role in the project, or the key doesn't exist, is revoked or belongs to another project                                                                        |

- A key is `{id, project_id, name, key_prefix, scopes, created_by, last_used_at, expires_at, created_at}`. `scopes` is
  `[{permission_id, permission}]`, sorted by permission name, and `created_by` is the creator's name.
- `expires_at` is optional; a key without it never expires. Names needn't be unique.
- The secret is `bcn_` and 26 random lowercase base32 characters. Only the create response holds it, as `key`; the
  server stores its SHA-256, and `key_prefix`, its first 8 characters, tells keys apart in lists.
- Every scope must be a permission the creator has on the project, decided as for a request (see
  [Authorization](#authorization)), so a key can't do more than its creator.
- Scopes are fixed. To change them, revoke the key and create another. Revoking soft-deletes the key.
- Nothing authenticates with a key: routes take only access tokens, and `last_used_at` stays `null`.

## Authorization

Access is decided per request from the user's roles and overrides, the project (and environment, on environment
routes) and a permission name.

- **Roles** are global and seeded by the migrations. A user has at most one role per project and one per environment.
  An environment role is `EDITOR` or `VIEWER`. It replaces the project role inside that environment, up or down, and
  counts only if the user also has a role on the project. Without one, the project role applies in the environment.
- **Overrides** `ALLOW` or `DENY` one permission to one user on a project or an environment. A project override also
  applies in every environment of the project. An environment override may name only an environment permission.
- **Scope.** `environment:read`, `flag:create`, `flag:update` and `flag:delete` are environment permissions
  (`environmentPermissions` in `internal/core/domain/domain.go`); every other permission is a project permission,
  `environment:update` and `environment:delete` included. So the project role governs the project and its
  environments, and an environment role governs the flags in that environment. An environment permission is decided
  in the environment the route names. A project permission is always decided on the project, even on a route with
  `:environmentId`, so environment roles and overrides never affect it. `GET /permissions` gives each one's
  `subject_type`, `PROJECT` or `ENVIRONMENT`. Permissions for things inside an environment belong in that list.

| Permission           | `OWNER` | `EDITOR` | `VIEWER` |
|----------------------|---------|----------|----------|
| `project:read`       | ✓      | ✓       | ✓       |
| `project:update`     | ✓      |          |          |
| `project:delete`     | ✓      |          |          |
| `environment:create` | ✓      | ✓       |          |
| `environment:update` | ✓      | ✓       |          |
| `environment:delete` | ✓      |          |          |
| `environment:read`   | ✓      | ✓       | ✓       |
| `flag:create`        | ✓      | ✓       |          |
| `flag:update`        | ✓      | ✓       |          |
| `flag:delete`        | ✓      |          |          |
| `member:invite`      | ✓      |          |          |
| `member:update`      | ✓      |          |          |
| `member:remove`      | ✓      |          |          |
| `api_key:read`       | ✓      |          |          |
| `api_key:create`     | ✓      |          |          |
| `api_key:revoke`     | ✓      |          |          |

A request is decided in this order:

1. No role on the project: `404`, so non-members can't tell whether it exists.
2. A `DENY` override for the permission, on the project or the environment: `403`. It beats roles and `ALLOW`
   overrides, except that owners ignore it, so the last owner can always manage members. A `DENY` stored for an owner
   applies once they are demoted.
3. Allowed if the applicable role grants it (the environment role if there is one, otherwise the project role), or an
   `ALLOW` override grants it on the project or the environment.
4. Otherwise `403 permission denied: <permission>`.

Roles and overrides are read on every request, so a change applies to the next request without signing in again.

### Access endpoints

`GET /projects/:projectKey/access` tells clients what the user can do, so they can hide what they can't:

```json
{"data": {"project_id": 1, "role": "EDITOR", "permissions": ["environment:create", "environment:read",
  "environment:update", "flag:create", "flag:update", "project:read"],
  "environments": [{"environment_id": 2, "role": "VIEWER", "permissions": ["environment:read"]}]}}
```

- `permissions` is sorted and lists every permission that the project role or a project override names and `decide`
  allows on the project.
- `environments` has an entry, by `environment_id`, for each environment where the user has a role or an override.
  Its `role` is the environment role, or the project role if there is none. Its `permissions` are the environment
  permissions `decide` allows there. An environment without an entry follows the project's `permissions`.
- `GET /projects/access` returns the same for every project the user has a role in, ordered by `project_id`, from one
  query (`AccessRepository.FindProjectGrants`), which `GET /projects/:projectKey/access` also uses for its one project.
- Every request is still decided on its own.

### Known gaps

`GET /projects` and `GET /projects/access` include a project where a `DENY` on `project:read` stops the user opening
it. Its `permissions` lack `project:read`.

### How a route is guarded

- `decide` in `internal/core/service/authorization.go` makes the decision from the grants `AccessRepository.FindGrants`
  loads in one query. For a project permission it drops the environment's grants first.
- `rest/routes.go` wraps the `RequirePermission` middleware as `can(permission)`. It looks the project up by
  `:projectKey` and, on a route with `:environmentId`, the environment within that project, answering `404` before
  authorizing if either is missing. It puts both in the request context; handlers read them with `ContextProject` and
  `ContextEnvironment` and work with their numeric ids.
- Every route with `:projectKey` must name its permission with `can(...)`. `TestRegisterRoutes_GuardsProjectRoutes`
  fails otherwise.

## Logging

Console logs use the Spring Boot layout. The logger name is the calling function, with its package path abbreviated to
one letter per segment:

```
2026-10-15T02:11:30.259+05:30  INFO 19896 --- [control-plane-server] g.C.b.c.i.a.i.rest.LoggingMiddleware     : Request method=POST uri=/evaluate status=200 latency=1.058ms
```

Every request is logged once, with `error=...` if it failed; server errors log at `ERROR`. When `api.log_file` is set,
the same records also go to that file as JSON lines. `config-dev.yaml` leaves it unset.

## Architecture

Ports and adapters (hexagonal).

| Path                                      | Role                                                                                                       |
|-------------------------------------------|------------------------------------------------------------------------------------------------------------|
| `cmd/`                                    | Composition root: builds and connects services, adapters and the Echo server                               |
| `cmd/migrate/`                            | Applies or rolls back the SQL migrations                                                                   |
| `internal/core/domain/`                   | Domain types and errors                                                                                    |
| `internal/core/port/`                     | Inbound ports that adapters call; outbound ports that core depends on                                      |
| `internal/core/service/`                  | Domain services: business rules over outbound ports                                                        |
| `internal/application/`                   | Inbound port implementations: orchestrate domain services, transactions and tokens                         |
| `internal/adapter/inbound/rest/`          | Routes, and middleware for logging, access tokens, permissions and rate limits                             |
| `internal/adapter/inbound/rest/handlers/` | Handlers, request and response types, and the error handler that maps errors to HTTP                       |
| `internal/adapter/outbound/`              | `postgres`, `passwordhasher` (bcrypt), `tokenissuer` (JWT), `googleidentity`, `mailer`, `evaluationengine` |
| `migrations/`                             | SQL migrations in [golang-migrate](https://github.com/golang-migrate/migrate) format                       |

`cmd/init.go` wires the layers, and dependencies flow one way:

```
outbound adapters ──▶ service.New ──▶ application.New ──▶ port.Services ──▶ NewServer
```

- `service.Dependencies` holds the outbound ports domain services need. `service.New` gives each service only what it
  uses.
- `application.Dependencies` adds the ports only orchestration needs: the transactor, token issuer and identity
  verifier. `application.New` returns every application service as `port.Services`.
- Inbound adapters take `port.Services`, so adding a service never changes their constructors.
- `rest/routes.go` is the single list of HTTP routes.

Two rules keep the layers apart. Both commands print nothing while they hold:

- `internal/core/` never imports an adapter, `config`, `logging` or Echo.
- Adapters depend on `port` interfaces, never on `service` types.

```sh
go list -deps ./internal/core/... | grep -E 'control-plane-server/internal/(adapter|config|logging)|labstack'
go list -deps ./internal/adapter/... | grep 'control-plane-server/internal/core/service'
```

The evaluation engine sits behind the `EvaluationEngine` outbound port, whose adapter translates engine errors into
`domain` errors.

### Adding a service

1. Define its interface in `internal/core/port/inbound.go` and add a field to `port.Services`.
2. Put its business rules in a domain service in `internal/core/service/`, with a constructor that takes only what it
   uses. Construct it in `service.New`.
3. Implement the inbound port in `internal/application/`, wrapping work that must be atomic in `Transactor.WithinTx`.
   Construct it in `application.New`.
4. Add a handler in `internal/adapter/inbound/rest/handlers/` and its routes, wrapped in `v1(...)`, in `rest/routes.go`.
   Handlers return errors instead of writing error responses; map new domain errors to status codes in `statusFor` in
   `handlers/errors.go`.

### Adding a repository

1. Define its interface in `internal/core/port/outbound.go`, using `domain` types only.
2. Implement it in `internal/adapter/outbound/<technology>/`, such as `postgres/`:
   - Use `queryOne` for one row, `queryAll` for many (it returns an empty slice, never `nil`) and `exec` for no rows.
     They join an open transaction through `conn(ctx, pool)` and turn driver errors such as `pgx.ErrNoRows` into
     `domain` errors through `translate`.
   - To report a unique constraint as a `domain` error, add the index name and error to `uniqueErrors` in `postgres.go`.
3. Add a field to `service.Dependencies` and pass it to the services that use it in `service.New`.
4. Construct it in `cmd/init.go`. If it holds a resource such as a pool, close it with a `defer` in `App.Run`, which
   returns after the HTTP server has shut down.
