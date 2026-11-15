---
name: e2e-backend
description: Test the Beacon control plane on its own over HTTP, with no client or browser. Sets up a throwaway Postgres and a fresh control plane, exercises every route's contract, authentication, validation, authorization, rate limits and persistence, then tears it down. Use when asked to test the backend or API end to end, or to verify a control-plane-server change independently of the client.
---

# End-to-end testing the control plane

Run a fresh control plane against a throwaway Postgres on its own ports. Call its HTTP API directly, check the database and logs, then tear everything down.

Never point tests at the developer's running control plane or database, and never stop or modify them.

`go test ./...` covers units and handlers in isolation. This skill covers the running binary: real config, migrations, middleware order, SQL and tokens. If the change touched Go code, run `go vet ./...` and `go test ./...` in `control-plane-server/` first.

## 1. Plan the stack

| Piece         | Developer's port | E2E port |
|---------------|------------------|----------|
| Postgres      | 5432             | 55432    |
| Control plane | 9090             | 18080    |

- Check that the E2E ports are free before starting.
- Note whether the developer's control plane answers on 9090, so the teardown can confirm it still does, or still doesn't.
- Keep binaries, logs and scripts in a new directory in the OS temporary folder, made with `mktemp -d`, and refer to it as `$E2E`. Never put it in the repo or at the root of a drive. Shell variables don't carry over between commands, so set `E2E` to the printed path at the top of each one.
- Prerequisites: Docker, Go (version in `control-plane-server/go.mod`) and Node (only for the token and JSON helpers).

```sh
E2E=$(mktemp -d) && echo "$E2E"
DB_URL='postgres://beacon:beacon@localhost:55432/beacon?sslmode=disable'
```

## 2. Database

Use the image from `control-plane-server/docker-compose.yaml`. Don't mount a volume, so the data disappears with the container.

```sh
docker run -d --rm --name beacon-e2e-backend-db \
  -e POSTGRES_USER=beacon -e POSTGRES_PASSWORD=beacon -e POSTGRES_DB=beacon \
  -p 55432:5432 postgres:18-alpine
until docker exec beacon-e2e-backend-db pg_isready -U beacon -d beacon; do sleep 1; done
```

Query it with `docker exec beacon-e2e-backend-db psql -U beacon -d beacon -tAc "<sql>"`.

## 3. Control plane

Build into `$E2E`, then run the migrations. The server doesn't migrate on startup, and the migrations also seed reference data such as the actions and the built-in roles and policies.

```sh
cd control-plane-server
go build -o "$E2E/control-plane-server" ./cmd
go build -o "$E2E/migrate" ./cmd/migrate
"$E2E/migrate" -path file://migrations -database_url "$DB_URL"
```

- **Where to run it:** start the server from `control-plane-server/`, because it reads `./config-$GO_ENV.yaml`.
- **Config overrides:** every dotted config key can be overridden by an upper-case environment variable with `_` in place of each dot, so `api.server.port` becomes `API_SERVER_PORT`.
- **Mail:** never let a run send real mail. Set `MAIL_PROVIDER=smtp` and point `MAIL_SMTP_HOST` and `MAIL_SMTP_PORT` at a closed local port, so every send fails at once and nothing leaves the machine. Otherwise each sign-up, invite and password email goes to Resend (the default provider) with whatever key the shell holds, or logs in to whatever SMTP account the config names, and every request that sends mail waits on it.
- **OAuth:** point `api.public_url` at the E2E control plane, so the OAuth metadata, the `/mcp` `401` header and the
  `resource` check name it.
- **Run it in the background** with its output going to a log file.

```sh
cd control-plane-server && GO_ENV=dev API_SERVER_PORT=18080 API_PUBLIC_URL=http://localhost:18080 \
  DATABASE_URL="$DB_URL" MAIL_PROVIDER=smtp MAIL_SMTP_HOST=127.0.0.1 MAIL_SMTP_PORT=1 \
  "$E2E/control-plane-server" > "$E2E/control-plane-server.log" 2>&1
```

It's ready when `curl --retry 15 --retry-connrefused --retry-delay 1 http://localhost:18080/healthz` returns 200.

Also test migrations in both directions: run `"$E2E/migrate" -down ...` and then up again on the throwaway database, and confirm that both succeed.

## 4. Map the surface from the code

Work out what to cover from the code at hand, not from memory:

| What                                                                                                | Where                                                          |
|-----------------------------------------------------------------------------------------------------|----------------------------------------------------------------|
| Every route, its method and path, and its middleware: API version wrapper, action guard, rate limit | `control-plane-server/internal/adapter/inbound/rest/routes.go` |
| Routes that need no access token                                                                    | `api.whitelisted_path` in `config-dev.yaml`                    |
| Request and response JSON shapes, required fields                                                   | `internal/adapter/inbound/rest/handlers/*.go`                  |
| Response envelope, and how domain errors map to HTTP statuses                                       | `handlers/response.go`, `handlers/errors.go`                   |
| Business rules: length limits, formats, derived fields                                              | `internal/core/service/*.go`                                   |
| Tables, soft-delete and audit columns, seeded actions, built-in roles and policies                  | `migrations/*.up.sql`                                          |

