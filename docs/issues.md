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
  `oauth_codes` rows stay, revoked or lapsed `oauth_grants` rows are only marked, and every refresh adds an
  `oauth_used_refresh_tokens` row that is never deleted.
- **Where:** `OAuthClientRepository`, `OAuthCodeRepository` and `OAuthGrantRepository` in
  `internal/adapter/outbound/postgres/`.
- **Impact:** Registration is open, so the clients table grows with every connect, and an abuser can add 20 rows a
  minute per IP. Codes add one row per consent, and a grant in use adds about one used token row an hour.
- **Fix:** Purge clients with no grant after a day, codes past their expiry, and grants, with their used token rows, a
  while after they lapse or are revoked, on a schedule. Index `oauth_used_refresh_tokens.oauth_grant_id` for it.
- **Notes:** The registration limit counts in memory per instance, like ISS-006.

### ISS-100 · Google sign-in links to a verified account by email alone

**Type:** Security · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A first Google sign-in whose email matches a verified Beacon account is linked to it with no further
  check. Google vouches for who holds an address today only for `@gmail.com` and Workspace (`hd`) addresses; for any
  other it was checked when the Google account was made.
- **Where:** `findOrCreateByIdentity` in `internal/core/service/auth.go`; `claims` in
  `internal/adapter/outbound/googleidentity/googleidentity.go`, which doesn't read `hd`.
- **Impact:** A former holder of a company address who still has a Google account on it can sign in to the Beacon
  account its current holder created. TOTP, when on, still stops them.
- **Fix:** Link automatically only for `@gmail.com` or `hd` addresses; otherwise ask for the account's password or an
  emailed confirmation.
- **Notes:** The README documents the linking; this is the case it doesn't cover.

### ISS-103 · The invitation role check skips environments that don't exist yet

**Type:** Security · **Area:** server/invitations · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `grantable` tests a role on `project/<key>/environment/*` and on each existing environment, so a
  statement naming an environment that isn't created yet, or a glob such as `dev-*`, is never compared with the
  inviter's own access to it.
- **Where:** `grantable` in `internal/core/service/invitation.go`; `checkedResources` in `policy.go`.
- **Impact:** A member with `member:invite` can invite with a role that allows `flag:*` on `production` before
  `production` exists; once it is created the invitee can change its flags and the inviter can't. The README says an
  invitation can't give more than its inviter has.
- **Fix:** Also test the environment patterns that the role's and the inviter's statements name.

### ISS-105 · Signed-in routes have no request limit

**Type:** Gap · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Only `/evaluate`, sign-up, sign-in, the code step, forgot password and client registration are rate
  limited. Every route behind a session or an API key, `POST /mcp` included, takes unlimited requests.
- **Where:** `RegisterRoutes` in `internal/adapter/inbound/rest/routes.go`.
- **Impact:** One session or key can keep the 10-connection pool and the CPU busy for every tenant, such as by
  repeating `GET .../invitations/roles`, whose role checks cost up to about a million pattern tests a request.
- **Fix:** A per-user or per-key limit on authenticated routes.

### ISS-112 · An organization invitation can't be accepted after joining through a project invitation

**Type:** Gap · **Area:** server/organizations · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Accepting a project invitation adds the user to the organization as `MEMBER`. A pending organization
  invitation to the same email, such as one for `ADMIN`, then answers `409` on every accept and stays pending, and
  inviting again answers `409` too.
- **Where:** `OrganizationInvitationDomainService.Accept` (a plain `CreateMember`) and `checkNotMember` in
  `internal/core/service/organization_invitation.go`.
- **Impact:** The invited role is never applied: an owner has to set it by hand and revoke the stale invitation.
- **Fix:** When an existing member accepts, apply the invited role if it is higher and mark the invitation accepted.

### ISS-113 · Projects and organizations are saved without a version check

**Type:** Gap · **Area:** server/projects · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `PUT /projects/:projectKey` and `PUT /organizations/:orgKey` overwrite whatever is stored, and neither
  table has a `version`. Every other editable record answers `409` to a stale save.
- **Where:** `ProjectRepository.Update` and `OrganizationRepository.Update` in
  `internal/adapter/outbound/postgres/`.
- **Impact:** When two people edit a project's name and description at once, the second save silently discards the
  first.
- **Fix:** Add `version` to both tables and match it in the update, as ISS-063 did for environments.

### ISS-114 · A change applied from a request loses its API key or MCP marker

