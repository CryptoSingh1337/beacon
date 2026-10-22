---
name: e2e
description: Set up an isolated Beacon stack (throwaway Postgres, a fresh control plane, a production build of the client) and test the whole application end to end in a real browser, then tear it down. Use when asked to test the app end to end, run e2e tests, or verify a change across the client and control plane.
---

# End-to-end testing Beacon

Run the real stack on its own ports with throwaway data:
- Postgres
- the control plane
- the Nuxt client

Then drive the stack in a browser, confirm results in the database and logs, and tear everything down.

Never point tests at the developer's running servers or database, and never stop or modify them.

## 1. Plan the stack

| Piece         | Developer's port | E2E port |
|---------------|------------------|----------|
| Postgres      | 5432             | 55432    |
| Control plane | 8080             | 18080    |
| Client        | 3000             | 3100     |

- Check that the E2E ports are free before starting. If one is taken, pick another and use it consistently below.
- Keep binaries, logs and the client copy in a scratch directory outside the repo, such as the session scratchpad, and refer to it as `$E2E`.
- Prerequisites:
  - Docker
  - Go (version in `control-plane-server/go.mod`)
  - Node and pnpm (version in `packageManager` in `control-plane-client/package.json`)

```sh
E2E=<scratch>/e2e
DB_URL='postgres://beacon:beacon@localhost:55432/beacon?sslmode=disable'
mkdir -p "$E2E"
```

## 2. Database

Use the image from `control-plane-server/docker-compose.yaml`. Don't mount a volume, so the data disappears with the container.

```sh
docker run -d --rm --name beacon-e2e-db \
  -e POSTGRES_USER=beacon -e POSTGRES_PASSWORD=beacon -e POSTGRES_DB=beacon \
  -p 55432:5432 postgres:18-alpine
until docker exec beacon-e2e-db pg_isready -U beacon -d beacon; do sleep 1; done
```

## 3. Control plane

Build into `$E2E`, then run the migrations. The server doesn't migrate on startup, and the migrations also seed reference data the app needs.

```sh
cd control-plane-server
go build -o "$E2E/control-plane-server" ./cmd
go build -o "$E2E/migrate" ./cmd/migrate
"$E2E/migrate" -path file://migrations -database_url "$DB_URL"
```

- **Where to run it:** start the server from `control-plane-server/`, because it reads `./config-$GO_ENV.yaml`.
- **Config overrides:** every dotted config key can be overridden by an upper-case environment variable with `_` in place of each dot, so `api.server.port` becomes `API_SERVER_PORT`.
- **Email links:** point the mail link URLs at the E2E client.
- **Run it in the background** with its output going to a log file.

```sh
cd control-plane-server && GO_ENV=dev \
  API_SERVER_PORT=18080 \
  DATABASE_URL="$DB_URL" \
  MAIL_VERIFY_URL=http://localhost:3100/verify-email \
  MAIL_RESET_PASSWORD_URL=http://localhost:3100/reset-password \
  MAIL_FORGOT_PASSWORD_URL=http://localhost:3100/forgot-password \
  MAIL_ACCEPT_INVITATION_URL=http://localhost:3100/accept-invitation \
  "$E2E/control-plane-server" > "$E2E/control-plane-server.log" 2>&1
```

It's ready when `GET http://localhost:18080/healthz` returns 200. Direct API calls need the version header from `api.version_header` in the config (`X-API-Version: 1.0`).

## 4. Client

Test a production build, because that's what gets deployed and it renders on the server for real. Build it from a copy of the working tree:
- the copy includes uncommitted changes;
- the developer's dev server and its `.nuxt` directory stay untouched.

```sh
mkdir -p "$E2E/control-plane-client"
(cd control-plane-client && git ls-files -co --exclude-standard -z | tar --null -T - -cf - | tar -xf - -C "$E2E/control-plane-client")
cd "$E2E/control-plane-client"
pnpm install --prefer-offline --frozen-lockfile
./node_modules/.bin/nuxt build
PORT=3100 NUXT_BEACON_API_URL=http://localhost:18080 NUXT_SESSION_PASSWORD=<at least 32 random characters> \
  node .output/server/index.mjs > "$E2E/control-plane-client.log" 2>&1
```

- **Runtime config** comes from `NUXT_*` environment variables, listed in `control-plane-client/.env.example`. Leave the OAuth provider credentials unset and skip social login.
- **Install dependencies; don't link them.** Don't symlink or junction the repo's `node_modules` into the copy. If the copy sits on another drive (on Windows the temp folder is on `C:`), Nuxt's component scan fails with `path should be a path.relative()d string`.
- **`--prefer-offline`** reuses the local pnpm store and fetches only missing packages. The frozen lockfile pins exact versions and hashes.
- **Wait for readiness** with `curl --retry 15 --retry-connrefused --retry-delay 1 http://localhost:3100/` instead of sleep loops.

## 5. Test users

- **Sign-up works without mail.** Sign up through the UI, or with `POST /sign-up` on the control plane. Mail isn't configured, so sending fails and is only logged; the account is still created.
- **Verify the email before signing in.** Either:
  - exercise the real page: mint a verification token and open `/verify-email?token=<token>`; or
  - take the shortcut: `docker exec beacon-e2e-db psql -U beacon -d beacon -c "update users set email_verified_at = now() where email = '<email>'"`.
