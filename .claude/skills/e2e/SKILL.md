---
name: e2e
description: Set up an isolated Beacon stack (throwaway Postgres, a fresh control plane, a production build of the client) and test the whole application end to end in a real browser, then tear it down. Use when asked to test the app end to end, run e2e tests, or verify a change across the client and control plane.
model: Opus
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
| Control plane | 9090             | 18080    |
| Client        | 3000             | 3100     |

- Check that the E2E ports are free before starting. If one is taken, pick another and use it consistently below.
- Keep binaries, logs and the client copy in a new directory in the OS temporary folder, made with `mktemp -d`, and refer to it as `$E2E`. Never put it in the repo or at the root of a drive. Shell variables don't carry over between commands, so set `E2E` to the printed path at the top of each one.
- Prerequisites:
  - Docker
  - Go (version in `control-plane-server/go.mod`)
  - Node and pnpm (version in `packageManager` in `control-plane-client/package.json`)

```sh
E2E=$(mktemp -d) && echo "$E2E"
DB_URL='postgres://beacon:beacon@localhost:55432/beacon?sslmode=disable'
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
- **Mail:** never let a run send real mail. Set `MAIL_PROVIDER=smtp` and point `MAIL_SMTP_HOST` and `MAIL_SMTP_PORT` at a closed local port, so every send fails at once and nothing leaves the machine. Otherwise each sign-up, invite and password email goes to Resend (the default provider) with whatever key the shell holds, or logs in to whatever SMTP account the config names, and every request that sends mail waits on it.
- **Email links:** point the mail link URLs at the E2E client.
- **OAuth:** point `api.public_url` at the E2E control plane and `api.oauth.authorize_url` at the E2E client's consent
  page, so MCP connectors and the consent page see the E2E stack.
- **Run it in the background** with its output going to a log file.

```sh
cd control-plane-server && GO_ENV=dev \
  API_SERVER_PORT=18080 \
  API_PUBLIC_URL=http://localhost:18080 \
  API_OAUTH_AUTHORIZE_URL=http://localhost:3100/oauth/authorize \
  DATABASE_URL="$DB_URL" \
  MAIL_PROVIDER=smtp \
  MAIL_SMTP_HOST=127.0.0.1 \
  MAIL_SMTP_PORT=1 \
  MAIL_VERIFY_URL=http://localhost:3100/verify-email \
  MAIL_RESET_PASSWORD_URL=http://localhost:3100/reset-password \
  MAIL_FORGOT_PASSWORD_URL=http://localhost:3100/forgot-password \
  MAIL_ACCEPT_INVITATION_URL=http://localhost:3100/accept-invitation \
  MAIL_ACCEPT_ORGANIZATION_INVITATION_URL=http://localhost:3100/accept-organization-invitation \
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
  NUXT_PUBLIC_TURNSTILE_SITE_KEY=1x00000000000000000000AA NUXT_TURNSTILE_SECRET_KEY=1x0000000000000000000000000000000AA \
  node .output/server/index.mjs > "$E2E/control-plane-client.log" 2>&1
```

- **Runtime config** comes from `NUXT_*` environment variables, listed in `control-plane-client/.env.example`. Leave the OAuth provider credentials unset and skip social login.
- **Turnstile uses Cloudflare's always-pass test keys.** Without keys a production build blocks sign-up, login and forgot password. The widget loads from `challenges.cloudflare.com`, so the browser needs internet access, and the submit button stays disabled until it shows "Success!".
- **Install dependencies; don't link them.** Don't symlink or junction the repo's `node_modules` into the copy. If the copy sits on another drive (on Windows the temp folder is on `C:`), Nuxt's component scan fails with `path should be a path.relative()d string`.
- **`--prefer-offline`** reuses the local pnpm store and fetches only missing packages. The frozen lockfile pins exact versions and hashes.
- **Wait for readiness** with `curl --retry 15 --retry-connrefused --retry-delay 1 http://localhost:3100/` instead of sleep loops.

## 5. Test users

- **Sign-up works without mail.** Sign up through the UI, or with `POST /sign-up` on the control plane. Mail can't be delivered (step 3), so sending fails and is only logged; the account is still created.
- **Verify the email before signing in.** Either:
  - exercise the real page: mint a verification token and open `/verify-email?token=<token>`; or
  - take the shortcut: `docker exec beacon-e2e-db psql -U beacon -d beacon -c "update users set email_verified_at = now() where email = '<email>'"`.