**Type:** Gap · **Area:** server/audit · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The audit event written when a request is approved takes `api_key` and `mcp` from the approver's
  session, so a change raised through a project key or an MCP tool is recorded with neither. Only
  `change_request.created` carries them.
- **Where:** `AuditDomainService.record` in `internal/core/service/audit.go`; `ApproveChangeRequest` in
  `internal/application/change_request.go`.
- **Impact:** In a protected environment the audit log can't tell that a flag change came from a key or an AI tool
  without tracing it back to the request's own event.
- **Fix:** Store the key or MCP source on the request and put it on the applied events.

### ISS-119 · Unverified sign-ups hold their email and are never purged

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A sign-up that is never verified keeps its user, personal organization, membership and audit event for
  good, and its email stays taken.
- **Where:** `SignUp` in `internal/application/auth.go`; `createUser` in `internal/core/service/auth.go`.
- **Impact:** Anyone can register someone else's address, 10 a minute per IP. The owner's own sign-up then answers
  `409`, and they must use forgot password or Google. Rows also grow with every abandoned sign-up.
- **Fix:** Purge accounts that were never verified after a few days, alongside the purges of ISS-066 and ISS-080.

### ISS-124 · `GET /projects/access` returns every project unpaged

**Type:** Debt · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The route returns the caller's access to every project at once, each with its roles and all its policy
  documents, and the web app calls it to decide what to show.
- **Where:** `AuthorizationDomainService.ListProjectAccess` in `internal/core/service/authorization.go`;
  `AccessRepository.FindAccess`.
- **Impact:** For an organization owner or admin the response grows with every project in their organizations.
- **Fix:** Page it, or return only the decisions the page needs.
- **Notes:** The README documents it as unpaged.

### ISS-128 · Public routes are listed in config, apart from the routes

**Type:** Debt · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The paths that skip authentication are the `api.whitelisted_path` list, repeated in both config files,
  while the routes are in `routes.go`. An `API_WHITELISTED_PATH` override replaces the whole list.
- **Where:** `AuthMiddleware` in `internal/adapter/inbound/rest/middleware.go`; `config-dev.yaml` and
  `config-prod.yaml`.
- **Impact:** A new public route needs three edits, and a partial override turns sign-in or the OAuth endpoints into
  `401`s. It fails closed, since handlers still need a user.
- **Fix:** Mark public routes where they are registered and drop the config key.

### ISS-132 · Deleted roles and memberships leave their rows behind forever

**Type:** Gap · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-15

- **Problem:** Deleting a role soft-deletes its `role_policies` rows, and leaving and rejoining a project adds a new
  `project_members` row beside the soft-deleted one. Nothing ever purges soft-deleted rows.
- **Where:** `RoleRepository.Delete` in `internal/adapter/outbound/postgres/role_repository.go`;
  `AccessRepository.DeleteMember` and `CreateMember` in `access_repository.go`.
- **Impact:** Storage and index growth only. Every query filters on `is_deleted`, so nothing reads the old rows.
- **Fix:** Decide how long soft-deleted rows are kept, then purge them on a schedule.

### ISS-133 · A raised change request's new rules have no ids

**Type:** Gap · **Area:** server/change-requests · **Severity:** Low · **Status:** Open · **Found:** 2026-11-15

- **Problem:** A flag request stores the rules as sent, so a rule sent without `id` is stored with `"id": ""`. The
  flag gets a new id for it only when the request is applied (`validateRules` in `internal/core/service/flag.go`).
- **Where:** `FlagApplicationService.CreateFlag` and `UpdateFlag` in `internal/application/flag.go`, which copy
  `command.Rules` into the request; `app/utils/change-requests.ts` in `control-plane-client`, which invents
  `new-<index>` placeholders.
- **Impact:** A reviewer can't tie a new rule in a pending request to the rule the flag ends up with, and the
  client's comparison keys new rules by position.
- **Fix:** Assign ids to new rules when the request is raised, and apply them as stored.

### ISS-134 · `DELETE /me` can outlast the transaction timeout for a user in many organizations

**Type:** Gap · **Area:** server/account · **Severity:** Low · **Status:** Open · **Found:** 2026-11-15

- **Problem:** `DELETE /me` runs in one transaction, which `database.transaction_timeout` caps at 1 second. For each
  organization the user is in, it runs a lock, two owner reads, and then either the organization's delete or the
  leave and its audit events.
