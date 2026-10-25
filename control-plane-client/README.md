# Control plane client

The Beacon web app, built on [Nuxt](https://nuxt.com/) and [Nuxt UI](https://ui.nuxt.com/): a landing page, sign-up,
login and password reset, and a signed-in app for projects, environments, members, invitations, API keys and the
user's account.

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
| `NUXT_SESSION_PASSWORD`           | At least 32 characters; encrypts the session cookie. `pnpm dev` generates one |
| `NUXT_BEACON_API_URL`             | Beacon server URL. Defaults to `http://localhost:8080`                        |
| `NUXT_OAUTH_GOOGLE_CLIENT_ID`     | Google OAuth client ID, for Google sign-in                                    |
| `NUXT_OAUTH_GOOGLE_CLIENT_SECRET` | Google OAuth client secret, for Google sign-in                                |

To enable Google sign-in:

1. In the Google Cloud console, create a "Web application" OAuth client with the redirect URI
   `http://localhost:3000/auth/google`.
2. Put its ID and secret in the two `NUXT_OAUTH_GOOGLE_*` variables.
3. Set the server's `api.oauth.google.client_id` to the same ID. The server rejects ID tokens issued for any other
   client.

`script-src-attr` in `nuxt.config.ts` allows one inline handler by hash: the `onerror` that `NuxtImg` renders for
`UAvatar`. If an `@nuxt/image` update changes it, recompute the hash:

```sh
printf "%s" "this.setAttribute('data-error', 1)" | openssl dgst -sha256 -binary | base64
```

## How the app talks to Beacon

The browser only calls the Nuxt server (`server/api/`), and the Nuxt server calls Beacon through
`server/utils/beacon.ts`:

- `beaconFetch` adds `X-API-Version` and forwards the browser's IP in `X-Forwarded-For` (the incoming header, then the
  socket address), which Beacon uses for its per-IP rate limits. An unreachable Beacon becomes a `502`.
- `beaconSessionFetch` adds the session's access token. On a `401` it refreshes the token pair and retries once. If the
  refresh is rejected it clears the session and answers `401`; if Beacon is unreachable the session is kept.
- Every `/api/**` response is sent with `Cache-Control: no-store` (`routeRules` in `nuxt.config.ts`), so API key
  secrets and other per-session data aren't cached.

