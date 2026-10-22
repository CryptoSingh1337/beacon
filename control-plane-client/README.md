# Client

The Beacon web app, built on [Nuxt](https://nuxt.com/) and [Nuxt UI](https://ui.nuxt.com/). It has a landing page,
login, signup, password reset and an account page.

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
2. The login form posts to `/api/auth/sign-in`, which calls `POST /sign-in`, then `GET /me` with the new access token.
   Until the email is verified, Beacon answers `403`.
3. The user goes into an encrypted, HTTP-only session cookie. The access and refresh tokens go into its server-only
   part, so browser code never sees them.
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
6. The user menu links to `/account`, which needs a signed-in user:
   - "Change password" posts the current and new password to `/api/auth/change-password`. That calls
     `POST /change-password` with the session's access token and saves the new token pair Beacon returns, so this
     browser stays signed in while other sessions are signed out the next time they call Beacon.
   - "Sign out everywhere" posts to `/api/auth/sign-out-all`, which calls `POST /sign-out-all`. The page then clears the
     session, the same way signing out does, and goes to `/login`.

Pages need a signed-in user unless they opt out. `app/middleware/auth.global.ts` sends a signed-out visitor to `/login`
and keeps the page they asked for in a `redirect` cookie for an hour. The first page opened after signing in, with a
password or Google, sends them there instead and clears the cookie. Signing up and verifying an email don't sign anyone
in, so the cookie waits for the login that follows.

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

## Invitations

Users with the `member:invite` permission, which owners have, invite people from the "Invitations" button on a project
page, which opens `/projects/:projectId/invitations`:

1. "Invite member" posts an email and a role (`OWNER`, `EDITOR` or `VIEWER`) to `/api/projects/:projectId/invitations`,
   which calls `POST /projects/:projectId/invitations`. Beacon saves the invitation and emails a link to
   `/accept-invitation?token=...` that works for 7 days.
   - If the email can't be sent, Beacon still saves the invitation and the inviter sees an error toast.
   - Inviting the same address again revokes the earlier invitation and emails a new link. That is also how to resend
     one.
2. The page lists pending invitations through `GET /projects/:projectId/invitations`. Expired ones stay in the list,
   marked "Expired", until they are revoked or the address is invited again.
3. "Revoke" calls `DELETE /projects/:projectId/invitations/:invitationId`, and the emailed link stops working.

Managing invitations needs `member:invite`. Beacon answers `403` to anyone without it, which the page shows as an error
page. Beacon has no members list yet, so an accepted invitation just leaves the list.

The invitee opens the emailed link:

1. `/accept-invitation` needs a signed-in user. A signed-out invitee goes to `/login` and comes back after signing in,
   through the `redirect` cookie described in [Authentication](#authentication). An invitee without an account signs up
   with the invited email, verifies it, then logs in.
2. The page posts the token to `/api/accept-invitation`, which calls `POST /accept-invitation`. On success the invitee
   gets the invitation's role and lands on the project. Otherwise the error shows as a toast and they land on the
   dashboard. Beacon rejects links that are expired, revoked or already used, links sent to a different email than the
   signed-in user's, and invitations to a project the user already belongs to.

## Project access

The dashboard and the project page show only the actions the user can take, and the project page shows their role.
They get these from Beacon and keep them in a [Pinia](https://pinia.vuejs.org/) store, `app/stores/access.ts`, with
one entry per project:

1. The dashboard calls `access.loadAll()`. It goes through `useProjects().listProjectAccess` and
   `/api/projects/access` to `GET /projects/access`, which answers with the user's `role` and `permissions` on every
   project they belong to, overrides included, in one request. It runs in parallel with `listProjects()` inside the
   `projects` `useAsyncData`, so either one failing shows "Could not load your projects", and refreshing the list after
   creating, editing or deleting a project reloads the access too.
2. The project page calls `access.load(projectId)`. It goes through `useProjects().getProjectAccess` and
   `/api/projects/:projectId/access` to `GET /projects/:projectId/access` for that project alone. It runs in parallel
   with `getProject(projectId)` inside the project's `useAsyncData`, so either one failing shows "Project not found" or
   "Could not load this project".
3. On both pages the access is fetched while rendering on the server, carried to the browser in the payload instead of
   being fetched again, and fetched again each time the user navigates to the page, so a changed role shows up without
   a reload.
4. Pages read the store with `access.can(projectId, permission)` and `access.role(projectId)`:

   | Action                                      | Permission                                    |
   |---------------------------------------------|-----------------------------------------------|
   | Edit and Delete on a dashboard project card | `project:update` and `project:delete`         |
   | "Invitations" on the project page           | `member:invite`                               |
   | "New environment"                           | `environment:create`                          |
   | Edit and Delete on an environment           | `environment:update` and `environment:delete` |

   A project card or environment table with neither action left hides its menu.
5. The store empties itself when the user signs out, so another user signing in on the same tab never sees it.

The store only hides controls. Beacon still decides every request, and answers `403` to one the user isn't allowed. It
holds project permissions, so an environment role or override set on a single environment isn't reflected.