- **Where:** `AccountApplicationService.DeleteAccount` in `internal/application/account.go`.
- **Impact:** A user in many organizations, or one far from the database, gets
  `503 the database is busy, try again later` every time and can't delete their account.
- **Fix:** Batch the per-organization reads and writes, as organization delete batches its projects' rows, so the
  statement count doesn't grow with the number of organizations.

### ISS-136 · The invitation role check costs the inviter's whole access times the environments

**Type:** Security · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-11-15

- **Problem:** Before checking any role, `GET .../invitations/roles` and `POST .../invitations` evaluate the inviter's
  own statements on every environment, and `maxRoleCheckTests` doesn't count that work.
- **Where:** `allowedResources(ctx, inviter.Documents, ...)` in `InvitationDomainService.ListRoles` and
  `checkGrantable`, `internal/core/service/invitation.go`.
- **Impact:** A member who isn't an owner and holds 10 roles of 10 full-size policies makes each request cost their
  patterns times the environments: estimated at about 8 million tests, or 0.7 seconds of CPU, in 200 environments.
- **Fix:** Bound environments per project (FEAT-008) and requests per user (ISS-105), or evaluate the inviter only on
  the resources the page's roles grant.
- **Notes:** Extrapolated from the ISS-094 timings (one role of 4,000 patterns in 200 environments takes about 80 ms),
  not measured.

### ISS-137 · A name chosen at sign-up outlives the owner taking the address over

**Type:** Security · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-15

- **Problem:** Someone can sign up with another person's address and a lure as the name. When the real owner takes the
  account over by resetting its password or by a first Google sign-in, both of which verify it, the name stays. Mail
  to the now verified address greets by it.
- **Where:** `AuthDomainService.ResetPassword` and the unverified-account case of `findOrCreateByIdentity` in
  `internal/core/service/auth.go`; `userAddress` in `internal/adapter/outbound/mailer/mailer.go`.
- **Impact:** Anyone can then trigger `POST /forgot-password` for that address, and the reset email greets the owner
  with the lure. The owner sees the name in Profile and can change it.
- **Fix:** Clear or reset the name when a takeover verifies an account, or greet only by a name set after verification.
- **Notes:** ISS-102 keeps the name out of mail while the address is unverified.

### ISS-140 · The segments list sends every expression, which its table doesn't show

**Type:** Debt · **Area:** server/segments · **Severity:** Low · **Status:** Open · **Found:** 2026-11-17

- **Problem:** `GET /projects/:projectKey/segments` answers each segment's `expression` and `version`. The segments
  table shows name, key, description and update time, and the flag form's rule editor reads only `key` and `name`.
- **Where:** `newSegmentResponse` in `internal/adapter/inbound/rest/handlers/segment.go`; `segments.vue`,
  `FlagRulesField.vue` and `ChangeRequestChanges.vue` in the client.
- **Impact:** Every editable flag form loads every segment's expression. Cost grows with segment count and size.
- **Fix:** Answer a short form from the list and add `GET .../segments/:segmentId` for `SegmentModal`, which reuses
  the row today.
- **Notes:** The flags list got the same treatment on 2026-11-17.

### ISS-141 · The change requests list sends full change payloads

**Type:** Debt · **Area:** server/change-requests · **Severity:** Low · **Status:** Open · **Found:** 2026-11-17

- **Problem:** `GET /projects/:projectKey/change-requests` answers each request's whole `change`, including rules of
  up to 64 KB a flag and segment expressions. The table reads a few fields, and the flag page's pending list reads
  only `id`, `type`, `target_name` and the flag keys.
- **Where:** `ChangeRequestHandler.List` in `internal/adapter/inbound/rest/handlers/change_request.go`;
  `change-requests.vue` and `pendingChangeRequestsQuery` (all pending pages) in the client.
- **Impact:** Opening a flag in an environment with many pending requests downloads every pending change in full.
- **Fix:** Answer a short form from the list. The detail view already has `GET .../change-requests/:changeRequestId`,
  but `change-requests.vue` passes the row as its initial data.

### ISS-142 · An attribute's segments list sends expressions the client doesn't read

**Type:** Debt · **Area:** server/attributes · **Severity:** Low · **Status:** Open · **Found:** 2026-11-17

- **Problem:** `GET .../attributes/:attributeId/segments` answers full segments with `expression`, but
  `AttributeSegments.vue` reads only `id`, `key` and `name`.