- **Password reset tokens** are minted the same way for `/reset-password?token=<token>`. They carry the user's current `users.version`, so read it from the database first.
- **Use at least two users**, so you can test that one user can't see or change another's data.

Tokens are HS256 JWTs, issued in `control-plane-server/internal/adapter/outbound/tokenissuer`:
- **Header:** `kid` is the base64url encoding of the first 6 bytes of the SHA-256 of the secret.
- **Claims:**
  - `token_type`;
  - `iss` and `aud`, from `api.jwt.issuer` and `api.jwt.audience`;
  - `iat`, `exp` and `jti`;
  - `email` for `email_verification`, or `sub` (the user id) and `version` for `password_reset`.
- **Secrets:** under `api.jwt.*.secrets` in `config-dev.yaml`.

Save this as `$E2E/mint-token.mjs` and run `node "$E2E/mint-token.mjs" <token_type> <secret> <email | userId> [version]`. Change `iss` and `aud` if the config differs.

```js
import { createHash, createHmac, randomUUID } from 'node:crypto'

const [type, secret, subject, version] = process.argv.slice(2)
const encode = value => Buffer.from(JSON.stringify(value)).toString('base64url')
const kid = createHash('sha256').update(secret).digest().subarray(0, 6).toString('base64url')
const now = Math.floor(Date.now() / 1000)
const claims = { token_type: type, iss: 'beacon', aud: ['localhost'], iat: now, exp: now + 1800, jti: randomUUID() }
Object.assign(claims, type === 'email_verification' ? { email: subject } : { sub: subject, version: Number(version) })
const unsigned = `${encode({ alg: 'HS256', kid, typ: 'JWT' })}.${encode(claims)}`
console.log(`${unsigned}.${createHmac('sha256', secret).update(unsigned).digest('base64url')}`)
```

## 6. Drive the app

Work out what to cover from the code at hand, not from memory:
- **Pages:** `control-plane-client/app/pages/**`. Note which are public, guest-only or protected (the `auth` and `layout` values in `definePageMeta`).
- **Client server routes:** `control-plane-client/server/api/**`.
- **Control-plane routes:** `control-plane-server/internal/adapter/inbound/rest/routes.go`. Note which routes are guarded by a permission.

For every feature, check:
- **Server rendering:** fetch the page's HTML with the session from inside the browser, using `fetch(location.pathname, { headers: { accept: 'text/html' } })`. The data should already be in the HTML, not appear only after hydration.
- **Writes:**
  - a success toast appears and the page shows the change;
  - client-side validation blocks bad input without sending a request;
  - server-side validation errors appear as an error toast and leave the form usable.
- **Destructive actions** ask for confirmation, and Cancel changes nothing.
- **Missing and forbidden resources** render `app/error.vue` with the right HTTP status. Check both a direct load and client-side navigation, using `document.querySelector('#__nuxt').__vue_app__.config.globalProperties.$router.push('<path>')`.
- **Access control:** a second user can't list, open or change the first user's resources. Also try calling the `/api/**` routes directly with `fetch` from that user's session.
- **Auth guards:** logged out, protected pages redirect to `/login`; logged in, guest-only pages redirect away.
- **Database state:** confirm every write with `psql` in the container, not only in the UI.

Browser (Playwright MCP) tips:
- **Snapshots:** take a fresh one before using element refs. Refs go stale after navigation or a re-render.
- **Modals:** don't batch actions across a modal or menu opening or closing. Wait for its text to appear or disappear first, because overlays animate.
- **Full-card links:** links such as `UPageCard` with `to` render as a zero-size `<a>` with an absolutely positioned overlay `span`. Click the overlay.
- **Viewport:** below the `lg` breakpoint the dashboard sidebar collapses behind a toggle. Resize to at least 1024px wide to test the desktop layout.
- **Artifacts:** the tool writes snapshots, console logs and screenshots to `.playwright-mcp/` in the repo root, which is also the only place it can save screenshots. Delete that folder when you finish.

## 7. Check the logs

- **Control plane:** summarize the `method=… uri=… status=…` request lines and flag any 5xx. `ERROR` lines about sending mail are expected.
- **Client:** look at the `[request error]` entries. Deliberate error pages, such as a 404 for a missing resource, are logged as fatal with a stack trace; anything else needs a look.
- **Browser console:** expect failed-resource errors for deliberate 4xx responses. Investigate anything else.

## 8. Tear down

- Stop the control-plane-client and control-plane-server background processes.
- `docker rm -f beacon-e2e-db`
- Delete `$E2E` and `.playwright-mcp/`.
- Confirm that the developer's own servers still respond and that `git status` shows nothing left over from the run.

## Report

- What was covered, with pass or fail for each area.
- The exact error text for every failure.
- Things you noticed that aren't failures.
- Anything you couldn't clean up, with its full path.

## Windows (Git Bash)

- Use `/c/...`-style paths. Go binaries get an `.exe` suffix.
- MSYS path conversion mangles `cmd /c` switches such as `mklink /J`. Use PowerShell if you need a link.
- Foreground `sleep` may be blocked. Use `curl --retry` or a monitor to wait for readiness.