Write the scenarios down as a list of routes times checks before calling anything, so the coverage is visible.

## 5. Calling the API

Every versioned route needs the header named by `api.version_header` (`X-API-Version: 1.0`). Protected routes need `Authorization: Bearer <access token>`.

The rate limiter and the sign-in counters key on the client IP taken from `X-Forwarded-For`, which the server trusts from loopback. Give each scenario its own `CLIENT_IP` so rate-limited routes don't trip unrelated checks. Take addresses from the documentation ranges (`192.0.2.0/24`, `198.51.100.0/24`, `203.0.113.0/24`); IPv6 addresses in one /64 count as one client.

Load these helpers in the shell or a script in `$E2E`:
- `api` makes a request, prints the status code, and saves the body to `$BODY`, which defaults to `$E2E/body.json`. When several runners share the stack, give each its own `BODY` and its own `CLIENT_IP` range.
- `body` prints the saved body.
- `field` reads one value from it.
- `check` compares the status code and prints `PASS` or `FAIL`.
- `sql` queries the database.

`TOKEN`, `CLIENT_IP` and `API_VERSION` (set it to empty to omit the header) can be set for one call by prefixing it, as in `TOKEN= check ...`.

The helpers read their arguments through an `args` array, never as positional parameters (a dollar sign followed by a digit), because the skill loader replaces those with the words of the skill's arguments. Keep it that way when editing them, here and anywhere else in this file. They need bash.

```sh
API=http://localhost:18080

api() {
  local args=("$@") version=${API_VERSION-1.0}
  curl -s -o "${BODY:-$E2E/body.json}" -w '%{http_code}' -X "${args[0]}" "$API${args[1]}" \
    -H 'Content-Type: application/json' \
    -H "X-Forwarded-For: ${CLIENT_IP:-203.0.113.10}" \
    ${version:+-H "X-API-Version: $version"} \
    ${TOKEN:+-H "Authorization: Bearer $TOKEN"} \
    ${args[2]:+--data "${args[2]}"}
}

body() { cat "${BODY:-$E2E/body.json}"; echo; }

field() {
  local args=("$@")
  node -p "JSON.parse(require('fs').readFileSync(0, 'utf8')).${args[0]}" < "${BODY:-$E2E/body.json}"
}

check() {
  local args=("$@") actual
  actual=$(api "${args[@]:2}")
  if [ "$actual" = "${args[1]}" ]; then echo "PASS ${args[0]}"; else echo "FAIL ${args[0]}: expected ${args[1]}, got $actual $(body)"; fi
}

sql() {
  local args=("$@")
  docker exec beacon-e2e-backend-db psql -U beacon -d beacon -tAc "${args[0]}"
}
```

## 6. Test users and tokens

- **Sign-up works without mail.** Sign up through the sign-up route. Mail can't be delivered (step 3), so sending fails and is only logged; the account is still created.
- **Verify the email before signing in.** Call the verify route with a minted verification token, or take the shortcut: `sql "update users set email_verified_at = now() where email = '<email>'"`.
- **Sign in** returns an access token and a refresh token inside `data`. Use `TOKEN=$(field data.access_token)`.
- **Use at least two users**, plus a third if you need a member with a narrower role, so you can test isolation between users.
- **Invitations work without mail.** The invite route answers `201` with `email_sent: false`, and the invitation is kept. Only the SHA-256 of an invitation token is stored, so to accept one, set a known token: `sql "update invitations set token_hash = encode(sha256('test-token'::bytea), 'hex') where id = <id>"`, then post `{"token": "test-token"}`.

Tokens are HS256 JWTs, issued in `internal/adapter/outbound/tokenissuer`:
- **Header:** `kid` is the base64url encoding of the first 6 bytes of the SHA-256 of the secret.
- **Claims:**
  - `token_type`;
  - `iss` and `aud`, from `api.jwt.issuer` and `api.jwt.audience`;
  - `iat`, `exp` and `jti`;
  - `email` for `email_verification`, or `sub` (the user id) and `version` for every other type.
- **Secrets:** under `api.jwt.*.secrets` in `config-dev.yaml`.

Save this as `$E2E/mint-token.mjs` and run `node "$E2E/mint-token.mjs" <token_type> <secret> <email | userId> [version] [expiresInSeconds]`. A negative lifetime gives an expired token.

