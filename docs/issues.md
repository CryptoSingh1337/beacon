# Issues

Known bugs, gaps, security problems and tech debt in Beacon. Maintained with the `issue-tracker` skill
(`.claude/skills/issue-tracker/SKILL.md`), which defines the entry format. **Type:** Bug, Gap, Security or Debt.
**Severity:** Critical, High, Medium or Low. **Area:** `engine`, `server`, `client` or `infra`.

## Open

### ISS-006 · Per-IP auth rate limit is per server instance

**Type:** Gap · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** The 10-requests-a-minute limit on sign-up, sign-in and forgot password counts in memory.
- **Where:** `RateLimitMiddleware` in `internal/adapter/inbound/rest/middleware.go`.
- **Impact:** With several instances the effective limit multiplies, and a restart resets it. Fine for one instance.
- **Fix:** Move the counts to a shared store when Beacon runs more than one instance.

### ISS-042 · A rate-limited session read signs the user out

**Type:** Bug · **Area:** client/auth · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-01

- **Problem:** nuxt-security's default rate limiter (150 requests per 5 minutes per IP, not configured in
  `nuxt.config.ts`) answers `429` on the Nuxt server, and when the session read gets it, the route guard treats the user
  as signed out and sends them to `/login` with no message. It should keep the session and show the error.
- **Repro:** In a production build, send about 150 requests to `/api/_auth/session` from one IP within 5 minutes, then
  reload a signed-in page: it lands on `/login`, and no request reaches Beacon.
- **Where:** `app/middleware/auth.global.ts` (`fetchSession`, then `!loggedIn`), and the `security` options in
  `nuxt.config.ts`.
- **Impact:** Heavy users, and everyone behind one shared IP such as an office, are bounced to the login page
  mid-task.
- **Fix:** Tell a failed session read from a missing session in the guard, and set the limiter's budget, or its key,
  deliberately.
- **Notes:** Found during an `e2e` run. Server-rendered pages hit the same limit on their own `/api` calls: a project
  page then renders the fatal `Could not load the environments` error before the session read fails. An unreachable
  Beacon does the same: the session read's `GET /me` fails, so any signed-in page, the OAuth consent page included,
  lands on `/login`. The limiter keys on `X-Forwarded-For` or the socket, and a server-rendered page's own `/api` calls
  have no socket, so without that header every client shares one budget: one client's 49 page loads sent another
  client's signed-in page to `/login`. A client that sends the header gets its own budget, whatever value it picks.

### ISS-066 · Per-IP sign-in counters are never purged

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-06

- **Problem:** Each IPv4 address or IPv6 /64 that signs in or fails a sign-in leaves a `failed_sign_in_attempts:<ip>`
  row in `user_metadata` for that account. A right password sets it to `0`, and nothing deletes it.
- **Where:** `countSignInAttempt` and `resetAttempts` in `internal/core/service/auth.go`.
- **Impact:** Rows grow with the networks each account has seen. Normal users add a few; an attacker rotating
  addresses adds one per address per targeted account.
- **Fix:** Purge rows older than the 15-minute window on a schedule.

### ISS-080 · MCP OAuth clients, codes and lapsed grants are never purged

**Type:** Debt · **Area:** server/oauth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** Every `POST /oauth/register` adds an `oauth_clients` row that is never deleted, used and expired
  `oauth_codes` rows stay, and revoked or lapsed `oauth_grants` rows are only marked.
- **Where:** `OAuthClientRepository`, `OAuthCodeRepository` and `OAuthGrantRepository` in
  `internal/adapter/outbound/postgres/`.
- **Impact:** Registration is open, so the clients table grows with every connect, and an abuser can add 20 rows a
  minute per IP. Codes add one row per consent.
- **Fix:** Purge clients with no grant after a day, codes past their expiry, and grants a while after they lapse, on a
  schedule.
- **Notes:** The registration limit counts in memory per instance, like ISS-006.

### ISS-092 · Several pending change requests can target one flag, and only one of them can apply