- **Password reset tokens** are minted the same way for `/reset-password?token=<token>`. They carry the user's current `users.version`, so read it from the database first.
- **Invitations work without mail.** Inviting still saves the invitation, and the UI says the email couldn't be sent. Only the SHA-256 of an invitation token is stored, so set a known one and open `/accept-invitation?token=test-token`: `docker exec beacon-e2e-db psql -U beacon -d beacon -c "update invitations set token_hash = encode(sha256('test-token'::bytea), 'hex') where id = <id>"`.
- **Use at least three users:** a project owner, a member with a narrower role who joined through an invitation, and a non-member. Together they cover what each role sees and that a non-member can't see or change anything.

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
  - after a validation error, fixing the input, pausing for half a second as a person would, and clicking submit once sends the form. Errors re-check 300 ms after typing stops, so an instant click can still land before the error clears. If the first click is lost after the pause, the layout moved under the pointer;
  - server-side validation errors appear as an error toast and leave the form usable.
- **Destructive actions** ask for confirmation, and Cancel changes nothing.
- **Missing and forbidden resources** render `app/error.vue` with the right HTTP status. Check both a direct load and client-side navigation, using `document.querySelector('#__nuxt').__vue_app__.config.globalProperties.$router.push('<path>')`.
- **Navigation across layouts:** reach every dashboard page client-side from a page with the default layout, both with `$router.push` from `/` and through the login redirect (open a protected deep link while logged out, then log in). Nuxt runs the new page's setup before the new layout's, so a page that relies on the layout's data breaks only here; direct loads and navigation inside the app hide it.
- **Access control:** a member with a narrower role sees only the actions their role allows, and a non-member can't list, open or change the project. Also call the `/api/**` routes directly with `fetch` from each user's session, sending `document.querySelector('meta[name="csrf-token"]').content` as the `csrf-token` header on writes.
- **CSRF:** a `POST`, `PUT`, `PATCH` or `DELETE` to `/api/**` from the page's session without the `csrf-token` header, or with a wrong one, gets `403` and changes nothing. The one exception is `DELETE /api/_auth/session`, which signs out without the header.
- **Auth guards:** logged out, protected pages redirect to `/login`; logged in, guest-only pages redirect away.
- **Session ending in the background:** with `curl` and a cookie jar, GET `/login` and take the `csrf-token` meta tag's `content`, then sign in as the same user against the client's `/api/auth/sign-in` and post to `/api/auth/sign-out-all`, both with that value in a `csrf-token` header, then submit a write in the browser tab. Expect one toast, `/login`, and the same page again after logging in.
- **Database state:** confirm every write with `psql` in the container, not only in the UI.
- **Layout:** every page and component the change touches, at every [viewport](#viewports), in light and dark mode.

### Viewports

The breakpoints are Tailwind's defaults; `app/assets/css/main.css` defines none of its own. `xs` is everything below
`sm`, where classes have no prefix. Test each at its narrowest width, where content is tightest, and `xl` again at
wide sizes, up to 2560px, where content capped at a width leaves an empty band (the `design-system` skill's "Fill the
width").

| Viewport | Range       | Size                              | What changes there                                                                                        |
|----------|-------------|-----------------------------------|-----------------------------------------------------------------------------------------------------------|
| `xs`     | under 640px | 390×844                           | 16px gutters, one-column forms, secondary table columns hidden (`max-sm:hidden`)                          |
| `sm`     | 640–767px   | 640×900                           | 24px gutters (`sm:px-6`), two-column form rows (`sm:grid-cols-2`)                                         |
| `md`     | 768–1023px  | 768×1024                          | The full search button shows in the top bar                                                               |
| `lg`     | 1024–1279px | 1024×768                          | The sidebar sits beside the page; below `lg` it opens from the menu toggle with the organization switcher |
| `xl`     | 1280px up   | 1280×800, 1920×1080 and 2560×1440 | Side panels sit beside long forms, such as the flag page's Test                                           |

At each one:
- **No sideways page scroll:** `document.documentElement.scrollWidth <= innerWidth`. A wide table scrolls inside its
  section instead.
- **Nothing overlaps, clips or wraps** where the `design-system` skill says it shouldn't: table rows stay one line, and
  headers, badges and buttons stay readable.
- **No empty bands:** sections, fields and panels reach the panel's right gutter, so nothing stops short of the edge.
  Compare right edges with `getBoundingClientRect()`, such as a field against its section, at 1920 and 2560.
- **Controls that move** between breakpoints (sidebar, switchers, search, side panels) open and work, not only render.
- **Screenshot it** and look at the image.

Resize with `browser_resize`, or `page.setViewportSize` inside `browser_run_code_unsafe` to loop over the sizes.

Browser (Playwright MCP) tips:
- **Snapshots:** take a fresh one before using element refs. Refs go stale after navigation or a re-render.
- **Modals:** don't batch actions across a modal or menu opening or closing. Wait for its text to appear or disappear first, because overlays animate.
- **Toasts:** read them from the DOM with `[...document.querySelectorAll('[aria-label^="Notifications"] li')].map(li => li.innerText)`. While a modal is open the toast region is `aria-hidden`, so role queries and snapshots miss it. Poll for the toast instead of waiting a fixed time; signing in and changing a password take a few seconds.
- **Layout:** the dashboard layout has no `<main>`, so read text from `body` there.
- **Cache:** before testing a rebuilt client on a port the browser has used, clear its cache with `(await page.context().newCDPSession(page)).send('Network.clearBrowserCache')`. Chunks are served `immutable`, and a chunk can keep its name while its content changes, so a stale copy fails the SRI check and the app never hydrates.
- **Full-card links:** links such as `UPageCard` with `to` render as a zero-size `<a>` with an absolutely positioned overlay `span`. Click the overlay.
- **Artifacts:** the tool writes snapshots, console logs and screenshots to `.playwright-mcp/` in the repo root, which is also the only place it can save screenshots. Delete that folder when you finish.

## 7. Check the logs

- **Control plane:** summarize the `method=… uri=… status=…` request lines and flag any 5xx. `ERROR` lines about sending mail are expected.
- **Client:** look at the `[request error]` entries. Deliberate error pages, such as a 404 for a missing resource, are logged as fatal with a stack trace; anything else needs a look.
- **Browser console:** expect failed-resource errors for deliberate 4xx responses. Investigate anything else.

## 8. New or existing bug

When a failure might predate the change under test, build the committed client the same way and run it beside the first one:

```sh
mkdir -p "$E2E/head"
git archive HEAD control-plane-client | tar -x --strip-components=1 -C "$E2E/head"
```

- Run it on another port, such as 3101, with the same `NUXT_SESSION_PASSWORD` and Turnstile keys. Cookies ignore the port, so both clients share one session cookie; with a different password, signing in on one signs you out of the other.
- Repeat the failing steps against it. The bug is new only if the committed build passes.

## 9. Tear down

- Stop the control-plane-client and control-plane-server background processes, and the committed client if you started one.
- `docker rm -f beacon-e2e-db`
- Delete `$E2E` and `.playwright-mcp/`.
- Confirm that the developer's own servers still respond and that `git status` shows nothing left over from the run.

## Report

- What was covered, with pass or fail for each area.
- A page-by-viewport matrix (`xs` to `xl`, light and dark), with pass or fail.
- The exact error text for every failure, and whether it's new or already in the committed code.
- Things you noticed that aren't failures.
- Anything you couldn't clean up, with its full path.

## Windows (Git Bash)

- Use `/c/...`-style paths. Go binaries get an `.exe` suffix.
- `mktemp -d` gives a short enough path, such as `/c/Users/<user>/AppData/Local/Temp/tmp.XXXXXXXXXX`. Put each client copy directly in it rather than in nested folders. pnpm's paths under `node_modules/.pnpm` are long, and past the 260-character path limit `pnpm install` fails in `nuxt prepare` with `Loading @nuxt/nitro-server server builder failed`.
- MSYS path conversion mangles `cmd /c` switches such as `mklink /J`. Use PowerShell if you need a link.
- Foreground `sleep` may be blocked. Use `curl --retry` or a monitor to wait for readiness.