- **Where:** `ContextAttributeHandler.ListSegments` in `internal/adapter/inbound/rest/handlers/context_attribute.go`.
- **Impact:** Small today: one attribute's segments per open modal.
- **Fix:** Answer `{id, key, name}` refs, as `GET .../segments/:segmentId/flags` does for flags. The server still reads
  the expression to confirm the match with `Inspect`.

## Resolved

| ID      | Title                                                                                      | Resolution                                     | Date       |
|---------|--------------------------------------------------------------------------------------------|------------------------------------------------|------------|
| ISS-139 | Change requests shows its empty state while a status is still loading                      | Fixed                                          | 2026-11-17 |
| ISS-138 | Compare counts a start time that has already passed as a change                            | Fixed                                          | 2026-11-17 |
| ISS-101 | A replayed OAuth refresh token doesn't revoke its grant                                    | Fixed                                          | 2026-11-15 |
| ISS-102 | Emails carry caller-chosen text to people who never signed up                              | Fixed                                          | 2026-11-15 |
| ISS-096 | A segment can change under a pending flag request that names it                            | Fixed                                          | 2026-11-15 |
| ISS-094 | The invitation role check costs seconds of CPU per role in a large project                 | Fixed                                          | 2026-11-15 |
| ISS-131 | Archive and unarchive answer with no data                                                  | Fixed                                          | 2026-11-15 |
| ISS-107 | Patching a flag to the values it already has records an event                              | Fixed                                          | 2026-11-15 |
| ISS-098 | `POST /me/totp/enable` doesn't count wrong codes                                           | Fixed                                          | 2026-11-15 |
| ISS-097 | The Docker image runs on the repository's dev secrets under `GO_ENV=dev`                   | Fixed                                          | 2026-11-15 |
| ISS-135 | The client type check fails on the session config in `nuxt.config.ts`                      | Fixed                                          | 2026-11-15 |
| ISS-130 | An accept that times out on a lock says the user is already a member                       | Fixed                                          | 2026-11-15 |
| ISS-127 | An unused table and three unused mappers remain                                            | Fixed                                          | 2026-11-15 |
| ISS-125 | MCP tool calls drop the caller's request context                                           | Fixed                                          | 2026-11-15 |
| ISS-120 | The flag list has no index for its pagination                                              | Fixed                                          | 2026-11-15 |
| ISS-117 | `cmd/migrate` can only roll back every migration                                           | Fixed                                          | 2026-11-15 |
| ISS-116 | `/healthz` answers OK when the database is unreachable                                     | Fixed                                          | 2026-11-15 |
| ISS-108 | Setting an organization member's role to the one they hold records a role change           | Fixed                                          | 2026-11-15 |
| ISS-129 | The image installs `shadow` for a group the user already has                               | Fixed                                          | 2026-11-15 |
| ISS-118 | An empty `api.proxy.secret` starts without a warning                                       | Fixed                                          | 2026-11-15 |
| ISS-106 | Approving a flag update whose `starts_at` is `0001-01-01T00:00:00Z` answers 500            | Fixed                                          | 2026-11-15 |
| ISS-104 | Id lists in request bodies have no length cap                                              | Fixed                                          | 2026-11-15 |
| ISS-099 | `POST /sign-in/google` has no rate limit                                                   | Fixed                                          | 2026-11-15 |
| ISS-095 | A flag rule value has no size limit                                                        | Fixed                                          | 2026-11-15 |
| ISS-109 | The mailer refuses SMTP servers that don't offer AUTH                                      | Fixed                                          | 2026-11-15 |
| ISS-115 | No statement or request timeout bounds database work                                       | Fixed                                          | 2026-11-15 |
| ISS-123 | Batch writes run one statement per item                                                    | Fixed                                          | 2026-11-15 |
| ISS-122 | Segment and attribute usage checks scan every flag's rules                                 | Fixed                                          | 2026-11-15 |
| ISS-126 | Verifying an email rewrites the whole user row                                             | Fixed                                          | 2026-11-15 |
| ISS-121 | Change request and role lookups scan without an index                                      | Fixed                                          | 2026-11-15 |
| ISS-111 | A join racing a removal or an organization delete leaves an orphan membership              | Fixed                                          | 2026-11-15 |
| ISS-110 | A deadlock answers 500                                                                     | Fixed                                          | 2026-11-15 |
| ISS-093 | Invitation emails have no send limit                                                       | Fixed                                          | 2026-11-14 |
| ISS-092 | Several pending change requests can target one flag, and only one of them can apply        | Fixed                                          | 2026-11-11 |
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