Sessions use [nuxt-auth-utils](https://nuxt.com/modules/auth-utils):

- The access and refresh tokens live in the server-only part of an encrypted, HTTP-only cookie, so browser code never
  sees them. The cookie lasts 48 hours, like the refresh token.
- The user isn't stored in the cookie. Every session read calls `GET /me` (`server/plugins/session.ts`), so the app
  always shows the current name, email and image.
- Signing out only clears the cookie. Beacon's tokens are stateless and stay valid until they expire; "Sign out
  everywhere" on `/account?tab=sessions` ends them all.

## Authentication

| Page                             | Nuxt route                  | Beacon route            | Result                                           |
|----------------------------------|-----------------------------|-------------------------|--------------------------------------------------|
| `/signup`                        | `/api/auth/sign-up`         | `POST /sign-up`         | Beacon emails a verification link; not signed in |
| `/verify-email?token=`           | `/api/auth/verify-email`    | `POST /verify-email`    | Goes to `/login`                                 |
| `/login`                         | `/api/auth/sign-in`         | `POST /sign-in`         | Signed in. `403` until the email is verified     |
| `/login` → Google                | `/auth/google`              | `POST /sign-in/google`  | Signed in                                        |
| `/forgot-password`               | `/api/auth/forgot-password` | `POST /forgot-password` | Beacon emails a reset link                       |
| `/reset-password?token=`         | `/api/auth/reset-password`  | `POST /reset-password`  | Goes to `/login`; other sessions end             |
| `/account` → Password            | `/api/auth/change-password` | `POST /change-password` | Saves the new token pair; other sessions end     |
| `/account` → Sign out everywhere | `/api/auth/sign-out-all`    | `POST /sign-out-all`    | Clears the session and goes to `/login`          |

- `/verify-email` and `/reset-password` first check that the token looks like an unexpired JWT of the right
  `token_type` (`isWellFormedToken` in `shared/utils/jwt.ts`). If not, they show an error without calling Beacon. They
  can't check the signature, so Beacon still does.
- Beacon's errors, such as `invalid email or password` or a `429` from its
  [sign-in protection](../control-plane-server/README.md#sign-in-protection), show as toasts.

### Route guard

`app/middleware/auth.global.ts` guards every page:

- Pages need a signed-in user by default. `auth: false` opens a page to everyone; `auth: { unauthenticatedOnly: true }`
  (login, sign-up, forgot password) sends a signed-in user to `/dashboard`.
- A signed-out visitor goes to `/login`, and the page they asked for is kept in a `redirect` cookie for an hour. The
  first page opened after signing in, with a password or Google, goes there instead.
- If the session hasn't been read yet, as on the prerendered `/` right after hydration, the guard reads it before
  deciding, so a quick click into the app doesn't send a signed-in user to `/login`.

### Keeping the session current

- **Expired access token during SSR.** nuxt-auth-utils reads the session through an internal request whose
  `Set-Cookie` never reaches the browser, so a token refreshed there would be lost. `server/middleware/session.ts`
  refreshes it on the page request instead (HTML requests with a session cookie only), sends the new cookie with the
  page, and copies it into the request's `cookie` header so the internal read uses it.
- **Session read.** During SSR the server reads `/api/_auth/session` and the browser reuses the result while hydrating.
  On the prerendered `/`, the browser fetches it once after hydration.
- **Session ended in an open tab**, for example by "Sign out everywhere" or a password change elsewhere.
  `app/plugins/session.client.ts` re-reads the session when a query or mutation fails with `401`. If the session has
  ended, it clears every query, shows the server's message, closes modals and reloads the route, so the guard sends the
  user to `/login` and back afterwards. Only one check runs at a time, so a burst of failures gives one toast. A `401`
  that isn't about the session, such as an expired reset link opened while signed in, leaves the user signed in.

## App shell

Every signed-in page uses `app/layouts/dashboard.vue`, a Nuxt UI dashboard with a sidebar:

- **Logo** links to `/dashboard`, the projects list.
- **Project switcher** lists the user's projects with their role in the current one. Switching keeps the current
  section.
- **Search** (`app/components/AppSearch.vue`) lists the current project's sections and environments, every project, a
  few actions and a theme switcher.
- **Project sections** (Overview, Environments, Members, API keys, Settings) appear inside a project. They come from
  `projectSections` in `app/utils/navigation.ts`, which also feeds the breadcrumb, search and shortcuts.
- **Footer** has All projects, Account, the user menu with "Sign out", and the theme and collapse buttons.

The sidebar collapses to an icon rail, remembered in the `dashboard-sidebar-main` cookie so SSR renders the same width.
Below `lg` it becomes a slideover opened from the navbar.

| Shortcut                    | Does                                                                |
|-----------------------------|---------------------------------------------------------------------|
| Ctrl K / ⌘K                 | Open search                                                         |
| `[`                         | Collapse or expand the sidebar                                      |
| `g` `p`                     | All projects                                                        |
| `g` `a`                     | Account                                                             |
| `g` `o`, `e`, `m`, `k`, `s` | The project's Overview, Environments, Members, API keys or Settings |

Shortcuts don't fire while typing in a field.

### Adding a project section

1. Add an entry to `projectSections` in `app/utils/navigation.ts` with a label, icon, path and `g` shortcut.
2. Add the page under `app/pages/projects/[projectKey]/`. It receives `project` as a prop and starts with a
   `UPageHeader`.

The sidebar, breadcrumb, search and shortcuts pick it up from the array.

## Data

Data goes through [Pinia Colada](https://pinia-colada.esm.dev/):

- **Composables are services.** Each one in `app/composables/` owns its URLs, calls them with `useRequestFetch` (so SSR
  requests carry the session cookie) and returns query options such as `environmentsQuery(projectKey)`: a key and a
  fetch function.
- **Pages read with `useQuery`**, for example `useQuery(environmentsQuery(projectKey))`. Components asking for the same
  key share one entry and one request. `useProjectAccess()` is the only composable that wraps a query itself.
- **Writes are `useMutation`, where the write starts.** `onSuccess` shows the toast, awaits
  `useQueryCache().invalidateQueries({ key })` for the changed keys, then closes the modal or navigates. `onError` shows
  the server's message through `useNotify`. Buttons show `isLoading`.

| Key                      | Loaded by                                       | Holds                                                    |
|--------------------------|-------------------------------------------------|----------------------------------------------------------|
| `['projects']`           | `app/layouts/dashboard.vue`                     | The user's projects                                      |
| `['projects', 'access']` | `app/layouts/dashboard.vue`                     | Their role and permissions on each project               |
| `['environments', :key]` | `app/pages/projects/[projectKey].vue`           | The project's environments                               |
| `['members', :key]`      | `app/pages/projects/[projectKey]/members.vue`   | The project's members, their overrides and environments  |
| `['invitations', :key]`  | `app/pages/projects/[projectKey]/members.vue`   | Pending invitations, fetched only with `member:invite`   |
| `['api-keys', :key]`     | `app/pages/projects/[projectKey]/api-keys.vue`  | The project's API keys, fetched only with `api_key:read` |
| `['user-api-keys']`      | `app/components/UserApiKeys.vue` on `/account`  | The signed-in user's personal API keys                   |
| `['permissions']`        | `MemberPermissionsModal.vue`, `ApiKeyModal.vue` | Every permission, for overrides and API key scopes       |

Keys live in `app/utils/keys.ts`. A key matches every key that starts with it, so invalidating `['projects']` also
refetches the access.

### Rules

- **No cache between visits.** `colada.options.ts` sets `gcTime: 0`: a query keeps data only while a mounted component
  uses it, and each page visit waits for fresh data. Queries on screen refetch after writes, on window focus or
  reconnect, and when another component mounts with them more than 5 seconds after they loaded.
- **Queries count as used from `refresh()`.** Pinia Colada normally counts a component as using a query once it mounts,
  so with `gcTime: 0` a page awaiting several queries would drop the first to answer. The plugin in `colada.options.ts`
  tracks the component from the moment its setup calls `refresh()`.
- **SSR errors stay in the query.** `ssrCatchError` keeps a server-side failure in the query's state so the page
  decides what to show; `app/plugins/fetch-error.ts` carries fetch errors to the browser in the payload as `NuxtError`s.
- **The layout loads the project list**, because it renders the switcher and Vue renders the layout before the page's
  setup finishes. On client navigation from another layout (such as `/login`), the page's setup runs first, so pages
  that read the projects or access wait while they're pending.
- **`pages/projects/[projectKey].vue` is the parent of every project section.** It finds the project in the list
  (`404` if missing, `403` without `project:read`), loads its environments, renders the navbar and breadcrumb, and
  passes `project` to the section, which renders only its content.
- **Order around project changes.** After creating a project or accepting an invitation, wait for `['projects']` to
  refetch, then open the project. After deleting or leaving one, go to `/dashboard` first and invalidate after, so the
  project page never renders without its project.
- **Signing out clears every query**, so the next user on the tab never sees the last user's data.

### Errors

- A query that fails while its page loads is a fatal error. A failed refetch of data already on screen keeps the data.
- If the project list or access fails with nothing to show, the layout shows "Couldn't load your projects" with "Try
  again" and keeps the response status.
- Other fatal errors render `app/error.vue`. Signed in, it shows inside the app shell with "Try again" (except on a
  `404`) and "Back to projects". Signed out, it's a plain error page.

## Project access

The app shows only the actions the user can take. `useProjectAccess()` in `app/composables/useProjects.ts` reads
`['projects', 'access']` (Beacon's `GET /projects/access`) and exposes `can(project.id, permission, environment.id?)`
and `role(project.id)`. Access is keyed by the numeric `project.id`; URLs and API calls use `project.key`.

| Action                                    | Permission                                                        |
|-------------------------------------------|-------------------------------------------------------------------|
| Open a project and see its members        | `project:read`                                                    |
| Edit the name and description in Settings | `project:update`                                                  |
| The Settings danger zone                  | `project:delete`                                                  |
| See and manage invitations                | `member:invite`                                                   |
| Change role and Edit permissions          | `member:update`                                                   |
| Remove a member, or leave the project     | `member:remove`                                                   |
| "New environment"                         | `environment:create`                                              |
| Edit and Delete on an environment         | `environment:update` and `environment:delete` in that environment |
| See the API keys                          | `api_key:read`                                                    |
| "New API key"                             | `api_key:create`                                                  |
| Revoke an API key                         | `api_key:revoke`                                                  |

- A missing permission removes the action, except in Settings, where the form stays visible but disabled with a note.
  A table with no actions left hides its actions column, and a row with none has no ⋮ menu.
- Access is refetched whenever `['projects']` is invalidated and on window focus, so a role changed by someone else
  shows up when the user returns to the tab.
- With an environment id, `can` reads that environment's entry in `environments`, which holds only environment
  permissions, and falls back to the project's permissions when there is none. Pass it only for `environment:update`
  and `environment:delete`. The scope rules are in the server's
  [Authorization](../control-plane-server/README.md#authorization).
- It only hides controls; Beacon still decides every request.

## Members

`/projects/:projectKey/members` lists the project's members, with a chip on the user's own avatar. Each row shows the
role, the member's permission overrides (Allow in green, Deny in red) and when they joined:

- Environment roles follow the project role as outline badges, such as "Production: Viewer".
- Overrides on an environment are prefixed with its name, such as "Production · environment:delete". Project and
  environment overrides share one list, Deny first, showing three with "+N more" to expand the row.

The ⋮ menu holds what the user's permissions allow:

- **Change role** picks a project role from `roleDetails`. When the project has environments, each one also gets
  Project role, Editor or Viewer; an environment role replaces the project role there. Saving sends the project role
  first, so a rejected owner change saves nothing, then sets or removes each changed environment role.
- **Edit permissions** sets each permission from `GET /permissions` to Role, Allow or Deny with a segmented radio
  group. Permissions are grouped by resource (`groupPermissions`), and a filter matches the group or name; Enter in
  the filter doesn't submit. For an owner, the modal notes that owners ignore Deny.
- A scope picker next to the filter switches between the project and each environment. An environment lists only the
  permissions whose `subject_type` is `ENVIRONMENT` and notes that project overrides apply there too. Choices are kept
  per scope until saved.
- Saving posts the changed Allow and Deny entries of each scope, then deletes the ones set back to Role. Every request
  is idempotent, so saving again after a failure is safe.
- **Remove** asks for confirmation. On the user's own row it's "Leave project", which goes to `/dashboard`.
- Role and permission changes also refetch `['projects', 'access']`, since the member may be the user.
- A project keeps at least one owner, so the last owner's row has no Remove or "Leave project", and demoting them
  shows Beacon's `409` message as a toast. The rules are in the server's
  [Members](../control-plane-server/README.md#members).

## Invitations

People with `member:invite` manage invitations on `/projects/:projectKey/members`:

- **Invite member** posts an email and role. Beacon emails a link to `/accept-invitation?token=...` that works for 7
  days. If the email fails, the invitation is still saved and the inviter sees an error toast. The role picker shows
  descriptions from `roleDetails` in `shared/utils/projects.ts`.
- **Pending invitations** are listed, expired ones marked "Expired" until revoked or resent.
- **Resend** opens the same form with the email filled in and the role editable. It replaces the earlier invitation and
  emails a new link.
- **Revoke** asks for confirmation; the emailed link then stops working.

Without `member:invite`, the page skips the invitations request and says the user can't invite people.

The invitee opens `/accept-invitation`, which needs a signed-in user. A signed-out invitee goes to `/login` and comes
back through the `redirect` cookie; someone without an account signs up with the invited email first. The page posts
the token, and on success shows "You joined {project}" and opens the project. Otherwise:

| Answer        | Shown                                                                                                |
|---------------|------------------------------------------------------------------------------------------------------|
| No token      | "This invitation link is incomplete"                                                                 |
| `403`         | "This invitation is for another email address", with "Switch account" (signs out, then returns here) |
| `404`         | "This invitation is no longer valid": expired, revoked or already used                               |
| `409`         | "You're already a member of this project"                                                            |
| Anything else | The server's message, with "Try again"                                                               |

## API keys

`/projects/:projectKey/api-keys` lists the project's keys with their prefix, permissions, creator, last use and expiry,
expired ones marked "Expired". Scopes and secrets follow the server's
[API keys](../control-plane-server/README.md#api-keys) rules.

- **New API key** (`app/components/ApiKeyModal.vue`) takes a name, an expiry (30 days, 90 days, 1 year or none) and at
  least one permission. It lists only the permissions the user has on the project, grouped by resource.
- After creating, the modal shows the secret once with a copy button. Only "Done" closes it, not Escape or a click
  outside, so the secret isn't lost by accident.
- **Revoke** asks for confirmation. Keys have no edit action.

Without `api_key:read`, the page skips the API keys request and says the user can't see the keys.

### Personal API keys

The Account page's **API keys** tab (`app/components/UserApiKeys.vue`) is available to every signed-in user. It lists
only their own keys, with the prefix, creation date and expiry, and marks expired keys. A failed list request shows a
retry action inside the tab, leaving the rest of Account usable.

- **New API key** (`app/components/UserApiKeyModal.vue`) takes a name and an expiry (30 days, 90 days, 1 year or none).
  There is no permission picker: personal keys are intended to use the user's current permissions.
- The secret is shown once with a copy button; only **Done** closes the secret display. It isn't stored in the query
  cache or session.
- **Revoke** asks for confirmation and removes the key from the list. Keys have no edit action.
- The section and creation modal state that key authentication isn't available yet. These keys cannot be used for API
  requests. See the server's [personal API keys](../control-plane-server/README.md#personal-api-keys) contract.

## Design system

The signed-in app uses the landing page's visual language: square panels with hairline borders, round accents, Geist
Mono for machine values, and amber as a signal rather than decoration.

### Tokens

Every token is in `app/assets/css/main.css` and `app/app.config.ts`. There are no custom utility classes; repeated
patterns are inline Tailwind.

- **Fonts:** Space Grotesk for text; Geist Mono (`font-mono`) for keys, IDs, labels and metadata.
- **Colours:** `primary` is amber (700 light, 400 dark), `neutral` is zinc, `success` is emerald (700 light, so small
  text stays readable on white). Dark mode uses deeper zinc surfaces (`neutral-950` to `800`).
- **Radius:** `--ui-radius` is `0`, so every `rounded-*` except `rounded-full` is square. People (avatars) are round;
  things (panels, tiles, buttons) are square.
- **Text:** `text-highlighted` for titles and values, `text-muted` for anything that must be read, `text-dimmed` only
  for decoration (too faint for small text on white), `text-primary` for signals.
- **Tints:** `bg-muted/40` for chrome such as the sidebar and panel bars, `bg-muted/50` for table heads.
- **Motion:** the landing keyframes, such as `animate-beacon-radiate`. Anything that moves on its own carries
  `motion-reduce:hidden`.

### Component defaults

`app/app.config.ts` sets defaults only for components the signed-in app uses, so the landing and auth pages keep their
look:

| Component          | Default                                                  |
|--------------------|----------------------------------------------------------|
| `badge`            | Neutral and subtle                                       |
| `table`            | Hairline border, tinted head, mono column labels         |
| `empty`            | Dot-grid background and a square, amber-tinted icon tile |
| `dashboardSidebar` | Tinted background and a border above the footer          |
| `navigationMenu`   | Vertical menu: an amber bar beside the active link       |
| `modal`            | Footer buttons aligned to the end                        |
| `pageHeader`       | Compact `text-2xl` title with its actions beside it      |

### Shared pieces

| File                                  | Use                                                                               |
|---------------------------------------|-----------------------------------------------------------------------------------|
| `app/components/CopyableKey.vue`      | Mono key with a copy button; `block` fills the width for one-time secrets         |
| `app/components/BeaconPulse.vue`      | The beacon mark with radiating rings, for empty and waiting states                |
| `app/components/AppSearch.vue`        | The search palette                                                                |
| `app/components/ConfirmModal.vue`     | Confirms destructive actions; with `confirmText`, the user types a value first    |
| `app/composables/useCreateProject.ts` | Opens "New project", then the new project                                         |
| `app/composables/useNotify.ts`        | `notifySuccess`, `notifyError`, `notifyFailure`; identical errors share one toast |
| `app/utils/navigation.ts`             | `projectSections`                                                                 |
| `app/utils/avatar.ts`                 | `projectAvatar`, the square initials tile for a project                           |
| `app/utils/keys.ts`                   | Query keys                                                                        |
| `app/utils/expiry.ts`                 | `expiryItems` and `expiresIn` for key expiry pickers; `isExpired` for badges      |
| `app/utils/permissions.ts`            | `groupPermissions`, sections by resource; labels in `permissionGroupLabels`       |
| `shared/utils/projects.ts`            | `roleDetails`, each role's label and description                                  |

### Recipes

- **Hairline grid** for a fixed number of cells, such as stats: `grid gap-px overflow-hidden border border-default
  bg-(--ui-border)` with `bg-default` cells. With a variable number of cells a half-filled last row shows as a grey
  block, so card lists use `gap-4`.
- **Panel with a bar:** `border border-default`, then a bar with `border-b border-default bg-muted/40 px-4 py-2.5` and
  a mono label.
- **Mono label:** `font-mono text-[11px] text-muted`.
- **Coming soon:** a `border border-dashed border-accented` panel with an outline "Coming soon" badge. Never show
  placeholder data as if it were real.

### Pages

- **Header:** the navbar shows the page name, or `project › section` inside a project. The body starts with a
  `UPageHeader`: title, one line of description, at most one primary action.
- **Width:** a centered `max-w-5xl` column. Settings and Account use `max-w-2xl`, header included, so the title lines
  up with the forms.
- **Sections:** a page made of independent sections shows them as `UTabs` (`variant="link"`), one at a time, so no
  action sits at the bottom of a long scroll. Account's tabs are `profile`, `api-keys`, `password` and `sessions`.
  The tab lives in `?tab=`, set with `router.replace` so switching adds no history; an unknown value opens the first
  tab. Hidden tabs unmount, so a section loads its data only when it's opened.
- **Buttons:** primary actions solid primary; secondary ones (Cancel) neutral subtle; icon buttons and row menus
  neutral ghost; a destructive trigger error subtle, and its confirm button solid error.
- **Modals:** the form sits in the body with an `id`; the footer holds Cancel and the submit button linked by
  `form="…"`, so Enter still submits.
- **Validation:** a field shows its error on blur or submit. After a failed submit, `@error` sets `submitted`, which
  turns on `eagerValidation` so errors clear as the user types. Without it, the stale error would clear only when the
  submit click blurs the field, moving the button before the click lands.
- **Rows:** actions live in a ⋮ menu built from the permitted actions.
- **Empty states:** every list has a `UEmpty` that says what's missing and offers the action, or says someone with
  permission has to act.
- **Loading:** the bar at the top of the window shows page loads; buttons spin while their mutation runs.

### Copy

- Sentence case everywhere, with contractions.
- Roles are shown in Title Case through `roleDetails` ("Owner"), never as raw values.
- "New X" opens a form, "Create X" submits it, "Save changes" saves an edit.
- Confirmation titles are questions naming the object ("Delete Staging?"); the confirm button repeats the verb
  ("Delete environment").
- Toasts are past tense and name the object: "Project created", "Invitation resent", "You joined Checkout".
- Dates are absolute ("Oct 23, 2026"), except expiry, which is relative ("in 7 days").
