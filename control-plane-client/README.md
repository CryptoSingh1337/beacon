# Control plane client

The Beacon web app, built on [Nuxt](https://nuxt.com/) and [Nuxt UI](https://ui.nuxt.com/): a landing page, sign-up,
login and password reset, and a signed-in app for organizations, projects, flags, environments, context attributes,
segments, rollout strategies, members, invitations, roles and policies, API keys, the user's account and the AI apps
they connect over OAuth.

## Quick start

Needs Node.js 24, pnpm and a running [Beacon server](../control-plane-server/README.md#quick-start).

```sh
pnpm install
pnpm dev
```

The app runs on `localhost:3000`.

| Command          | Does                                 |
|------------------|--------------------------------------|
| `pnpm build`     | Build for production                 |
| `pnpm preview`   | Preview the production build locally |
| `pnpm lint`      | Run ESLint                           |
| `pnpm typecheck` | Type-check with `vue-tsc`            |

## Configuration

Environment variables, which can go in `.env` (see `.env.example`):

| Variable                          | Description                                                                   |
|-----------------------------------|-------------------------------------------------------------------------------|
| `NUXT_APP_SECRET`                 | At least 32 characters; seals the session cookies. `pnpm dev` generates one   |
| `NUXT_BEACON_API_URL`             | Beacon server URL. Defaults to `http://localhost:9090`                        |
| `NUXT_BEACON_PROXY_SECRET`        | Beacon's `api.proxy.secret`, so Beacon counts each browser by its own IP      |
| `NUXT_OAUTH_GOOGLE_CLIENT_ID`     | Google OAuth client ID, for Google sign-in                                    |
| `NUXT_OAUTH_GOOGLE_CLIENT_SECRET` | Google OAuth client secret, for Google sign-in                                |
| `NUXT_CSURF_ENCRYPT_SECRET`       | Exactly 32 characters; encrypts CSRF tokens. A build generates one if unset   |
| `NUXT_PUBLIC_TURNSTILE_SITE_KEY`  | Cloudflare Turnstile site key. `pnpm dev` uses Cloudflare's test key          |
| `NUXT_TURNSTILE_SECRET_KEY`       | Cloudflare Turnstile secret key. `pnpm dev` uses Cloudflare's test key        |

To enable Google sign-in:

1. In the Google Cloud console, create a "Web application" OAuth client with the redirect URI
   `http://localhost:3000/auth/google`.
2. Put its ID and secret in the two `NUXT_OAUTH_GOOGLE_*` variables.
3. Set the server's `api.oauth.google.client_id` to the same ID. The server rejects ID tokens issued for any other
   client.

[Turnstile](#turnstile) is required in production:

1. In the Cloudflare dashboard, add a Turnstile widget for the app's hostname.
2. Put its site key and secret key in the two `*_TURNSTILE_*` variables.

- A production build has no keys of its own. `$production` in `nuxt.config.ts` declares both empty so the variables
  apply at runtime; without them the widget doesn't load and sign-up, login and forgot password fail.
- `pnpm dev` uses `@nuxtjs/turnstile`'s always-pass test keys, and the widget says "For testing only". Leave the
  variables out of `.env` in development, since an empty value replaces a test key.
- Production builds under test, such as e2e runs, take the same keys: site key `1x00000000000000000000AA`, secret key
  `1x0000000000000000000000000000000AA`.

`img-src` in `nuxt.config.ts` allows `https:` beside `'self'` and `data:`, because a profile picture can be any https
URL. `NuxtImg` serves only Google and DiceBear pictures (`image.domains`) through `/_ipx/`; any other host loads
straight from its URL.

`script-src-attr` in `nuxt.config.ts` allows one inline handler by hash: the `onerror` that `NuxtImg` renders for
`UAvatar`. If an `@nuxt/image` update changes it, recompute the hash:

```sh
printf "%s" "this.setAttribute('data-error', 1)" | openssl dgst -sha256 -binary | base64
```

## How the app talks to Beacon

The browser only calls the Nuxt server (`server/api/`), and the Nuxt server calls Beacon through
`server/utils/beacon.ts`:

- `beaconFetch` adds `X-API-Version` and passes on the browser's IP for Beacon's per-IP rate limits. An unreachable
  Beacon becomes a `502`.
- With `NUXT_BEACON_PROXY_SECRET` set, it sends the secret in `X-Beacon-Proxy-Secret` and the browser's IP in
  `X-Beacon-Client-Ip`: the first `X-Forwarded-For` entry, or the socket address. Beacon then counts that IP even
  behind a hosted proxy ([Sign-in protection](../control-plane-server/README.md#sign-in-protection)). Set it only where
  the host overwrites `X-Forwarded-For` with the browser's address, as Vercel does; elsewhere a browser could choose
  its own IP.
- It also forwards `X-Forwarded-For` (the incoming header, then the socket address), which Beacon trusts only through
  a private network, as in local development.
- `beaconSessionFetch` adds the session's access token. On a `401` it refreshes the token pair and retries once. If the
  refresh is rejected it clears the session and answers `401`; if Beacon is unreachable the session is kept.
- Every `/api/**` response is sent with `Cache-Control: no-store` (`routeRules` in `nuxt.config.ts`), so API key
  secrets and other per-session data aren't cached.
- `/api/**` skips nuxt-security's XSS validator (same `routeRules`), which rejects any body value holding `<` or `>`,
  such as a password, a description or a flag rule. Vue escapes rendered text instead.
- Writes are CSRF-checked by [nuxt-csurf](https://github.com/Morgbn/nuxt-csurf), turned on by nuxt-security's `csrf`
  option. It keeps a secret in an HTTP-only `csrf` cookie (`__Host-csrf` in production) and renders a token from it into
  every page as `<meta name="csrf-token">`. A `POST`, `PUT`, `PATCH` or `DELETE` without that token in a `csrf-token`
  header gets `403`. Only `DELETE /api/_auth/session` is exempt (`routeRules` in `nuxt.config.ts`), because
  nuxt-auth-utils' `clear()` sends it without the header. A forged one can at most sign the user out, and a cross-origin
  `DELETE` still needs a CORS preflight that the server refuses.
- Pages are rendered per request, never prerendered or cached: such a page carries a token with no matching cookie, so
  every write from it would get `403`.
- Without `NUXT_CSURF_ENCRYPT_SECRET` each build encrypts tokens with its own key, so after a redeploy, writes from tabs
  opened earlier get `403` until the page is reloaded.

Sessions use [nuxt-auth-utils](https://nuxt.com/modules/auth-utils):

- The access and refresh tokens live in the server-only part of an encrypted, HTTP-only cookie, so browser code never
  sees them. The cookie lasts 48 hours, like the refresh token.
- The user isn't stored in the cookie. Every session read calls `GET /me` (`server/plugins/session.ts`), so the app
  always shows the current name, email and image.
- Signing out only clears the cookie. Beacon's tokens are stateless and stay valid until they expire; "Sign out
  everywhere" in the [account modal](#account-modal)'s Security section ends them all.
- The handlers in `server/` use h3's auto-imported `defineEventHandler` and helpers, not `nuxt/server`, which lacks
  `getValidatedRouterParams` and whose events `verifyTurnstileToken` doesn't take.
- nuxt-auth-utils passes its Google callbacks and session hooks a `RequestEvent` from `nuxt/server`. On Nuxt 4 it wraps
  the h3 event, so `server/routes/auth/google.get.ts` and `server/plugins/session.ts` hand it to
  `server/utils/beacon.ts` as an `H3Event`. Google's redirects use `sendRedirect` from `nuxt/server`.

## Authentication

| Page                                     | Nuxt route                  | Beacon route                      | Result                                                         |
|------------------------------------------|-----------------------------|-----------------------------------|----------------------------------------------------------------|
| `/signup`                                | `/api/auth/sign-up`         | `POST /sign-up`                   | Beacon emails a verification link; not signed in               |
| `/verify-email?token=`                   | `/api/auth/verify-email`    | `POST /verify-email`              | Goes to `/login`                                               |
| `/login`                                 | `/api/auth/sign-in`         | `POST /sign-in`                   | Signed in, or `/two-factor`. `403` until the email is verified |
| `/login` → Google                        | `/auth/google`              | `POST /sign-in/google`            | Signed in, or `/two-factor`                                    |
| `/two-factor`                            | `/api/auth/two-factor`      | `POST /sign-in/mfa`               | Signed in. A `401` goes back to `/login`                       |
| `/forgot-password`                       | `/api/auth/forgot-password` | `POST /forgot-password`           | Beacon emails a reset link                                     |
| `/reset-password?token=`                 | `/api/auth/reset-password`  | `POST /reset-password`            | Clears the session and goes to `/login`; other sessions end    |
| Account → Security → Password            | `/api/auth/change-password` | `POST /change-password`           | Saves the new token pair; other sessions end                   |
| Account → Security → Add a password      | `/api/auth/add-password`    | `POST /forgot-password`           | Beacon emails a link that adds a password                      |
| Account → Security → Sign out everywhere | `/api/auth/sign-out-all`    | `POST /sign-out-all`              | Clears the session and goes to `/login`                        |
| Account → Profile → Delete account       | `DELETE /api/me`            | `DELETE /me`                      | Clears the session and goes to `/`                             |
| `/oauth/authorize` → Approve or Deny     | `/api/oauth/authorize`      | `GET` and `POST /oauth/authorize` | Back to the AI app with a code, or with `access_denied`        |

- `/verify-email` and `/reset-password` first check that the token looks like an unexpired JWT of the right
  `token_type` (`isWellFormedToken` in `shared/utils/jwt.ts`). If not, they show an error without calling Beacon. They
  can't check the signature, so Beacon still does.
- Beacon's errors, such as `invalid email or password` or a `429` from its
  [sign-in protection](../control-plane-server/README.md#sign-in-protection), show as toasts.

### Two-factor sign-in

When the account has [TOTP](../control-plane-server/README.md#two-factor-authentication) on, Beacon answers the password
or Google step with an `mfa_token` instead of tokens (`startBeaconSession` in `server/utils/beacon.ts`):

- The token waits in a second sealed, HTTP-only cookie, `nuxt-auth-session-mfa` (`pendingSignIn`), for 5 minutes. h3's
  `useSession` seals it with a key `deriveSecret` makes from `NUXT_APP_SECRET`. The session cookie stays empty, so the
  user is signed out until the code step succeeds and the route guard treats them that way.
- `/api/auth/sign-in` answers `{ two_factor: true }` and `login.vue` goes to `/two-factor`; Google sign-in redirects
  there.
- `/two-factor` takes one code, from the authenticator app or a recovery code. `finishBeaconSignIn` trades the cookie's
  token and the code for the session and clears the cookie. A wrong code (`400`) or too many (`429`) keeps it, so the
  user can retry; a `401`, or no pending token, clears it and sends the user back to `/login`.
- The code step has no Turnstile: the password step had one, and Beacon limits codes per IP and per account.

### Connecting AI apps

AI apps such as claude.ai and ChatGPT sign in to Beacon's MCP server with
[OAuth](../control-plane-server/README.md#oauth). Beacon's `api.oauth.authorize_url` points them to the consent page,
`app/pages/oauth/authorize.vue`:

- **Layout.** It uses the auth layout and needs a signed-in user. A signed-out visitor goes through `/login`, Google
  sign-in and two-factor, then the [route guard](#route-guard) brings them back with the query intact.
- **The request.** `oauthAuthorizeSchema` (`shared/utils/oauth.ts`) reads it from the query. Without a `client_id` or
  `redirect_uri` the page says the link is incomplete; Beacon checks the rest with `GET /oauth/authorize` while the
  page renders.
- **A new query is a new page.** The page is [keyed by its full URL](#rules).
- **The card.**
  - It shows the app's name, the host it returns to and the signed-in user, with Switch account (sign out, then back
    here).
  - Every connection asks again.
  - The name is whatever the app registered, so the host is what tells a real Claude from an impostor.
- **Approve** sends `POST /oauth/authorize` and follows its `redirect_to`, replacing the page in the history.
- **Deny** goes to the checked `redirect_uri` with `error=access_denied` and the request's `state`, without calling
  Beacon.
- **Bad requests.** A `400`, such as an unknown client or a `redirect_uri` the client didn't register, shows Beacon's
  message and never leaves the page, since the URI may not be the app's. Other failures offer "Try again".
- **Navigation.** Both buttons navigate with `navigateTo(..., { external: true })`, not a form, because the CSP's
  `form-action 'self'` blocks a form posting to another origin.

### Turnstile

Sign-up, login and forgot password carry a [Cloudflare Turnstile](https://developers.cloudflare.com/turnstile/) check
(`app/components/auth/AuthTurnstile.vue`) above the submit button:

- The submit button stays disabled until the check passes. Google sign-in doesn't need it.
- The page sends the token in a `turnstile-token` header. Once the body validates, `verifyTurnstile`
  (`server/utils/turnstile.ts`) checks the token with Cloudflare before calling Beacon. A missing or rejected token
  gets `400`, and an unreachable Cloudflare `502`.
- A token works once, so a failed submit resets the widget and the button waits for a new token.
- The widget follows the color mode and is re-rendered when it changes.
- Turnstile belongs to the web app. Beacon's own `/sign-up`, `/sign-in` and `/forgot-password` take no token and rely
  on its [sign-in protection](../control-plane-server/README.md#sign-in-protection).

### Route guard

`app/middleware/auth.global.ts` guards every page:

- Pages need a signed-in user by default. `auth: false` opens a page to everyone; `auth: { unauthenticatedOnly: true }`
  (login, two-factor, sign-up, forgot password) sends a signed-in user to `/dashboard`.
- A signed-out visitor goes to `/login`, and the page they asked for, query included, is kept in a `redirect` cookie for
  an hour. The first page opened after signing in, with a password or Google and any two-factor code, goes there
  instead.
- If the session hasn't been read yet, the guard reads it before deciding.

### Keeping the session current

- **Expired access token during SSR.** nuxt-auth-utils reads the session through an internal request whose
  `Set-Cookie` never reaches the browser, so a token refreshed there would be lost. `server/middleware/session.ts`
  refreshes it on the page request instead (HTML requests with a session cookie only), sends the new cookie with the
  page, and copies it into the request's `cookie` header so the internal read uses it.
- **Session read.** During SSR the server reads `/api/_auth/session` and the browser reuses the result while hydrating.
- **Session ended in an open tab**, for example by "Sign out everywhere" or a password change elsewhere.
  `app/plugins/session.client.ts` re-reads the session when a query or mutation fails with `401`. If the session has
  ended, it clears every query, shows the server's message, closes modals and reloads the route, so the guard sends the
  user to `/login` and back afterwards. Only one check runs at a time, so a burst of failures gives one toast. A `401`
  that isn't about the session, such as an expired reset link opened while signed in, leaves the user signed in.

## App shell

Every signed-in page uses `app/layouts/dashboard.vue`, a Nuxt UI dashboard with a fixed top bar across the full width
and the sidebar below it.

The **top bar**, from left to right:
- **Sidebar button:** a menu icon that collapses the sidebar to its rail or expands it again, or below `lg` opens it.
- **Logo:** links to `/dashboard`. Below `lg` it moves into the sidebar's header.
- **Organization switcher** (`OrganizationSwitcher.vue`): lists the user's organizations, each with the user's role,
  and "New organization". Switching keeps the current organization section. Below `lg` it moves to the top of the
  sidebar, leaving the top bar room for the project's name.
- **Project switcher:** lists the current organization's projects, each with the user's roles, then "All projects"
  (the organization's projects page) and, for owners and admins, "New project". Switching keeps the current section.
  From `lg` it reads `Organization / Project`.
- **Search** (`app/components/app/AppSearch.vue`): lists the current sections, the project's environments, the current
  organization's projects, every organization, a few actions and a theme switcher.
- **Refresh button:** a ghost icon before the theme button, only on pages whose `definePageMeta` sets `refreshKey`, the
  query key to refetch (typed in `app/types/page-meta.d.ts`). It awaits `queryCache.invalidateQueries` on that key,
  which refetches the matching queries on screen, and spins meanwhile. An infinite list refetches every page it has
  loaded, in order, so the scroll position holds.
- **Theme button.**
- **User's avatar:** opens the user menu with Account, which opens the [account modal](#account-modal), and "Sign
  out".

The **sidebar** holds only the sections of the open project, or else of the current organization, and is hidden when
there are none:
- **Project sections** come from `projectSectionGroups` (Release: Overview, Flags, Environments, Attributes, Segments,
  Rollout strategies; Team: Members & invitations, Access, Change requests, Audit log; Connect: API keys; then
  Settings) and show under their group names.
- **Organization sections** come from `organizationSections` (Projects, Members & invitations, Audit log, Settings)
  and show under "Organization".
- Both live in `app/utils/navigation.ts`. The rail hides the names. `projectSections` flattens the groups for search
  and shortcuts.
- A section is active on its page and every page under its path, so a flag's page keeps Flags highlighted and the
  compare page Environments (`navigationItem` in the layout). Overview and an organization's Projects match exactly.
- **Settings** opens a [settings modal](#settings-modals) rather than a page: its entry has the `openSettings` callback
  the layout passes in as `onSelect`, where the others have a `to`.

The current organization is the open project's, else the one in the URL, else the last one used, else the first
(`lastOrganization`). The layout keeps its key in the `last-organization` cookie (`useLastOrganizationKey`), so
`/dashboard` reopens it.

The sidebar collapses to a 48px icon rail, remembered in the `dashboard-sidebar-nav` cookie so SSR renders the same
width. The rail centers the icons and puts a divider between groups. Below `lg` it becomes a slideover opened from the
top bar, with the logo and a close button in its header and the organization switcher above the sections.

While the sidebar is open, the top bar's logo block is as wide as it (`14rem`, less the bar's padding), so the
divider after the logo lines up with the sidebar's edge. The block reads the sidebar's `data-collapsed` with
`group-has-*`, so SSR renders the right width without waiting for the sidebar's state.

| Shortcut                         | Does                                                                                    |
|----------------------------------|-----------------------------------------------------------------------------------------|
| Ctrl K / ⌘K                      | Open search                                                                             |
| `[`                              | Collapse or expand the sidebar                                                          |
| `g` `a`                          | Open the account modal                                                                  |
| `g` `p`, `m`, `u`, `s`           | On an organization page: its Projects, Members & invitations, Audit log or Settings     |
| `g` `o`, `f`, `e`, `t`, `n`, `l` | The project's Overview, Flags, Environments, Attributes, Segments or Rollout strategies |
| `g` `c`                          | The project's Change requests                                                           |
| `g` `m`, `r`, `u`, `k`, `s`      | The project's Members & invitations, Access, Audit log, API keys or Settings            |

Shortcuts don't fire while typing in a field.

### Account modal

The user's account settings live in `app/components/account/AccountModal.vue`, which the layout renders on every
signed-in page:
- **Opening it:** Account in the user menu, `g` `a` or search. The open section lives in `?account=`, so the modal
  opens on whatever page the user is on and survives a reload.
- **The query:** `useAccountModal` reads `?account=`, and its `open` and `close` set and clear it with
  `router.replace`, keeping the rest of the query, so opening and switching add no history. An unknown value opens
  Profile.
- **Layout:** sections are listed on the left, or as a scrolling row on small screens, with the open section on the
  right. Its height is fixed (`42rem`, or the viewport), so switching sections doesn't resize it.

| Section        | `?account=`      | Holds                                                                                            |
|----------------|------------------|--------------------------------------------------------------------------------------------------|
| Profile        | `profile`        | The user, email verification, member-since date; the name and picture form; deleting the account |
| API keys       | `api-keys`       | `UserApiKeys.vue`: [personal API keys](#personal-api-keys)                                       |
| Connected apps | `connected-apps` | `UserOAuthGrants.vue`: the MCP server URL and the [AI apps](#connected-apps) signed in with OAuth |
| Security       | `security`       | Change or add a password; two-factor authentication; sign out everywhere                         |

- **Profile:** saving sends `PUT /api/me` (`useAuth().updateProfile`). It re-reads the session, so the top bar shows the
  change, and invalidates the lists that show names and pictures (`keysShowingUsers` in `app/utils/keys.ts`). The
  server's rules are in its [Profile](../control-plane-server/README.md#profile) section.
- **Picture field:** it's empty while the user has the generated initials picture (`isInitialsPicture` in
  `app/utils/avatar.ts`). Saving it empty keeps the initials, which then follow a rename.
- **Deleting the account:** the danger row at the end of Profile opens `AccountDeletionModal.vue`. It lists the
  organizations deleted with the account, with their member and project counts, from `GET /api/me/deletion`, and asks
  the user to type their email, plus a code or recovery code while TOTP is on. Delete account sends `DELETE /api/me`,
  then clears the session and goes to `/`. What Beacon deletes is in its
  [Account deletion](../control-plane-server/README.md#account-deletion) section.
- **Password:** a user with a password (`has_password` on the session user) gets the change-password form. A
  Google-only user gets Add a password instead, which emails them the reset link through `/api/auth/add-password`.
  That route takes the email from the session, so it needs no Turnstile check. Using the link ends every session,
  this one included.
- **Two-factor authentication** (`TotpSection.vue`) shows whether TOTP is on and how many recovery codes are left, from
  `GET /api/me/totp`. Turn on opens `TotpSetupModal.vue`: the current password (skipped when the user has none,
  `has_password` on the session user), then the server's QR code, the key to type in and a code to confirm, then the
  recovery codes, shown once, which only Done closes. Turn off opens `TotpDisableModal.vue`, which takes a code or a
  recovery code. Both invalidate `['totp']`.

### Settings modals

A project's and an organization's settings are modals too, which the layout renders on every signed-in page:
`ProjectSettingsModal.vue` for the open project and `OrganizationSettingsModal.vue` for the current organization.

- **Opening them:** Settings in the sidebar, `g` `s` or search. `?settings=project` or `?settings=organization` holds
  the open one; `useSettingsModal` sets and clears it with `router.replace`, as `useAccountModal` does `?account=`. Any
  other value opens nothing.
- **Contents:** General, with the key, the name and a project's description, then the danger row for those who may
  delete. Opening resets the form to the saved values, and saving keeps the modal open.
- **Deleting a project** goes to `/dashboard`, which closes the modal, then invalidates `['projects']`.
- **Deleting an organization** closes the modal before invalidating, so it never shows the organization the layout
  falls back to while the deleted one drops out of the list.

### Adding a project section

1. Add an entry to a group in `projectSectionGroups` in `app/utils/navigation.ts` with a label, icon, path and `g`
   shortcut.
2. Add the page under `app/pages/projects/[projectKey]/`. It receives `project` as a prop and renders a
   `UDashboardPanel` with a `UPageHeader` in `#header` and `PanelSection`s in `#body`, as the
   [`design-system` skill](../.claude/skills/design-system/SKILL.md#page-anatomy) lays out. A table goes in a
   `scroll` section, so only its rows scroll.

The sidebar, search and shortcuts pick it up from the array.

## Data

Data goes through [Pinia Colada](https://pinia-colada.esm.dev/):

- **Composables are services.** Each one in `app/composables/` owns its URLs, calls them with `useRequestFetch` (so SSR
  requests carry the session cookie) and returns query options such as `environmentsQuery(projectKey)`: a key and a
  fetch function.
- **Writes send the CSRF token.** A composable with writes builds `headers` from `useCsrf()` and passes them on every
  call with a `method`.
- **Pages read with `useQuery`**, for example `useQuery(environmentsQuery(projectKey))`, or `useInfiniteQuery` for a
  paged list (see [Lists](#lists)). Components asking for the same key share one entry and one request.
  `useProjectAccess()` is the only composable that wraps a query itself.
- **Writes are `useMutation`, where the write starts.** `onSuccess` shows the toast, awaits
  `useQueryCache().invalidateQueries({ key })` for the changed keys, then closes the modal or navigates. `onError` shows
  the server's message through `useNotify`. Buttons show `isLoading`.

| Key                                        | Loaded by                                            | Holds                                                                   |
|--------------------------------------------|------------------------------------------------------|-------------------------------------------------------------------------|
| `['organizations']`                        | `app/layouts/dashboard.vue`                          | The user's organizations, each with their role                          |
| `['organization-members', :key]`           | `app/pages/organizations/[orgKey]/members.vue`       | Pages of the organization's members and their roles                     |
| `['organization-invitations', :key]`       | `app/pages/organizations/[orgKey]/members.vue`       | Pages of pending invitations, only for owners and admins                |
| `['projects']`                             | `app/layouts/dashboard.vue`                          | The user's projects in every organization                               |
| `['projects', 'access']`                   | `app/layouts/dashboard.vue`                          | Their owner flag, roles and statements on each project                  |
| `['environments', :key]`                   | `app/pages/projects/[projectKey].vue`                | The project's environments                                              |
| `['flags', :key, :environmentId]`          | Nothing; the prefix of the four keys below           | Invalidating it refetches the environment's lists, tags, flags          |
| `[…, 'list', :filter]`                     | `app/pages/projects/[projectKey]/flags/index.vue`    | Pages of the flags matching a search, tags and Active/Archived          |
| `[…, 'tags']`                              | The flags list, `FlagTagsField.vue`                  | The tags the environment's flags use                                    |
| `[…, 'compare', :sourceId, :differs]`      | `environments/compare.vue`                           | Pages of the source flags beside the target's, keyed by target          |
| `['flags', :key, :envId, :flagId]`         | `app/pages/projects/[projectKey]/flags/[flagId].vue` | One flag                                                                |
| `['flag-versions', :key, :envId, :flagId]` | `FlagHistory.vue`                                    | Pages of a flag's versions, newest first; a toggle leaves it            |
| `[…, :flagId, :version]`                   | `FlagVersionDetail.vue`                              | One version and the one before it                                       |
| `['change-requests', :key]`                | Nothing; the prefix of the three keys below          | Invalidating it refetches every request list and request                |
| `[…, 'list', :status]`                     | `change-requests.vue`                                | Pages of the requests with one status, newest first                     |
| `[…, 'pending', :envId]`                   | The flag page, while its environment is protected    | Every pending request in the environment                                |
| `[…, :changeRequestId]`                    | `ChangeRequestDetail.vue`                            | One request                                                             |
| `['attributes', :key]`                     | `attributes.vue`, the flag page, rollout strategies  | The project's context attributes                                        |
| `['attribute-flags', :key, :id]`           | `FlagUsage.vue` in the attribute modals              | Pages of the flags whose rules use an attribute                         |
| `['attribute-segments', :key, :id]`        | `AttributeSegments.vue`                              | Pages of the segments whose expressions use an attribute                |
| `['attributes', :key, 'check', …]`         | `FlagRulesField.vue`, `SegmentModal.vue`             | Rule checks for the listed expressions, in the browser only             |
| `['segments', :key]`                       | `segments.vue`, `FlagRulesField.vue` while editable  | The project's segments                                                  |
| `['segment-flags', :key, :id]`             | `FlagUsage.vue` in the segment modals                | Pages of the flags whose rules use a segment                            |
| `['rollout-strategies', :key]`             | `rollout-strategies.vue`, `FlagForm.vue`             | The project's rollout strategies                                        |
| `['members', :key]`                        | `app/pages/projects/[projectKey]/members.vue`        | Pages of the project's members, roles and inline policies               |
| `['invitations', :key]`                    | `app/pages/projects/[projectKey]/members.vue`        | Pages of pending invitations, only with `member:invite`                 |
| `['roles', :key]`                          | `access.vue`, `MemberRoleModal.vue`                  | The built-in and project's roles                                        |
| `['roles', :key, 'invitation']`            | `InvitationModal.vue`                                | The roles the user may invite with                                      |
| `['policies', :key]`                       | `app/pages/projects/[projectKey]/access.vue`         | The built-in and project's policies                                     |
| `['api-keys', :key]`                       | `app/pages/projects/[projectKey]/api-keys.vue`       | Pages of the project's API keys, only for an owner                      |
| `['audit-log', 'project', :key]`           | `app/pages/projects/[projectKey]/audit-log.vue`      | Pages of the project's audit events, only with `project_audit_log:read` |
| `['audit-log', 'organization', :key]`      | `app/pages/organizations/[orgKey]/audit-log.vue`     | Pages of the organization's audit events, only for owners and admins    |
| `['user-api-keys']`                        | `UserApiKeys.vue` in the account modal               | Pages of the signed-in user's personal API keys                         |
| `['oauth-grants']`                         | `UserOAuthGrants.vue` in the account modal           | Pages of the AI apps the user connected with OAuth                      |
| `['mcp-server']`                           | `UserOAuthGrants.vue` in the account modal           | The MCP server URL, from Beacon's protected resource metadata           |
| `['oauth-authorization', :query]`          | `app/pages/oauth/authorize.vue`                      | Beacon's check of a consent request: the app's name and redirect URI    |
| `['totp']`                                 | `TotpSection.vue` in the account modal               | Whether TOTP is on, and the recovery codes left                         |
| `['account-deletion']`                     | `AccountDeletionModal.vue`                           | The organizations deleting the account would delete                     |
| `['actions']`                              | `PolicyStatementsField.vue`, `ApiKeyModal.vue`       | Every action, for policy statements and API key scopes                  |

Keys live in `app/utils/keys.ts`. A key matches every key that starts with it, so invalidating `['projects']` also
refetches the access.

### Rules

- **No cache between visits.** `colada.options.ts` sets `gcTime: 0`: a query keeps data only while a mounted component
  uses it, and each page visit waits for fresh data. Queries on screen refetch after writes, on window focus or
  reconnect, and when another component mounts with them more than 5 seconds after they loaded.
- **Queries count as used from `refresh()`.** Pinia Colada normally counts a component as using a query once it mounts,
  so with `gcTime: 0` a page awaiting several queries would drop the first to answer. The plugin in `colada.options.ts`
  tracks the component from the moment its setup calls `refresh()`.
- **Await a query only while it's pending.**
  - A page that needs data in its server-rendered HTML calls `await refresh()` inside `if (isPending.value)`, plus the
    query's own `enabled` condition, such as `canRead.value`.
  - Setup runs again in the browser while the page hydrates. The query then already holds the server's result, so the
    check skips it.
  - Without the check, the browser fetches again, and an error from the server is refetched.
- **Pages that read their query once remount when it changes.**
  - `accept-invitation.vue`, `accept-organization-invitation.vue`, `reset-password.vue` and `oauth/authorize.vue` copy
    their query into constants during setup. So `definePageMeta({ key: route => route.fullPath })` gives a new query a
    new page.
  - Pages whose query is UI state, such as filters, `?tab=` or `?account=`, keep the default key, so changing it with
    `router.replace` doesn't remount them.
- **One set of options per key on screen.** The last `useQuery` for a key sets the options of its entry, so a component
  that passes `enabled: false` for a key the page also reads stops invalidation from refetching it. Such a component
  takes the data as a prop instead, as `RuleInput.vue` takes the segments from `FlagRulesField.vue`.
- **SSR errors stay in the query.** `ssrCatchError` keeps a server-side failure in the query's state so the page
  decides what to show; `app/plugins/fetch-error.ts` carries fetch errors to the browser in the payload as `NuxtError`s.
- **The layout loads the organizations and projects**, because it renders the switchers and Vue renders the layout
  before the page's setup finishes. On client navigation from another layout (such as `/login`), the page's setup runs
  first, so pages that read the organizations, projects or access wait while they're pending.
- **`pages/projects/[projectKey].vue` is the parent of every project section.** It finds the project in the list
  (`404` if missing, `403` without `project:read`), loads its environments, and passes `project` to the section, which
  renders its own panel.
- **`pages/organizations/[orgKey].vue` is the parent of every organization section.** It finds the organization in
  the list (`404` if missing), waits for the projects and access, and passes `organization` to the section. The
  Projects section filters `['projects']` by `organization_id` rather than loading the organization's projects again.
- **`/dashboard` opens the last organization used** that's still in `['organizations']`, or the first. With none, it
  offers "New organization".
- **Order around project changes.** After creating a project or accepting an invitation, wait for `['projects']` to
  refetch, then open the project. After deleting or leaving one, go to `/dashboard` first and invalidate after, so the
  project page never renders without its project.
- **Order around organization changes.** After creating one, wait for `['organizations']`; after accepting an
  invitation, for `['organizations']` and `['projects']`; then open it. After deleting or leaving one, wait for both,
  then go to `/dashboard`, so it opens an organization that still exists. Meanwhile `pages/organizations/[orgKey].vue`
  renders no section, since its organization is gone.
- **Signing out clears every query**, so the next user on the tab never sees the last user's data.

### Lists

Beacon returns lists a page at a time (server's [Lists](../control-plane-server/README.md#lists)). The list routes in
`server/api/` pass `cursor` and `limit` through (`pageQuerySchema` in `server/utils/params.ts`) and return the `Page<T>`
from `shared/utils/pages.ts`. The flags list also passes its filters (`flagListQuerySchema`); the schemas drop any other
query key.

- **Lookups follow every page.** Organizations, projects, environments, attributes, segments, rollout strategies,
  roles and policies feed switchers, pickers and access checks, so their queries call `fetchAllPages`
  (`app/utils/pages.ts`), which asks for 100 at a time until `next_cursor` is `null`, and return one array.
- **Other lists are infinite.** Their composables return infinite query options (`initialPageParam: 0`,
  `getNextPageParam: page => page.next_cursor`). Pages read them with `useInfiniteQuery`, flatten `data.pages` into
  rows, and put `ListMore` (`app/components/ListMore.vue`) under the table. It loads the next page when it scrolls into
  view, and again after each page while it's still on screen, with a spinner meanwhile.
- **The flags list, the audit logs, Change requests and Compare environments are virtualized.** They keep every loaded
  page, which can reach thousands of rows, so their tables keep only the rows in view, and 12 either side, in the DOM.
  The server still renders the whole first page. Their columns have fixed widths, so they don't move as rows scroll in
  and out, and longer values end in an ellipsis. See the `design-system` skill's Tables for how.
- **Invalidating an infinite list** refetches every page it has loaded, in order, so rows don't disappear after a
  write.

### Errors

- A query that fails while its page loads is a fatal error. A failed refetch of data already on screen keeps the data.
- If the organizations, project list or access fail with nothing to show, the layout shows "Couldn't load your
  projects" with "Try again" and keeps the response status.
- Other fatal errors render `app/error.vue`. Signed in, it shows inside the app shell with "Try again" (except on a
  `404`) and "Back to projects". Signed out, it's a plain error page.

## Organizations

Every project belongs to an organization, and the user works in one organization at a time (see
[App shell](#app-shell)). Each organization has three sections under `/organizations/:orgKey`, Projects, Members &
invitations and Audit log, and a [settings modal](#settings-modals).

The user's role comes with each organization in `['organizations']`. `organizationCan(organization, action)` in
`app/utils/organizations.ts` mirrors the server's
[Organization roles](../control-plane-server/README.md#organization-roles):

| Action                                                          | Needs          |
|-----------------------------------------------------------------|----------------|
| Open the organization, see its members, leave it                | Any role       |
| "New project"                                                   | Owner or admin |
| Edit the name in Settings                                       | Owner or admin |
| See and manage invitations; change roles and remove members     | Owner or admin |
| See the audit log                                               | Owner or admin |
| Invite as, change or remove an Owner, or resend an Owner invite | An owner       |
| The Settings danger zone                                        | An owner       |

- **Projects** lists the organization's projects the user can open, with each key, description, the user's roles and
  the creation date; clicking a row opens the project. Members who aren't on any project are told an owner or admin
  has to add them.
- **Members & invitations** has a Members tab and an Invitations tab, kept in `?tab=` as on the project's
  [Members & invitations](#members) page.
- **Members** lists each member's role and when they joined. The ⋯ menu holds Change role, Remove, or "Leave
  organization" on the user's own row. Removing, demoting or leaving as the last owner shows Beacon's `409` as a toast,
  since the page sees only the members loaded so far. Changing the user's own role also refetches `['organizations']`
  and `['projects']`, since an owner or admin owns every project.
- **Invitations**, for owners and admins, work like [project invitations](#invitations), with the role picked from
  Owner, Admin and Member and the link going to `/accept-organization-invitation?token=...`. That page answers like
  `/accept-invitation`, except that "already a member" says "You're already a member of this organization".
- **Audit log** lists who changed the organization, its members, its invitations and its projects. See
  [Audit log](#audit-log).
- **Settings** ([settings modal](#settings-modals)) edits the name. Deleting the organization asks for its name and
  deletes its projects too.
- Owners and admins of a project's organization are owners of the project without being its members: `owner` is true
  in its access, and they don't appear on its members list.

## Project access

The app shows only the actions the user can take. `useProjectAccess()` in `app/composables/useProjects.ts` reads
`['projects', 'access']` (Beacon's `GET /projects/access`) and exposes:

- `can(project, action, environmentKey?)`: whether the user may take the action on the project, or on one of its
  environments when `environmentKey` is given.
- `owner(project.id)`: whether the user owns the project, by holding `OWNER` or as an owner or admin of its
  organization.
- `roles(project.id)`: the user's role labels, joined with commas, such as "Editor, Release managers". An owner who
  doesn't hold `OWNER`, such as an organization owner or admin, gets "Owner" first.

| Action                                     | Needs                                                             |
|--------------------------------------------|-------------------------------------------------------------------|
| Open a project, see its members and access | `project:read`                                                    |
| Edit the name and description in Settings  | `project:update`                                                  |
| The Settings danger zone                   | `project:delete`                                                  |
| See and manage invitations                 | `member:invite`                                                   |
| Remove a member                            | `member:remove`                                                   |
| "New environment"                          | `environment:create`                                              |
| Edit and Delete on an environment          | `environment:update` and `environment:delete` on that environment |
| See an environment's flags                 | `environment:read` on that environment                            |
| "New flag"                                 | `flag:create` on that environment                                 |
| Edit a flag, flip its switch, or restore   | `flag:update` on that environment                                 |
| Edit tags, select, archive and unarchive   | `flag:update` on that environment                                 |
| Delete a flag                              | `flag:delete` on that environment                                 |
| Protect and Remove protection              | An owner                                                          |
| Approve a change request                   | `change_request:approve` on its environment; see below            |
| Close a change request                     | Its author, or anyone who may approve it                          |
| See the audit log                          | `project_audit_log:read`                                          |
| New attribute, Import, Edit and Delete     | `attribute:manage`                                                |
| New segment, Edit and Delete a segment     | `segment:manage`                                                  |
| New strategy, Edit and Delete a strategy   | `rollout_strategy:manage`                                         |
| Change a member's roles and inline policy  | An owner                                                          |
| Create, edit and delete roles and policies | An owner                                                          |
| See, create and revoke API keys            | An owner                                                          |
| Leave the project                          | Any member                                                        |

- `can` is true for an owner. Otherwise `allows` in `app/utils/policies.ts` evaluates the statements as the server
  does: the resource is `project/<project.key>`, or `project/<project.key>/environment/<environmentKey>`, a statement
  covers a resource or anything under it, `*` stays within one path segment, and a matching Deny beats every Allow.
  The rules are in the server's [Authorization](../control-plane-server/README.md#authorization).
- Pass the environment key for environment actions: `environment:read`, `environment:update`, `environment:delete`
  and `flag:*`.
- Access is keyed by the numeric `project.id`; URLs, API calls and resources use `project.key`.
- A missing action removes the control, except in Settings, where the form stays visible but disabled with a note.
  A table with no actions left hides its actions column, and a row with none has no ⋯ menu.
- Access is refetched whenever `['projects']` is invalidated and on window focus, so a role or policy changed by
  someone else shows up when the user returns to the tab.
- It only hides controls; Beacon still decides every request.

## Flags

`/projects/:projectKey/flags` lists one environment's flags. The environment picker keeps its choice in
`?environment=`, set with `router.replace`; without one, the page opens the first environment the user can read.

- **Toolbar:** the environment picker, a search box, a Tags menu and an Active | Archived switch. The search sends `q`
  (the key or name contains it) 300 ms after typing stops, the Tags menu lists the environment's tags and keeps flags
  with every chosen one, and Archived lists only archived flags. They live in the query (`?q=`, repeated `?tag=`,
  `?archived=true`), so a reload or a shared link keeps them; picking another environment clears them.
- The table shows each flag's name, key, description, type, tags, schedule, rollout and an Enabled switch, or in the
  Archived view the date it was archived. Tags shows an outline Temporary badge for a temporary flag, then its tags:
  one and `+N` beside Temporary, two otherwise. The schedule is "Starts", "Ends" or "Ended" and a date (`flagSchedule`
  in `app/utils/flags.ts`), or `—` when none applies. Rollout is the share served now, with "· ramp" after a gradual
  one (`flagRolloutLabel` in `app/utils/rollouts.ts`), or `—` without one. Rules and values can be long, so they show
  only on the flag's page.
- **The switch** saves straight away: it sends only `enabled` (`patchFlag` in `useFlags`), which doesn't change the
  flag's `version`.
- **Clicking a row** opens the [flag page](#flag-page) and **New flag** opens `/flags/new`, both with `?environment=`.
  The ⋯ menu holds Archive (or Unarchive) and Delete; Archive and Delete ask for confirmation.
- **Compare** in the header opens [Compare and promote](#compare-and-promote) with the viewed environment as From. It
  shows when the project has two or more environments.
- **Selection:** with `flag:update`, a checkbox column selects rows, and a bar above the table archives or unarchives
  them in one request. It stops at 100 (`maxArchivedFlags` in `shared/utils/projects.ts`): the other rows' boxes
  disable and the bar says "At most 100 at a time". The header box adds the first unselected loaded rows up to the
  limit, keeping those already picked, and clears the selection once it's full. Only flags that are off can be
  archived; if one is on, the server's message names it and nothing changes. The selection clears when the
  environment, filters or view change.
- **Empty states** tell apart a new environment, filters that match nothing (with Clear filters) and an empty
  Archived view.
- Without `environment:read` on the chosen environment, the page skips the request and says the user can't see its
  flags. A project without environments asks for one first.
- In a protected environment a `Protected` badge follows the picker, and every write raises a
  [change request](#change-requests) instead.
- The rules are in the server's [Flags](../control-plane-server/README.md#flags).

### Flag page

`flags/[flagId].vue` (`/projects/:projectKey/flags/:flagId?environment=`) and `flags/new.vue` share
`FlagForm.vue`. An unknown environment or flag shows a `404`; missing `environment:read`, or `flag:create` for a new
flag, a `403`.

- **Header:** the name, description, environment, type, lifetime (Temporary or Permanent), tags and key, with Test
  (below `xl`), the Enabled switch and a ⋯ menu holding Edit tags, Archive or Unarchive, and Delete.
  The Flags link above the name returns to the same environment.
- **Edit tags** (`FlagTagsModal.vue`) sets the tags and the lifetime with one PATCH, which doesn't change `version`.
  The tag picker (`FlagTagsField.vue`) suggests the environment's tags and turns a typed one into a valid tag
  (`slugFromText` in `app/utils/flags.ts`). At 20 tags (`maxFlagTags`) the other suggestions disable and typing adds
  none. A new flag's Details hold the same two fields, Temporary by default.
- **Archived:** a notice above the tabs offers Unarchive. The switch, the form and History's restore are disabled
  until then, as the server refuses changes to an archived flag.
- **Protected environment:** a `Protected` badge follows the environment's, and the action bar's button reads Request
  approval. While a request touching the flag is pending, a notice above the tabs offers View request, and the switch,
  the form, the ⋯ menu and History's restore are locked as on an archived flag. See
  [Change requests](#change-requests).
- **Tabs:** Settings and [History](#flag-history), kept in `?tab=`. `UTabs` keeps hidden panels mounted
  (`:unmount-on-hide="false"`), so unsaved edits and Test's data survive a look at History; History itself renders only
  while its tab is open. A new flag has no tabs.
- **Scrolling:** the header and the tab bar stay put, and each column scrolls on its own: the form beside Test, and
  History's table.
- **Sections:** Details, Schedule, Rollout, Rules, Everyone else, then an action bar that stays at the bottom of the
  window. A new flag's Details also hold the key, filled from the name until edited, and the type; neither can change
  later.
- **Rollout** gates the whole flag: Everyone, A percentage, or A percentage that ramps up, edited with
  `RolloutField.vue` as on [rollout strategies](#rollout-strategies). A ramp adds Starts, where blank means the time
  of saving, shows the date each step lands on, and says what it serves now and next ("Serving 10% now · 25% from …").
  `flagFormState` and `flagInput` in `app/utils/flags.ts` read and write it, and every save sends it, `null` for
  Everyone.
- **Start from strategy**, in the Rollout section's header, copies one of the project's strategies into the form,
  leaving a ramp's start blank. It shows only to those who can edit and when the project has strategies. Without an
  identifier attribute and no stored rollout, the percentage options are disabled with a link to Attributes.
- **Rules** (`FlagRulesField.vue`) are checked in order, and the first match decides. Each has a rule expression and a
  value, and moves up, down or out. The value input follows the type (`FlagValueInput.vue`): `true` or `false`, text,
  a number, or a JSON object or array, checked before sending.
- **Picker:** the `{}` button in a rule (`RuleInput.vue`) lists the project's [attributes](#attributes), grouped by
  first path segment, then its [segments](#segments) by key and name. It inserts the chosen path, or
  `in segment "<key>"`, at the cursor. It's hidden without `flag:update`.
- **Rule checks:** 400 ms after typing stops, the rules' distinct, non-blank expressions go to Beacon's check route
  (`ruleChecksQuery` in `useAttributes`), and each rule lists its warnings (unknown attribute, wrong type, unexpected
  value, unknown segment) and any syntax error under it (`RuleChecks.vue`). Results are matched to rules by expression,
  so reordering keeps them, and the last results stay while the next check runs. They never block saving.
- Checks run in the browser only: the route is a `POST`, and server-rendered requests carry no CSRF token.
- **Everyone else** serves either the default the service passes in code or a value. A value goes to Beacon as the
  catch-all rule, last with a `null` expression (`flagInput` in `app/utils/flags.ts`), and a stored catch-all opens
  here (`flagFormState`).
- A flag holds at most 50 rules, the catch-all included, so "Add rule" stops at 50, or 49 while Everyone else serves a
  value (`maxFlagRules` in `shared/utils/projects.ts`).
- **Rule ids** stay with their rules: saving sends each stored rule's `id` and none for new ones, then reloads the form
  from Beacon's answer, so the next save keeps the new ids too.
- Rule syntax, a taken key and Beacon's other checks show as toasts, such as `rule 2: invalid rule: ...`. The number
  matches the list, with Everyone else last.
- Starts and Ends use the browser's time zone. A blank start means now, and a date left untouched is sent back as
  Beacon returned it.
- **New flag** starts disabled, with no rules and Everyone else serving the type's default (`true` for a boolean);
  changing the type resets every value. "Create flag" opens the new flag's page.
- **Save changes** and **Discard changes** stay disabled until something changes. Saving sends the `version` the form
  loaded, never a later refetch's. If the flag changed since, a toast says so and the form reloads the latest version.
  Without unsaved changes, the form reloads by itself whenever the flag's `version` changes, such as after a restore.
  `isVersionConflict` in `app/utils/errors.ts` tells this `409` from others by Beacon's message ending in `was changed
  since you read it`.
- Without `flag:update` the fields and switch are disabled and the action bar is hidden.
- **Test** (`FlagTestPanel.vue`) sits beside the form from `xl`. On smaller screens, Test in the header opens it in a
  slideover from the right, which keeps its data and result while closed (`unmount-on-hide` off). It's outside the
  form, so anyone who can open the flag can test it, with `flag:update` or without.
- **Fill from attributes**, beside Data's label, replaces Data with a sample of every attribute the project declares
  (`sampleData` in `app/utils/attributes.ts`): the first allowed value, `""`, `0`, `false` or `[]`. It shows only when
  the project declares attributes.
- It sends the Data field, which must be a JSON object, as `data` (`testFlag` in `useFlags`). It shows what a service
  would get: the matched rule's value, or the service's default and why, naming the rule that would match when the flag
  is off, outside its schedule or outside its rollout.
- For a flag with a rollout, a Rollout panel shows the share served now and the subject's bucket, as Included, Not
  included, or Failed with Beacon's message when the data has no usable identifier.
- Every saved rule is listed in order as Matched, No match, Failed with Beacon's message, or Not reached, since
  evaluation stops at the first match. Labels follow the form's numbering, with Everyone else last (`flagRuleLabel`).
- It tests the saved flag: while the form has unsaved changes it says so, and saving clears the last result. The
  contract is in the server's [Testing a flag](../control-plane-server/README.md#testing-a-flag).

### Flag history

The History tab (`FlagHistory.vue`) is a table of the flag's versions, and a row opens one (`FlagVersionDetail.vue`) in
a slideover. Each create, save and restore is a version; turning the flag on or off isn't. The contract is in the
server's [Version history](../control-plane-server/README.md#version-history).

- **Table:** each row shows the version, Current on the newest, what that save changed, from comparing it with the row
  below (`flagChangeSummary`), the author and the time. The oldest row says Created, or "History starts here" when
  earlier versions were never recorded. More rows load on scroll.
- **Slideover:** open while `?version=` names a version, so a link or a reload opens it again; closing it removes the
  parameter, and so does switching tabs.
- **Detail:** compares the version with the one before it by default, or with the current one through "Compare with".
  `compareFlagSnapshots` in `app/utils/flags.ts` matches rules by `id`, so a rule shows as Changed, Added, Removed or
  "Moved from 3 to 2" (the fewest moves that explain the new order). The rollout and Everyone else compare on their
  own, and a ramp's start compares as an instant, whatever its offset. Each change shows both sides; unchanged fields
  open from "Show N unchanged fields". A version with nothing before it shows in full.
- The detail takes a version and the one before it from the loaded list. Otherwise, as on a deep link, it loads them
  with `cursor=<version + 1>&limit=2` (`flagVersionQuery` in `useFlags`). Versions never change, so it never refetches
  one (`staleTime` is infinite).
- **Restore** sits in the detail's action bar, for `flag:update` and a version other than the current one, and is
  disabled when the version matches the current settings. Without `flag:update` a lock note shows instead. It asks
  first in `ConfirmModal` with a primary button, naming what will change, then sends the current `version`
  (`restoreFlagVersion`). Success refetches the flag and its history and closes the slideover; Settings
  shows the restored flag unless it holds unsaved changes. If the flag changed meanwhile, a toast says so and both
  refetch.

### Compare and promote

`environments/compare.vue` (`/projects/:projectKey/environments/compare`) compares two environments' flags and
promotes the ones picked, all or none. Compare in the Environments and Flags headers opens it, the Flags one with the
viewed environment as From; both show with two or more environments. The contract is in the server's
[Promoting flags](../control-plane-server/README.md#promoting-flags).

- **Toolbar:** From and To list the environments the user can read, To without From. Different | All switches between
  the flags promotion would change and every active flag in From. They live in `?from=`, `?to=` and `?view=all`;
  without them From is the first readable environment and To the next one.
- **Table:** each From flag with its key, a summary of each side (`flagSummary`: rules and the rollout served now),
  and what promoting would change (`promotionSummary`): Creates the flag, the parts that change, or why it can't, such
  as another type or archived in To (`promotionBlocker`). Those rows can't be selected. Pages load on scroll and rows
  are virtualized, like the flags list.
- **Selection:** clicking a row or its checkbox selects it, up to 100 (`maxPromotedFlags` in
  `shared/utils/projects.ts`), with the header box filling up to the limit as on the [flags list](#flags).
  Blocked rows, and unselected ones once the limit is reached, can't be selected (TanStack's `enableRowSelection`).
  It's kept by key and clears when From, To or the view change, and after promoting.
- **Preview** (`FlagPromotionPreview.vue`) sits beside the table from `xl`; below it, Review in the selection bar
  opens it in a slideover. Each selected flag is a row with its name, key and `promotionSummary`, one open at a time:
  the flag ticked last opens and the others collapse, and both places share the open flag (`v-model:open`). Promote
  sits at the bottom of the panel however few flags are open. An open flag lists its changes as
  [History](#flag-history) does, To now beside After promotion (`comparePromotion` in `app/utils/flags.ts`), with
  Tags and Lifetime too. A flag To lacks shows "New in To, off" and its values. A ramp shows the start promotion gives
  it: To's own when it already runs the same ramp, otherwise now. A start that has passed in both keeps To's, as the
  server does (`promotedStart`), so it isn't a change.
- **Promote** sends each flag's key, From version and To version, or `null` for a new one (`promoteFlags` in
  `useFlags`). Success says how many flags were promoted and refetches To's flags, their versions and this comparison.
  A failure, such as a flag that changed since, shows Beacon's message and refreshes the comparison, keeping the
  selection.
- Promote needs `flag:update` in To, and `flag:create` there when a flag is new; otherwise a lock note replaces the
  button. Anyone who can read both environments can compare and preview.

## Change requests

In a protected environment, every flag write, and every edit to a segment its flags use, waits for someone to approve
it. The rules are in the server's [Change requests](../control-plane-server/README.md#change-requests).

- **Protecting.**
  - Owners protect an environment, or remove protection, from its ⋯ menu on Environments, after a confirmation
    (`protectEnvironment` in `useEnvironments`).
  - A protected environment shows a `Protected` badge (`EnvironmentProtectedBadge.vue`) in the Protection column, the
    flags toolbar and the flag page's header.
  - Delete on a protected environment opens its confirmation disabled, saying to turn protection off first.
- **Raising.** Beacon answers a write in a protected environment with `202` and the request, which the Nuxt routes
  pass on like a flag. `isChangeRequest` (`shared/utils/change-requests.ts`) tells the two apart. Every write screen
  then shows "Approval requested" with View request (`changeRequestRaised` in `useChangeRequests`), and leaves the
  screen as it was:
  - switches stay where they were, and a selection clears;
  - the flag form, whose submit button reads Request approval, goes back to the live flag, since the edit is now in
    the request; a create opens the request;
  - Edit tags and the segment modal close;
  - the confirmations for archive, delete and restore, and the promotion preview, say the change waits for approval.
- **One at a time.** Beacon refuses a request for a flag or segment that already has one pending, with a `409` naming
  it: `dark: a change request is already pending (#12)`. The toast adds View request, which opens #12
  (`pendingChangeRequestId` in `app/utils/errors.ts`, read in `notifyFailure`), and the segment modal closes.
- **Waiting.** While its environment is protected, the flag page finds the pending request that touches the flag
  (`pendingChangeRequestsQuery`, matched by `changeRequestTouchesFlag` on the flag's key, as Beacon matches). A notice
  above the tabs offers View request, and every write on the page is locked until the request is approved or closed.
  Test still runs.
- **The page.** `change-requests.vue` is a table of requests, with Pending | Applied | Closed in `?status=`:
  - Rows show a title such as "Turn on `checkout-v2`" (`changeRequestTitle` in `app/utils/change-requests.ts`), the
    environment (`—` for a segment), the author and when; Applied and Closed add who resolved it and when.
  - A row opens the request in a slideover, kept in `?request=`, so a link or a reload opens it again; closing it
    removes the parameter. Switching the status closes it.
  - The detail (`ChangeRequestDetail.vue`) holds the facts, then what changes (`ChangeRequestChanges.vue`): an edit
    against the version it started from, a restore's two versions, a PATCH's fields from `before`, a new flag in full,
    the flags an archive, unarchive or delete names, a promotion's flags with a Compare link, and a segment against
    its current version with Used by.
  - A request that isn't among the loaded rows, such as a deep link or one that just left the Pending view, loads on
    its own (`changeRequestQuery`).
  - The top bar's refresh button reloads it (`refreshKey` is `['change-requests']`).
- **Resolving.**
  - Approve and apply applies at once, since the detail is the review. Close request asks first.
  - A failed approval, such as a target that changed since, shows Beacon's message and leaves the request Pending.
  - Approve shows with `change_request:approve` on the request's environment, or on every protected environment for a
    segment request (`segment:manage` when none is protected).
  - An author who isn't an owner sees "You can't approve your own request" instead; anyone else without the right
    sees who can approve.
  - Close shows for the author and for anyone who may approve.

## Attributes

`/projects/:projectKey/attributes` lists the attributes the project's services send, by path, with each type,
identifier mark, allowed values and description. Paths, types and limits follow the server's
[Context attributes](../control-plane-server/README.md#context-attributes).

- Allowed values show two badges and a `+N` for the rest (`BadgeSummary.vue`). **Clicking a row** opens
  `AttributeDetailsModal.vue` with every field and what uses the attribute:
  - **Used by flags** (`FlagUsage.vue`) lists the flags whose rules use it, directly or through a segment, each linking
    to its page. It covers only the environments the user can read, and says so.
  - **Used by segments** (`AttributeSegments.vue`) lists the segments whose expressions use it, each linking to
    `/segments?segment=<key>`, which opens that segment.
- **New attribute** and **Edit** (`AttributeModal.vue`) take a type, allowed values (strings and string lists only)
  with `UInputTags`, which stops at 250 (`maxAllowedValues`), an identifier mark (strings and numbers only) and a
  description; the path is set on create only.
  Changing the type clears what it can't have. Validation mirrors the server's path pattern, reserved words and limits.
- Editing sends the `version` it read. If the attribute changed since, a toast says so, the modal closes and the list
  refetches. A taken or overlapping path shows Beacon's `409` as a toast and keeps the modal open.
- **Import** (`AttributeImportModal.vue`) takes a JSON object and shows what Beacon added, with types, and what it
  skipped, with Beacon's reason, until "Done".
- **Delete** opens `AttributeDeleteModal.vue`, which lists the flags and segments using the attribute before
  confirming. Their rules keep working, and their checks warn about it afterwards.
- Without `attribute:manage` the page is read-only: no Import, New attribute or ⋯ menu, and details have no Edit.

## Segments

`/projects/:projectKey/segments` lists the project's segments, the audiences that flag rules in any environment refer to
with `in segment "<key>"`, with each name, key, description and last change. The rules are in the server's
[Segments](../control-plane-server/README.md#segments).

- **Clicking a row**, or Edit in its ⋯ menu, opens `SegmentModal.vue`.
  - It holds the name, the key, the rule (`RuleInput.vue`, attributes only, since segments can't nest) with its checks
    as on the [flag page](#flag-page), a description, and **Used by** (`FlagUsage.vue`): the flags whose rules use the
    segment, in the environments the user can read.
  - Without `segment:manage` it's read-only with a lock note.
- **The open segment lives in `?segment=<key>`.**
  - A row click sets it with `router.replace`, and a watcher on the query and the list opens the modal once the page
    has mounted, so a link or a reload opens it too.
  - Closing clears it. Following a Used by link leaves it, so clearing doesn't cancel the navigation.
  - An unknown key opens nothing.
- **New segment** takes a name, a key filled from the name until edited (`slugFromText` in `app/utils/flags.ts`, as
  for flag tags, so "Beta riders" becomes `beta-riders`), the rule and a description. The key can't change later.
- Editing sends the `version` it read. If the segment changed since, a toast says so, the modal closes and the list
  refetches. A taken key, or a rule that refers to another segment, shows Beacon's message as a toast and keeps the
  modal open.
- **Delete** opens `SegmentDeleteModal.vue`, which lists the flags using the segment.
  - Delete stays disabled while the list loads, and while it lists any flag, when it also says to remove the segment
    from their rules first.
  - A flag in an environment the user can't read isn't listed, so Beacon's `409` shows as a toast.
- With no segments, the empty state offers New segment, or says who can add one.

## Rollout strategies

`/projects/:projectKey/rollout-strategies` lists the project's rollout strategies, the percentages and ramps a flag's
[Rollout](#flag-page) can start from, with each type, the attribute it splits by, what it serves (`rolloutSummary` in
`app/utils/rollouts.ts`) and its description. The rules are in the server's
[Rollout strategies](../control-plane-server/README.md#rollout-strategies).

- **New strategy** and **Edit** (`RolloutStrategyModal.vue`) take a name, a description, Percentage or Gradual, and the
  rollout itself in `RolloutField.vue`, which the flag page shares. Clicking a row opens the same modal, disabled with
  a lock note for those without `rollout_strategy:manage`.
- **Split by** lists the project's identifier attributes. A stored attribute that isn't one any more stays listed,
  marked "not an identifier".
- **Gradual** steps are offsets in minutes, hours or days, each shown in the largest unit that fits. "Add step" adds
  one a day after the last at 100% and stops at 20 steps or once a step serves 100%. Validation mirrors the server's
  limits, including steps that must rise in both time and percentage.
- Editing sends the `version` it read. If the strategy changed since, a toast says so, the modal closes and the list
  refetches. A taken name shows Beacon's `409` as a toast and keeps the modal open.
- **Delete** asks for confirmation. Flags that copied the strategy keep their rollouts.
- With no strategies, the empty state offers New strategy, or, while the project has no identifier attribute, a link
  to Attributes.

## Members

`/projects/:projectKey/members` is **Members & invitations**: the project's members and its pending
[invitations](#invitations), in two tabs, `members` and `invitations`, kept in `?tab=` like [Access](#access). Both
lists load with the page, because "Invite member" in the header hides on an empty Invitations tab, where the empty
state offers it instead.

The Members tab lists the project's members, with a chip on the user's own avatar. Each row shows:

- The member's roles, as badges.
- Their inline policy, one badge per statement, such as "flag:* · Production" (Allow in green, Deny in red), Deny
  first.
- When they joined.

Roles and statements show two badges and a `+N` for the rest (`BadgeSummary.vue`), so rows stay one line. **Clicking a
row** opens `MemberDetailsModal.vue` with every role, the join date and each statement of the inline policy. For
owners it also holds Change roles and Add or Edit inline policy, which close it and open those forms.

The ⋯ menu holds what the user may do:

- **Change roles** (owners) checks any of the project's roles, built-in and custom, from `GET .../roles`. At least one
  is required and at most 10 (`maxMemberRoles`), past which the other boxes disable, and it saves only when the set
  changed.
- **Add inline policy** or **Edit inline policy** (owners) edits the member's policy with the statement builder (see
  [Access](#access)). The policy keeps at least one statement. For an owner, the modal notes that owners ignore Deny.
- **Remove inline policy** (owners) asks for confirmation.
- Changing roles, saving an inline policy and removing one send the member's `version`. If the member changed since, a
  toast says so, any open modal closes and the list refetches.
- **Remove** asks for confirmation. Only an owner can remove another owner.
- **Leave project**, on the user's own row, is there for every member. It asks for confirmation, sends
  `DELETE .../members/me` and goes to `/dashboard`.
- Role and policy changes also refetch `['projects', 'access']`, since the member may be the user.
- A project keeps at least one owner. Removing, leaving or dropping `OWNER` as the last owner shows Beacon's `409`
  message as a toast; the page doesn't hide these, since it sees only the members loaded so far. The rules are in the
  server's [Members](../control-plane-server/README.md#members).

## Invitations

People with `member:invite` manage invitations on the Invitations tab of [Members & invitations](#members):

- **Invite member** posts an email and a `role_id`. Beacon emails a link to `/accept-invitation?token=...` that works
  for 7 days. If the email fails, the invitation is still saved and the inviter sees an error toast.
- The role picker lists the roles the user may invite with (`GET .../invitations/roles`), with their descriptions:
  every role for an owner, otherwise those granting no more than the user holds (server's
  [Invitations](../control-plane-server/README.md#invitations)). It starts on Viewer when that's listed.
- With no role to invite with, the picker says so and the invitation can't be sent.
- **Pending invitations** are listed, expired ones marked "Expired" until revoked or resent.
- **Resend** opens the same form with the email filled in and the role editable, starting on the invitation's role if
  the picker lists it, else Viewer. It replaces the earlier invitation and emails a new link. Non-owners can't resend an
  Owner invitation.
- **Revoke** asks for confirmation; the emailed link then stops working.

Without `member:invite`, the page skips the invitations request, and the Invitations tab says the user can't see
invitations.

The invitee opens `/accept-invitation`, which needs a signed-in user. A signed-out invitee goes to `/login` and comes
back through the `redirect` cookie; someone without an account signs up with the invited email first. The page posts
the token, and on success shows "You joined {project}" and opens the project. It also refetches `['organizations']`,
since accepting adds the invitee to the project's organization. Otherwise:

| Answer                 | Shown                                                                                                |
|------------------------|------------------------------------------------------------------------------------------------------|
| No token               | "This invitation link is incomplete"                                                                 |
| `403`                  | "This invitation is for another email address", with "Switch account" (signs out, then returns here) |
| `404`                  | "This invitation is no longer valid": expired, revoked or already used                               |
| `409` already a member | "You're already a member of this project" (`isAlreadyMember` in `app/utils/errors.ts`)               |
| Anything else          | The server's message, with "Try again", such as a `409` from a lock that timed out                   |

## Access

`/projects/:projectKey/access` shows the project's roles and policies in two tabs, `roles` and `policies`. Both load
with the page, unlike the account modal's sections, because the Policies tab names the roles that hold each policy.

- **Roles** lists each role with its description and policies.
- **Policies** lists each policy with its description and the roles that hold it ("Used by").
- Policies and Used by show two badges and a `+N` for the rest (`BadgeSummary.vue`). **Clicking a row** opens the
  edit form for an owner's custom role or policy, and a read-only view otherwise: a role's policies, or a policy's
  roles and statements.
- Built-in roles and policies are marked "Built-in" and are read-only. They also mean neither list is ever empty, so
  there's no empty state.
- Owners get "New role" or "New policy" beside the open tab's heading, and Edit and Delete on custom ones. Other
  policies have View, which shows the statements read-only. Non-owners see that only owners can change them.
- **Role form** (`RoleModal.vue`): name, description, and up to 10 of the project's policies (`maxRolePolicies`), past
  which the other boxes disable. Saving an edit sends the `version` it read, and a role changed since is handled as for
  policies.
- **Policy form** (`PolicyModal.vue`): name, description and statements, with every role that uses it. Saving sends
  the `version` it read. If the policy changed since, a toast says so and the modal closes. A taken name keeps the
  modal open.
- Deleting asks for confirmation. A role that a member or pending invitation uses can't be deleted, and Beacon's `409`
  shows as a toast. Deleting a policy removes it from every role.
- The rules are in the server's [Roles](../control-plane-server/README.md#roles) and
  [Policies](../control-plane-server/README.md#policies).

### Statement builder

`app/components/policy/PolicyStatementsField.vue` edits a document's statements, for policies and inline policies:

- Each statement is a panel with an Allow or Deny toggle, an actions menu, a resources menu and a remove button. A
  document keeps 1 to 20 statements (`maxPolicyStatements`), and a statement up to 20 actions and 20 resources
  (`maxStatementEntries`): at 20 the menu's other options disable and typing adds no resource.
- Actions come from `GET /actions`, grouped by resource, with `*` first and `<group>:*`, such as `flag:*`, at the top
  of each group.
- Resources offer "Whole project" (`project/*`), "Every environment" (`project/*/environment/*`) and each environment.
  Typing a pattern, such as `project/*/environment/prod-*`, offers to add it. Stored patterns outside the list still
  show and can be removed.
- Validation mirrors the server's action and resource patterns and limits. Beacon checks the rest, such as a project
  action on an environment, and its `400` message shows as a toast. The format is in the server's
  [Policy documents](../control-plane-server/README.md#policy-documents).
- Forms copy the statements (`copyStatements`) before editing, so cancelling leaves the cached data untouched.
- `disabled` shows the statements as badges, for View.

## API keys

`/projects/:projectKey/api-keys` lists the project's keys with their prefix, actions, creator, last use and expiry,
expired ones marked "Expired". Scopes and secrets follow the server's
[API keys](../control-plane-server/README.md#api-keys) rules.

- The Actions column shows two actions and a `+N` for the rest (`BadgeSummary.vue`). **Clicking a row** opens
  `ApiKeyDetailsModal.vue` with the key's prefix, creator, last use, expiry and every action grouped by resource.
- **New API key** (`app/components/api-key/ApiKeyModal.vue`) takes a name, an expiry (30 days, 90 days, 1 year or
  none) and at least one action from `GET /actions`, grouped by resource.
- After creating, the modal shows the secret once with a copy button, and how to send it
  (`Authorization: Bearer <key>`; see [API key authentication](../control-plane-server/README.md#api-key-authentication)).
  Only "Done" closes it, not Escape or a click outside, so the secret isn't lost by accident.
- **Revoke** asks for confirmation. Keys have no edit action.

For anyone but an owner, the page skips the API keys request and says only owners can manage them.

### Personal API keys

The account modal's **API keys** section (`app/components/user/UserApiKeys.vue`) is available to every signed-in
user. It lists only their own keys in a table of name, prefix, last use ("Never" until then) and expiry, and marks
expired keys. A failed list request shows a retry action inside the section, leaving the rest of the modal usable.

- A personal key acts as the user, with their current permissions, everywhere except the
  [session-only routes](../control-plane-server/README.md#api-key-authentication).
- **New API key** (`app/components/user/UserApiKeyModal.vue`) takes a name and an expiry (30 days, 90 days, 1 year or
  none). There is no permission picker, since the key uses the user's current permissions.
- The secret is shown once with a copy button and how to send it; only **Done** closes the secret display. It isn't
  stored in the query cache or session.
- **Revoke** asks for confirmation and removes the key from the list. Keys have no edit action.

### Connected apps

The account modal's **Connected apps** section (`app/components/user/UserOAuthGrants.vue`) lists the AI apps the user
approved on the [consent page](#connecting-ai-apps), from `GET /api/me/oauth-grants`. Each grant acts as the user, with
their current access, through MCP only; the rules are in the server's [OAuth](../control-plane-server/README.md#oauth).

- **Server URL.** It shows the MCP server URL to add as a custom connector, with a copy button.
  - `/api/mcp-server` reads it from Beacon's `/.well-known/oauth-protected-resource/mcp` (`resource`), so it always
    matches `api.public_url`, with no client config.
  - It's hidden if that read fails.
- **Rows.** A table of the app's name, the host it returns to, when it connected and its last use ("Never" until
  then). A failed list request shows a retry action inside the section.
- **Disconnect** asks for confirmation, then revokes the grant: the app's tokens stop at once, and it has to connect
  again.

## Audit log

A project and an organization each have an **Audit log** section listing who changed what, newest first, from
Beacon's [audit log](../control-plane-server/README.md#audit-log) routes. Both render `AuditLogSection.vue` in
`app/components/audit/`: an untitled section with the table and its `ListMore`.

- Each row shows when, who (name, email and picture), and the change as a sentence, such as "Turned on
  `new-checkout`" or "Changed Ravi's roles". A change made with a project API key adds "via" and the key's name, in a
  mono badge, after its creator. A change made by an MCP tool adds "via MCP" and the connected app's or key's name
  instead, in a mono badge capped in width, because an app chooses its own name. The project's log adds an Environment
  column for flag events, hidden on small screens.
- `auditChange` in `app/utils/audit.ts` maps each event type to its sentence, with the target's name set in
  `font-mono` for flag keys, attribute paths, segment keys and change request targets other than a count such as
  "2 flags". An unknown type shows as a mono badge before the target's name.
- The target's name is the one it had when the change was made, so a renamed target shows its old name on older rows.
- Rows have no click or ⋯ menu: the row is the whole event. Older changes load as the table scrolls (`ListMore`), and
  the rows are virtualized, like the flags list.
- The top bar's [refresh button](#app-shell) reloads the log: both pages set `refreshKey` to `['audit-log']`, the
  prefix of both logs' keys, and new changes show at the top.
- The project's log needs `project_audit_log:read`, which owners have and a policy can grant. The organization's is for
  owners and admins. Anyone else sees an empty state saying who can.

## Design system

The look and feel of the signed-in app, the auth pages and modals is the
[`design-system` skill](../.claude/skills/design-system/SKILL.md): surfaces and palette, type scale, spacing, page
anatomy, sections, tables, badges, buttons, forms, empty states and copy. Its tokens are in `app/assets/css/main.css`,
its Nuxt UI defaults in `app/app.config.ts` and its building blocks, such as `PanelSection` and `CopyableKey`, in
`app/components/`. Follow it for every UI change and update it in the same change. The landing page keeps its own
look and Nuxt UI's defaults.

Shared components sit at the root of `app/components/`. The rest live in one folder per module (`flag/`,
`attribute/`, `organization/`, `app/` for the app shell, ...). Their file names start with the folder name, so Nuxt
keeps the full name and `flag/FlagForm.vue` is still `<FlagForm>`. The landing page's `landing/` uses short file names
instead, so `landing/Hero.vue` is `<LandingHero>`.

### Shared pieces

| File                                              | Use                                                                                 |
|---------------------------------------------------|-------------------------------------------------------------------------------------|
| `app/components/app/AppSearch.vue`                | The search palette                                                                  |
| `app/components/auth/AuthTurnstile.vue`           | Turnstile check for signed-out forms; `v-model` is the token, `reset()` renews it   |
| `app/components/account/AccountModal.vue`         | The [account modal](#account-modal): Profile, API keys, Connected apps and Security |
| `app/composables/useAccountModal.ts`              | `section`, `open` and `close` for the account modal, kept in `?account=`            |
| `app/composables/useSettingsModal.ts`             | `target`, `open` and `close` for the settings modals, kept in `?settings=`          |
| `app/composables/useCreateProject.ts`             | Opens "New project" in an organization, then the new project                        |
| `app/composables/useCreateOrganization.ts`        | Opens "New organization", then the new organization                                 |
| `app/composables/useNotify.ts`                    | `notifySuccess`, `notifyError`, `notifyFailure`; identical errors share one toast   |
| `app/composables/useChangeRequests.ts`            | `changeRequestRaised`: "Approval requested" with a link, and refetches the requests |
| `app/utils/navigation.ts`                         | `projectSectionGroups`, `projectSections`, `organizationSections`                   |
| `app/utils/organizations.ts`                      | `organizationCan`, role labels, form items and `lastOrganization`                   |
| `app/utils/keys.ts`                               | Query keys                                                                          |
| `app/utils/expiry.ts`                             | `expiryItems` and `expiresIn` for key expiry pickers; `isExpired` for badges        |
| `app/utils/actions.ts`                            | `groupActions`, sections by resource; labels in `actionGroupLabels`                 |
| `app/utils/policies.ts`                           | `allows`, `resourceLabel`, and `newStatement` and `copyStatements` for forms        |
| `app/utils/flags.ts`                              | `flagTypeItems`, `flagTypeLabel`, `flagSchedule`; value, key, form and test helpers |
| `app/utils/attributes.ts`                         | Attribute type items and labels, what each type allows, `sampleData`                |
| `app/utils/rollouts.ts`                           | Rollout labels, form state and input, step offsets, the share served now            |
| `app/utils/change-requests.ts`                    | Request titles, status items, which flags a request touches, request comparisons    |
| `app/components/rollout/RolloutField.vue`         | The rollout editor: split by, percentage or steps, and a ramp's start               |
| `app/components/rule/RuleInput.vue`               | A rule's textarea with the `{}` picker; pass `segments` to list them too            |
| `app/components/rule/RuleChecks.vue`              | An expression's syntax error and warnings from a rule check                         |
| `app/components/flag/FlagUsage.vue`               | The flags an infinite query lists, linking to each; for Used by                     |
| `app/components/policy/PolicyStatementsField.vue` | The [statement builder](#statement-builder)                                         |
| `shared/utils/projects.ts`                        | `roleLabel`, the Title Case label of a built-in role                                |