**Type:** Gap · **Area:** server/change-requests · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-10

- **Problem:** Raising a request doesn't check for a pending one on the same flag, so an editor can raise a second
  while the first waits, both from the same live version. Whichever is approved first changes the flag; approving the
  other then answers `409`, as `CheckUnchanged` finds a newer version or changed `before` values. Nothing is
  overwritten, but that request's change never applies.
- **Where:** `ChangeRequestDomainService.Raise` in `internal/core/service/change_request.go`, `CheckUnchanged` in
  `internal/core/service/flag.go`; in the client, `ChangeRequestDetail.vue` doesn't mention other pending requests
  on the same flag.
- **Impact:** An editor expects both changes to land. An approver who picks the later one first strands the earlier
  one, learns it only from the `409`, and its author has to close it and raise it again on the new version.
- **Fix:** Refuse a request for a flag or segment that already has a pending one (`409` naming it), or close the
  pending requests an approval makes stale; decide which with the user.
- **Notes:** Requests that only patch different fields (`enabled`, `tags`, `temporary`) can both apply, since a patch
  doesn't bump the version. Segment requests behave the same way through the segment's `version`. The flag page's
  pending notice shows the waiting requests but doesn't stop a raise.

## Resolved

| ID      | Title                                                                                      | Resolution                                     | Date       |
|---------|--------------------------------------------------------------------------------------------|------------------------------------------------|------------|
| ISS-091 | A short-lived personal key can raise an existing member's access for good                  | Fixed                                          | 2026-11-08 |
| ISS-090 | A short-lived API key can grant lasting access through an invitation                       | Fixed                                          | 2026-11-08 |
| ISS-089 | The audit log action group shows its raw name                                              | Fixed                                          | 2026-11-08 |
| ISS-088 | An owner's expiring personal key can create a project key that never expires               | Fixed                                          | 2026-11-08 |
| ISS-078 | An expiring API key can create a key that never expires                                    | Fixed                                          | 2026-11-08 |
| ISS-087 | `DELETE` routes on the Nuxt server aren't CSRF-checked                                     | Fixed                                          | 2026-11-08 |
| ISS-086 | Clearing a member policy discards one saved in the meantime                                | Fixed                                          | 2026-11-08 |
| ISS-079 | Clearing a member policy that isn't set records a change                                   | Fixed                                          | 2026-11-08 |
| ISS-085 | Resetting a password while signed in also says the session expired                         | Fixed                                          | 2026-11-08 |
| ISS-084 | Add a password answers 401 for a signed-in Google user                                     | Fixed                                          | 2026-11-08 |
| ISS-077 | Descriptions have no length limit                                                          | Fixed                                          | 2026-11-08 |
| ISS-083 | A lone surrogate in a flag rule value answers 500                                          | Fixed                                          | 2026-11-08 |
| ISS-076 | Invalid UTF-8 in a flag rule value answers 500                                             | Fixed                                          | 2026-11-08 |
| ISS-075 | Text with a NUL character answers 500                                                      | Fixed                                          | 2026-11-08 |
| ISS-082 | The e2e skills name the developer's control plane port as 8080                             | Fixed                                          | 2026-11-08 |
| ISS-081 | The audit log doesn't show that a change came through MCP                                  | Fixed                                          | 2026-11-08 |
| ISS-072 | Landing page Go example shows an engine API that doesn't exist                             | Fixed                                          | 2026-11-07 |
| ISS-073 | Attribute usage misses flags that use the attribute through a segment                      | Fixed                                          | 2026-11-07 |
| ISS-074 | `Engine.Evaluate` gets slower, not faster, across goroutines                               | Fixed                                          | 2026-11-07 |
| ISS-071 | Fill from attributes skips attributes the flag's rules don't name                          | Fixed                                          | 2026-11-06 |
| ISS-069 | Compiled rules keep the whole ANTLR parse tree                                             | Fixed                                          | 2026-11-06 |
| ISS-040 | List checks re-parse and scan the whole list on every evaluation                           | Fixed                                          | 2026-11-06 |
| ISS-067 | Body ids above the BIGINT maximum answer 500                                               | Fixed                                          | 2026-11-06 |
| ISS-070 | Client environment edits send no `version`                                                 | Fixed                                          | 2026-11-06 |
| ISS-063 | Environments are saved without a version check                                             | Fixed                                          | 2026-11-06 |
| ISS-062 | The Docker build context includes `.env.secret`                                            | Fixed                                          | 2026-11-06 |
| ISS-061 | JWT secrets of any length pass config validation                                           | Fixed                                          | 2026-11-06 |
| ISS-060 | Shutdown waits 3 seconds for requests that may take 60                                     | Fixed                                          | 2026-11-06 |
| ISS-058 | Project API keys outlive their creator's access                                            | Won't fix: owners maintain project API keys    | 2026-11-06 |
| ISS-059 | The engine's compiled-rule cache never shrinks                                             | Fixed                                          | 2026-11-06 |
| ISS-056 | Deleting a policy gives no warning when roles use it                                       | Fixed                                          | 2026-11-06 |
| ISS-068 | A non-owner can remove a new project owner in a race with the promotion                    | Fixed                                          | 2026-11-06 |
| ISS-057 | An admin can change a new owner's role in a race with the promotion                        | Fixed                                          | 2026-11-06 |
| ISS-055 | Google sign-in relies on the identity row alone to refuse deleted accounts                 | Fixed                                          | 2026-11-06 |
| ISS-054 | Archiving an archived flag records another audit event                                     | Fixed                                          | 2026-11-06 |
| ISS-053 | A lost race on the identity or TOTP unique index answers 500                               | Fixed                                          | 2026-11-06 |
| ISS-051 | `POST /forgot-password` answers slower for emails that have an account                     | Fixed                                          | 2026-11-06 |
| ISS-052 | Ids and cursors above the BIGINT maximum answer 500                                        | Fixed                                          | 2026-11-06 |
| ISS-065 | One IPv6 host counts as many IPs for sign-in limits                                        | Fixed                                          | 2026-11-06 |
| ISS-050 | Anyone who knows an email can keep its password sign-in blocked                            | Fixed                                          | 2026-11-06 |
| ISS-064 | Parallel requests can each send a verification email                                       | Fixed                                          | 2026-11-06 |
| ISS-049 | No per-account limit on password reset emails                                              | Fixed                                          | 2026-11-06 |
| ISS-048 | The auth rate limit counts the Nuxt server's IP, not the browser's                         | Fixed                                          | 2026-11-06 |
| ISS-047 | Google-only accounts have no way to add a password                                         | Fixed                                          | 2026-11-05 |
| ISS-046 | Times inside JSONB come back with whatever offset they were written with                   | Fixed                                          | 2026-11-03 |
| ISS-045 | Saved rules with a reserved word in a path were never searched for                         | Fixed                                          | 2026-11-03 |
| ISS-043 | Code inputs underline paths and JSON as misspelled                                         | Fixed                                          | 2026-11-03 |
| ISS-044 | Context attributes still treat booleans as strings                                         | Fixed                                          | 2026-11-03 |
| ISS-041 | Sign-up with a name or email over 255 characters answers 500                               | Fixed                                          | 2026-11-02 |
| ISS-039 | The engine compiles a rule on every evaluation                                             | Fixed                                          | 2026-10-31 |
| ISS-035 | No CI runs on push                                                                         | Fixed                                          | 2026-10-30 |
| ISS-032 | Invitation modal offers roles the inviter can't grant                                      | Fixed                                          | 2026-10-30 |
| ISS-038 | `GET /projects/:projectKey/access` reads the caller's access twice                         | Fixed                                          | 2026-10-29 |
| ISS-031 | Each guarded request makes up to four queries before its handler runs                      | Fixed                                          | 2026-10-29 |
| ISS-037 | Landing page "Get started" links to a README heading that doesn't exist                    | Fixed                                          | 2026-10-29 |
| ISS-036 | Landing page roadmap shows the flag management API as not built                            | Fixed                                          | 2026-10-29 |
| ISS-034 | Client edits of roles, member roles and inline policies send no `version`                  | Fixed                                          | 2026-10-29 |
| ISS-030 | Roles, member roles and inline policies are saved without a version check                  | Fixed                                          | 2026-10-29 |
| ISS-033 | Pending invitations still work after the inviter loses access                              | Won't fix: owners maintain pending invitations | 2026-10-28 |
| ISS-029 | Members with `member:invite` can invite with a role that grants more than they hold        | Fixed                                          | 2026-10-28 |
| ISS-028 | HTTP server sets no write or idle timeout                                                  | Fixed                                          | 2026-10-28 |
| ISS-027 | Startup logs the full config including JWT secrets and SMTP password                       | Fixed                                          | 2026-10-28 |
| ISS-026 | CORS allowed origin is hardcoded to localhost and not configurable                         | Fixed                                          | 2026-10-28 |
| ISS-025 | Unauthenticated `/evaluate` crashes the server with a deeply nested rule                   | Fixed                                          | 2026-10-28 |
| ISS-022 | Client lists load every row at once and break on paged list routes                         | Fixed                                          | 2026-10-28 |
| ISS-024 | A first sign-in in a browser opens the lowest-id organization, not the user's personal one | Fixed                                          | 2026-10-27 |
| ISS-023 | An organization owner or admin sees no role on projects they aren't a member of            | Fixed                                          | 2026-10-27 |
| ISS-019 | Client POST routes reject any value containing `<` or `>`                                  | Fixed                                          | 2026-10-27 |
| ISS-001 | Project lists include projects the user is denied `project:read` on                        | Fixed                                          | 2026-10-27 |
| ISS-020 | Edit modals keep a stale version after a `409`, so saving again fails                      | Fixed                                          | 2026-10-27 |
| ISS-021 | Client offers "Leave project" only to members with `member:remove`                         | Fixed                                          | 2026-10-27 |
| ISS-018 | Members without `member:remove` can't leave a project                                      | Fixed                                          | 2026-10-27 |
| ISS-014 | Failed sign-in counter compares database time with app time                                | Fixed                                          | 2026-10-27 |
| ISS-016 | Rolling back the flags migration fails when an API key holds a flag scope                  | Fixed                                          | 2026-10-26 |
| ISS-017 | Client uses the member and access API the policy engine replaced                           | Fixed                                          | 2026-10-25 |
| ISS-015 | Environments page hides Edit and Delete from users with an environment role there          | Fixed                                          | 2026-10-25 |
| ISS-012 | Client can't manage environment access and ignores it when showing actions                 | Fixed                                          | 2026-10-25 |
| ISS-013 | Each environment route must check the environment belongs to the project itself            | Fixed                                          | 2026-10-25 |
| ISS-004 | No API for environment roles and overrides                                                 | Fixed                                          | 2026-10-25 |
| ISS-003 | Access endpoints ignore environment roles and overrides                                    | Fixed                                          | 2026-10-25 |
| ISS-002 | Environment overrides on project permissions have no effect                                | Fixed                                          | 2026-10-25 |
| ISS-011 | Buttons inside page cards stretch to full width on large screens                           | Fixed                                          | 2026-10-25 |
| ISS-008 | Project API key create response can be cached with its secret                              | Fixed                                          | 2026-10-24 |
| ISS-010 | Passwords under 72 characters but over 72 bytes pass the client and fail on the server     | Fixed                                          | 2026-10-24 |
| ISS-009 | Names under 255 characters but over 255 bytes pass the client and fail on the server       | Fixed                                          | 2026-10-24 |
| ISS-007 | Leaving the landing page right after it loads sends a signed-in user to `/login`           | Fixed                                          | 2026-10-24 |
| ISS-005 | Client has no members list or member management                                            | Fixed                                          | 2026-10-24 |