```js
import { createHash, createHmac, randomUUID } from 'node:crypto'

const [type, secret, subject, version, ttl = '1800'] = process.argv.slice(2)
const encode = value => Buffer.from(JSON.stringify(value)).toString('base64url')
const kid = createHash('sha256').update(secret).digest().subarray(0, 6).toString('base64url')
const now = Math.floor(Date.now() / 1000)
const claims = { token_type: type, iss: 'beacon', aud: ['localhost'], iat: now, exp: now + Number(ttl), jti: randomUUID() }
Object.assign(claims, type === 'email_verification' ? { email: subject } : { sub: subject, version: Number(version) })
const unsigned = `${encode({ alg: 'HS256', kid, typ: 'JWT' })}.${encode(claims)}`
console.log(`${unsigned}.${createHmac('sha256', secret).update(unsigned).digest('base64url')}`)
```

Read a user's current version with `sql "select version from users where id = <id>"`. Change `iss` and `aud` in the script if the config differs.

## 7. What to check

Apply each group to every route it concerns. Don't only cover the happy path.

**Contract**
- The success status matches the handler, for example 201 on create and 200 otherwise.
- Successful bodies are `{"data": ...}` with the fields the response type declares.
- Error bodies are `{"error": {"message": "..."}}`.
- A 500 must say only `internal server error`, with no internal detail.

**Versioning**
- On every version-wrapped route, a missing or unknown version header is rejected with 400.

**Authentication**
- Whitelisted routes work without a token.
- Every other route answers 401 to each of these:
  - no token;
  - a malformed token;
  - a token signed with the wrong secret, or with a tampered signature;
  - an expired token;
  - the wrong `token_type`, such as a refresh token used as an access token;
  - a token issued before an event that bumps `users.version`, such as a password change or signing out everywhere.
- Refreshing returns new tokens, and stale refresh tokens are rejected.

**Input validation**
- Malformed JSON gives 400 `invalid request body`.
- A missing required field gives 400.
- Non-numeric, zero or negative path ids give 400 `invalid <param>`.
- Values just inside and just outside each limit in the services are accepted and rejected respectively.
- Uniqueness conflicts give 409.

**Authorization** (every route with a `can(...)` action guard in `routes.go`)
- The creator, who gets the `OWNER` role, is allowed.
- A non-member gets 404, so the existence of the resource stays hidden.
- A member whose roles and inline policy don't allow the action on the route's resource gets 403.
- A matching `DENY` statement beats every `ALLOW`, unless the member holds `OWNER`. A statement on `project/*` covers every environment; one on `project/*/environment/<key>` covers only that environment.
- Owner-only actions (`role:manage`, `policy:manage`, `member:manage`) answer 403 for every non-owner, even with an `ALLOW *` statement.
- Set up access through the API only: create policies and roles with the policy and role routes, assign roles with `PUT .../members/:userId/roles`, and give one member an override with `PUT .../members/:userId/policy`. Get role and action ids from `GET .../roles` and `GET /actions`.
- Guard both the parent resource and its children: a child id under the wrong parent must not leak data or allow changes. Another project's role or policy id must answer 400 in a body and 404 in a path.

**Rate limits** (routes with the limiter)
- The burst is accepted, the next request gets 429, and a different `CLIENT_IP` is unaffected.
- Send the burst in parallel, for example with `xargs -P`. The bucket refills while sequential requests run, so a loop of single calls can stay under the limit.

**Persistence and side effects**
- After every write, confirm the rows with `sql`, not only the response.
- Audit columns (`created_by`, `updated_by`) are set, and `updated_at` changes on update.
- Deletes are soft deletes (`is_deleted`) where the schema has that column, and they cascade to dependent rows and access grants.
- Deleted rows disappear from lists and answer 404.
- Listing returns only what the caller can see.

## 8. Check the logs

Request lines in `$E2E/control-plane-server.log` read `POST /sign-in → 200 68ms remote_ip=... request_id=...`, with an `error="..."` attribute when the request failed. Summarize them by route, with ids and 22-character keys folded:
```sh
grep -oE '[A-Z]+ /[^ ]* → [0-9]{3}' "$E2E/control-plane-server.log" \
  | sed -E 's#/[A-Za-z0-9_-]{22}(/| )#/:key\1#g; s#/[0-9]+(/| )#/:id\1#g' | sort | uniq -c
grep -E '→ 5[0-9]{2}' "$E2E/control-plane-server.log"
```
- Every status should be one a scenario expected.
- Any 5xx, and any `ERROR` line other than failed mail sends, is a finding. The second command prints each 5xx with its `error`.

## 9. Tear down

- Stop the control-plane-server background process.
- `docker rm -f beacon-e2e-backend-db`
- Delete `$E2E`.
- Confirm that the developer's own control plane is in the state you noted in step 1, and that `git status` shows nothing left over from the run.

## Report

- The route-by-check matrix, with pass or fail.
- For each failure: the exact request, the expected and actual status, and the body.
- Things you noticed that aren't failures.
- Anything you couldn't clean up, with its full path.

## Windows (Git Bash)

- Use `/c/...`-style paths. Go binaries get an `.exe` suffix.
- Node is a Windows program, so pass it data on stdin, as the `field` helper does, rather than `/c/...` paths.
- Foreground `sleep` may be blocked. Use `curl --retry` or a monitor to wait for readiness.
