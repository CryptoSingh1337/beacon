# Client

The Beacon web app, built on [Nuxt](https://nuxt.com/) and [Nuxt UI](https://ui.nuxt.com/). It has a landing page,
login, signup and password reset, and a signed-in app for projects, environments, members and the user's account.

## Prerequisites

- Node.js 24 and pnpm
- A running [Beacon server](../control-plane-server/README.md)

## Getting started

With the server running, start the client on `localhost:3000`:

```sh
pnpm install
pnpm dev
```

| Command          | Description                          |
|------------------|--------------------------------------|
| `pnpm build`     | Build for production                 |
| `pnpm preview`   | Preview the production build locally |
| `pnpm lint`      | Run ESLint                           |
| `pnpm typecheck` | Type-check with `vue-tsc`            |

## Configuration

Settings come from environment variables, which can go in `.env`. `.env.example` lists them.

| Variable                          | Description                                                                                             |
|-----------------------------------|---------------------------------------------------------------------------------------------------------|
| `NUXT_SESSION_PASSWORD`           | Secret of at least 32 characters that encrypts the session cookie. `pnpm dev` generates one into `.env` |
| `NUXT_BEACON_API_URL`             | URL of the Beacon server. Defaults to `http://localhost:8080`                                           |
| `NUXT_OAUTH_GOOGLE_CLIENT_ID`     | Google OAuth client ID, for Google sign-in                                                              |
| `NUXT_OAUTH_GOOGLE_CLIENT_SECRET` | Google OAuth client secret, for Google sign-in                                                          |

## Authentication

Sessions are handled with [nuxt-auth-utils](https://nuxt.com/modules/auth-utils). The browser only talks to the
Nuxt server, and the Nuxt server calls the Beacon server:

1. The signup form posts to `/api/auth/sign-up`, which calls `POST /sign-up`. That doesn't sign the user in; Beacon
   emails a verification link to `/verify-email?token=...`. That page posts the token to `/api/auth/verify-email`,
   which calls `POST /verify-email`, then sends the user to `/login`. It skips the call and shows an error if the
   token doesn't look like an unexpired email verification JWT, checked like the password reset token below.
2. The login form posts to `/api/auth/sign-in`, which calls `POST /sign-in`. Until the email is verified, Beacon
   answers `403`.
3. The access and refresh tokens go into the server-only part of an encrypted, HTTP-only session cookie, so browser
   code never sees them. The user isn't stored; every session read gets it from `GET /me` (see below).
4. The session cookie lasts 48 hours from when the session was created, the same as the refresh token. Signing out
   clears the cookie; Beacon's tokens are stateless, so they stay valid until they expire. To end every session, use
   "Sign out everywhere" on the account page (step 6).
5. The login form links to `/forgot-password`, which posts the email to `/api/auth/forgot-password`, which calls
   `POST /forgot-password`. Beacon emails a link to `/reset-password?token=...`.
   - The page first checks that the token looks like an unexpired password reset JWT: three parts, `token_type` of
     `password_reset` and an `exp` in the future. Otherwise it shows an error and sends the user to
     `/forgot-password`. It can't check the signature, so Beacon still verifies the token when the form is submitted.
   - The page posts the token and a new password to `/api/auth/reset-password`, which calls `POST /reset-password`,
     then sends the user to `/login`.
   - The reset invalidates the user's earlier tokens, so other sessions are signed out the next time they call Beacon.
6. The sidebar and the user menu link to `/account`, which needs a signed-in user:
   - "Profile" shows the name, email, image, whether the email is verified and when the account was created, all from
     `GET /me`.
   - "Password" posts the current and new password to `/api/auth/change-password`. That calls `POST /change-password`
     with the session's access token and saves the new token pair Beacon returns, so this browser stays signed in while
     other sessions are signed out the next time they call Beacon. The form clears and the page stays open.
   - "Sign out everywhere" asks for confirmation, then posts to `/api/auth/sign-out-all`, which calls
     `POST /sign-out-all`. The page then clears the session, the same way signing out does, and goes to `/login`.

Pages need a signed-in user unless they opt out. `app/middleware/auth.global.ts` sends a signed-out visitor to `/login`
and keeps the page they asked for in a `redirect` cookie for an hour. The first page opened after signing in, with a
password or Google, sends them there instead and clears the cookie. Signing up and verifying an email don't sign anyone
in, so the cookie waits for the login that follows.

On every page load the app reads the session through `/api/_auth/session`. During SSR the server does this, and the
browser reuses the result instead of fetching it again while hydrating. On the prerendered `/`, the browser fetches it
once after hydration. `server/plugins/session.ts` hooks into that fetch and calls `GET /me`, so the app always shows
the user's current name, email, image, verification date and creation date (`toSessionUser` in
`server/utils/beacon.ts` picks these fields).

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

Errors from the Beacon server, such as `invalid email or password`, reach the user as toasts. Every write is a
`useMutation` whose hooks show a toast through `useNotify`, on success and on error. Identical error messages share
one toast, which pulses instead of stacking. See [Data](#data).

A tab can outlive its session, for example after "Sign out of all devices" elsewhere or a password change.
`app/plugins/session.client.ts` watches every query and mutation for that:

1. When one fails with `401` while the user is signed in, it reads the session again with `useUserSession().fetch()`.
   A `401` that isn't about the session, such as an expired reset-password link opened while signed in, leaves the
   user signed in.
2. If the session has ended, the queries are cleared, the server's message shows as a toast, open modals close, and
   the plugin reloads the current route. The auth middleware then sends the user to `/login` and back to the same page
   after they log in.
3. Only one check runs at a time, so several requests failing together, such as the refetches when the window regains
   focus, lead to one toast and one redirect.

Every call from `beaconFetch` to Beacon carries the browser's IP in `X-Forwarded-For`: the incoming header, if there is
one, followed by the socket address. Beacon uses it to rate-limit sign-up, sign-in and forgot password per IP. It also
blocks password sign-in for an account after 5 failed attempts. Both answer `429`, which the user sees as a toast. See
the server's [sign-in protection](../control-plane-server/README.md#sign-in-protection).

Google sign-in starts at `/auth/google`. It redirects to Google, then sends the ID token Google returns to
`POST /sign-in/google`. To set it up:

1. In the Google Cloud console, create an OAuth client of type "Web application" with the redirect URI
   `http://localhost:3000/auth/google`.
2. Put its ID and secret in `NUXT_OAUTH_GOOGLE_CLIENT_ID` and `NUXT_OAUTH_GOOGLE_CLIENT_SECRET`.
3. Set the Beacon server's `api.oauth.google.client_id` (or `API_OAUTH_GOOGLE_CLIENT_ID`) to the same client ID. The
   server rejects ID tokens issued for any other client. See its [configuration](../control-plane-server/README.md#configuration).

## App shell

Every signed-in page uses `app/layouts/dashboard.vue`, a Nuxt UI dashboard with a sidebar:

- **Logo:** links to `/dashboard`, the projects list. Collapsed, the sidebar shows only the beacon mark.
- **Project switcher:** lists the user's projects and shows their role in the current one, with "All projects" and
  "New project". Switching keeps the current section, so one project's Members page leads to the other's.
- **Search:** `UDashboardSearch` in `app/components/AppSearch.vue`, opened with Ctrl K (⌘K on macOS). It lists the
  current project's sections and environments, every project, a few actions and a theme switcher.
- **Project sections:** Overview, Environments, Members and Settings, shown when the route has a project. They come
  from `projectSections` in `app/utils/navigation.ts`, which also feeds the breadcrumb, search and shortcuts.
- **Footer:** All projects, Account, the user menu with "Sign out", the theme button and the collapse button.

The sidebar collapses to an icon rail with its button or `[`. The state is kept in the `dashboard-sidebar-main`
cookie, so the server renders the same width after a reload. Below the `lg` breakpoint the sidebar is a slideover
opened from the navbar.

| Shortcut                | Goes to                                                    |
|-------------------------|------------------------------------------------------------|
| Ctrl K / ⌘K             | Search                                                     |
| `[`                     | Collapse or expand the sidebar                             |
| `g` `p`                 | All projects                                               |
| `g` `a`                 | Account                                                    |
| `g` `o`, `e`, `m`, `s`  | The project's Overview, Environments, Members or Settings  |

Shortcuts don't fire while typing in a field.

### Data

Data goes through [Pinia Colada](https://pinia-colada.esm.dev/), which shares each query by key:

- The composables in `app/composables/` are services. They own the URLs, call them with `useRequestFetch` so requests
  made while rendering on the server carry the session cookie, and hand out query options such as
  `environmentsQuery(projectKey)`, a key and the function that fetches it.
- Pages and components call `useQuery(environmentsQuery(projectKey))` themselves. Every component that asks for the same
  key shares one entry and one request.
- Every write is a `useMutation` where the write starts. Its `onSuccess` shows the toast, awaits
  `useQueryCache().invalidateQueries({ key })` for the keys it changed, then closes the modal or navigates. Its
  `onError` shows the server's message. Buttons show `isLoading`.

| Key                          | First loaded by                               | Holds                                                     |
|------------------------------|-----------------------------------------------|-----------------------------------------------------------|
| `['projects']`               | `app/layouts/dashboard.vue`                   | The user's projects                                       |
| `['projects', 'access']`     | `app/layouts/dashboard.vue`                   | Their role and permissions on each project                |
| `['environments', :key]`     | `app/pages/projects/[projectKey].vue`         | The project's environments                                |
| `['invitations', :key]`      | `app/pages/projects/[projectKey]/members.vue` | Pending invitations, fetched only with `member:invite`    |

The keys live in `app/utils/keys.ts`. Invalidating `['projects']` also refetches `['projects', 'access']`, because a
key matches every key that starts with it.

- Nothing is cached between visits. `colada.options.ts` sets `gcTime: 0`, so a query keeps its data only while a
  component on screen uses it. Every visit to a page creates the query again, and the page waits while it's pending.
  Components on the same screen share one request, so the four project sections reuse the environments their parent
  loaded. Queries on screen refetch after writes, when the window regains focus or the network reconnects, and when
  another component mounts with them more than 5 seconds after they loaded.
- Pinia Colada counts a component as using a query only once it mounts. A page or layout that awaits queries in its
  setup mounts only after all of them answer, so with `gcTime: 0` the first to answer would be dropped while it waits
  for the rest, and the component would keep a query that refetches after writes never reach. The plugin in
  `colada.options.ts` prevents this: a component uses a query from the moment its setup calls `refresh()`, and
  `useQuery` still releases it when the component unmounts.
- Queries fetched while rendering on the server travel to the browser in the payload, so the page doesn't fetch them
  again. `app/plugins/fetch-error.ts` turns a failed request into a `NuxtError` there, because the payload can't carry
  other errors.
- `colada.options.ts` sets `ssrCatchError`, so a query that fails while rendering on the server keeps the error in its
  state, as it does in the browser. The page decides what to show, such as the layout's "Couldn't load your projects".
  Without it, Pinia Colada rethrows the error and Nuxt replaces the page with the error page.
- Signing out, or a session ending in the background, clears every query (`app/plugins/session.client.ts`), so another
  user signing in on the same tab never sees the last user's data.
- The layout loads the project list because it renders the switcher. Vue renders the layout before the page's setup
  finishes, so a list loaded by the page would be missing from the server-rendered sidebar.
- On client-side navigation from a page with another layout, such as `/login`, Nuxt runs the new page's setup before
  the dashboard layout's, so a page that reads the project list or access waits for them while they're pending.
- `pages/projects/[projectKey].vue` is the parent of the four project sections. It finds the project in the list
  (`404` if it isn't there, `403` without `project:read`), loads its environments, renders the navbar and breadcrumb,
  and passes `project` to the section page. Section pages render only their content.
- After creating a project or accepting an invitation, the app waits for `['projects']` to refetch and then opens the
  project. After deleting one, it goes to `/dashboard` first and invalidates after, so the project page never renders
  without its project.

### Errors

- When the project list or access fails to load and there's no data to show, the layout shows "Couldn't load your
  projects" with "Try again" in place of the page, and keeps the response status.
- A query that fails while its page loads is a fatal error. A failed refetch of data already on screen, such as on
  window focus, keeps that data.
- Any other fatal error renders `app/error.vue`. Signed in, it shows inside the app shell with "Try again" (except for a
  `404`) and "Back to projects", and the sidebar keeps working. Signed out, it shows the plain error page.

## Invitations

People with `member:invite`, which owners have, manage invitations on the project's Members page,
`/projects/:projectKey/members`:

1. "Invite member" posts an email and a role to `/api/projects/:projectKey/invitations`, which calls
   `POST /projects/:projectKey/invitations`. Beacon saves the invitation and emails a link to
   `/accept-invitation?token=...` that works for 7 days.
   - The role picker shows each role's description from `roleDetails` in `shared/utils/projects.ts`.
   - If the email can't be sent, Beacon still saves the invitation and the inviter sees an error toast.
2. The page lists pending invitations through `GET /projects/:projectKey/invitations`. Expired ones stay in the list,
   marked "Expired", until they are revoked or resent.
3. "Resend" opens the same form with the email filled in and the role editable. It posts the invitation again, which
   revokes the earlier one and emails a new link.
4. "Revoke" asks for confirmation, then calls `DELETE /projects/:projectKey/invitations/:invitationId`, and the emailed
   link stops working.

Without `member:invite`, the page doesn't request invitations and says the user can't invite people. Everyone sees
their own role. Beacon has no members list yet, so the page shows it as coming soon, and an accepted invitation just
leaves the pending list.

The invitee opens the emailed link:

1. `/accept-invitation` needs a signed-in user. A signed-out invitee goes to `/login` and comes back after signing in,
   through the `redirect` cookie described in [Authentication](#authentication). An invitee without an account signs up
   with the invited email, verifies it, then logs in.
2. The page shows "Joining the project" and posts the token to `/api/accept-invitation`, which calls
   `POST /accept-invitation`. On success the invitee gets the invitation's role, sees "You joined {project}" and lands on
   the project.
3. Otherwise the page explains what went wrong:

   | Answer        | Shown as                                                                                  |
   |---------------|-------------------------------------------------------------------------------------------|
   | No token      | "This invitation link is incomplete"                                                      |
   | `403`         | "This invitation is for another email address", with "Switch account", which signs out and returns to the link after the next sign-in |
   | `404`         | "This invitation is no longer valid": it expired, was revoked or was already used         |
   | `409`         | "You're already a member of this project"                                                 |
   | Anything else | The server's message, with "Try again"                                                    |

## Project access

The app shows only the actions the user can take. It gets their role and permissions from Beacon through
`useProjectAccess()` in `app/composables/useProjects.ts`, the one composable that wraps a query:

1. It queries `['projects', 'access']`, which goes through `/api/projects/access` to `GET /projects/access`. Beacon
   answers with the user's `role` and `permissions` on every project they belong to, overrides included, in one
   request. The layout loads it in parallel with the project list.
2. The access is fetched while rendering on the server and carried to the browser in the payload. It's fetched again
   whenever `['projects']` is invalidated (after creating, renaming or deleting a project, and after accepting an
   invitation) and when the window regains focus. A role changed by someone else shows up the next time the user comes
   back to the tab.
3. Pages call `access.can(project.id, permission)` and `access.role(project.id)`. Beacon answers with each project's
   numeric `project_id`, so access is looked up by `project.id`, while URLs and API calls use `project.key`:

   | Action                                                  | Permission                                    |
   |---------------------------------------------------------|-----------------------------------------------|
   | Opening a project                                       | `project:read`                                |
   | Editing the name and description in Settings            | `project:update`                              |
   | The Settings danger zone                                | `project:delete`                              |
   | Pending invitations, "Invite member" and their actions  | `member:invite`                               |
   | "New environment"                                       | `environment:create`                          |
   | Edit and Delete on an environment                       | `environment:update` and `environment:delete` |

   Without `project:update`, Settings shows the form disabled with a note. An environment table with neither Edit nor
   Delete left hides its actions column.
4. Signing out clears it with every other query, so another user signing in on the same tab never sees it.

It only hides controls. Beacon still decides every request, and answers `403` to one the user isn't allowed. It
holds project permissions, so an environment role or override set on a single environment isn't reflected.

## Design system

The signed-in app uses the landing page's visual language: square panels with hairline borders, round accents, Geist
Mono for machine values, and amber used as a signal rather than as decoration.

### Tokens

`app/assets/css/main.css` and `app/app.config.ts` hold every token. There are no custom utility classes; repeated
patterns are written inline with Tailwind, as on the landing page.

- **Fonts:** Space Grotesk for text, and Geist Mono (`font-mono`) for keys, IDs, labels and metadata.
- **Colours:** `primary` is amber (700 in light mode, 400 in dark), `neutral` is slate and `success` is emerald (700 in
  light mode, so small text stays readable on white). Dark mode uses deeper slate surfaces.
- **Radius:** `--ui-radius` is `0`, so every `rounded-*` class except `rounded-full` is square. People (avatars) are
  round; things (panels, tiles, buttons) are square.
- **Text levels:** `text-highlighted` for titles and values, `text-muted` for body text and anything that must be
  read, `text-dimmed` only for decoration (it is too faint for small text on white), and `text-primary` for signals.
- **Tints:** `bg-muted/40` for chrome such as the sidebar and panel bars, `bg-muted/50` for table heads.
- **Motion:** the landing keyframes, such as `animate-beacon-radiate`. Anything that moves on its own carries
  `motion-reduce:hidden`.

### Component defaults

`app/app.config.ts` sets defaults only for components the signed-in app uses, so the landing and auth pages keep their
look:

| Component          | Default                                                       |
|--------------------|---------------------------------------------------------------|
| `badge`            | Neutral and subtle                                            |
| `table`            | A hairline border, a tinted head and mono column labels       |
| `empty`            | A dot-grid background and a square, amber-tinted icon tile    |
| `dashboardSidebar` | A tinted background and a border above the footer             |
| `navigationMenu`   | In the vertical menu, an amber bar beside the active link     |
| `modal`            | Footer buttons aligned to the end                             |
| `pageHeader`       | A compact `text-2xl` title with its actions beside it         |

### Shared pieces

| File                                  | Use                                                                                  |
|---------------------------------------|--------------------------------------------------------------------------------------|
| `app/components/CopyableKey.vue`      | A mono value with a copy button, for environment and project keys                    |
| `app/components/BeaconPulse.vue`      | The beacon mark with radiating rings, for empty and waiting states                   |
| `app/components/AppSearch.vue`        | The search palette                                                                   |
| `app/components/ConfirmModal.vue`     | Confirmation for destructive actions. With `confirmText`, the user types a value first |
| `app/composables/useCreateProject.ts` | Opens "New project", then opens the new project                                      |
| `app/composables/useNotify.ts`        | `notifySuccess`, `notifyError`, `notifyFailure`; identical errors share a toast      |
| `app/utils/navigation.ts`             | `projectSections`                                                                    |
| `app/utils/avatar.ts`                 | `projectAvatar`, the square initials tile for a project                              |
| `app/utils/keys.ts`                   | The query keys                                                                       |
| `shared/utils/projects.ts`            | `roleDetails`, the label and description of each role                                |

### Recipes

- **Hairline grid**, for a fixed number of cells such as stats: `grid gap-px overflow-hidden border border-default
  bg-(--ui-border)` with `bg-default` cells. With a variable number of cells, a half-filled last row shows as a grey
  block, so card lists use `gap-4` instead.
- **Panel with a bar:** `border border-default`, then a bar with `border-b border-default bg-muted/40 px-4 py-2.5` and a
  mono label.
- **Mono label:** `font-mono text-[11px] text-muted`.
- **Coming soon:** a `border border-dashed border-accented` panel with an outline "Coming soon" badge. Never show
  placeholder data as if it were real.

### Pages

- **Header:** the navbar shows the page name, or a breadcrumb inside a project (`project › section`). The body starts
  with a `UPageHeader` with the title, one line of description and at most one primary action.
- **Width:** pages are a centered `max-w-5xl` column. Settings and Account are a narrower `max-w-2xl` column, header
  included, so the title lines up with the forms below it.
- **Buttons:** primary actions are solid primary; secondary ones such as Cancel are neutral and subtle; icon buttons and
  row menus are neutral and ghost; a destructive trigger is error and subtle, and the button that confirms it is solid
  error.
- **Modals:** the form sits in the body with an `id`, and the footer holds Cancel and the submit button, linked by
  `form="…"`, so Enter still submits.
- **Validation:** a field shows its error when it loses focus or the form is submitted. After a failed submit, the
  form's `@error` sets `submitted`, which turns on `eagerValidation` for its fields, so errors clear as the user types.
  Otherwise the stale error would only clear when the click on the submit button blurs the field, and the button would
  move before the click lands.
- **Rows:** actions live in a ⋮ menu built from the permitted actions. A missing permission removes an action rather
  than disabling it, except in Settings, where the form stays visible but disabled.

### States

- **Empty:** every list has a `UEmpty` that says what's missing and offers the action, or says that someone with
  permission has to act.
- **Loading:** pages wait for their data every time they load it, and the loading bar at the top of the window shows
  progress. Buttons show a spinner while their mutation runs.
- **Errors:** a failed write shows the server's message in a toast and leaves the form usable. A failed initial load
  shows an error inside the shell, as described in [Errors](#errors).

### Copy

- Roles are always shown in Title Case through `roleDetails` ("Owner"), never as raw values.
- Sentence case everywhere, with contractions.
- "New X" opens a form and "Create X" submits it. Edits save with "Save changes".
- Confirmation titles are questions that name the object ("Delete Staging?"), and the confirm button repeats the verb
  ("Delete environment").
- Toasts are in the past tense and name the object: "Project created", "Invitation resent", "You joined Checkout".
- Dates are absolute ("Oct 23, 2026"), except expiry, which is relative ("in 7 days").

### Adding a project section

1. Add an entry to `projectSections` in `app/utils/navigation.ts` with a label, an icon, a path and its `g` shortcut.
2. Add the page under `app/pages/projects/[projectKey]/`. It receives `project` as a prop and starts with a
   `UPageHeader`.

The sidebar, breadcrumb, search and shortcuts pick the section up from the array.
