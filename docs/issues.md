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

### ISS-093 · Invitation emails have no send limit

**Type:** Security · **Area:** server/invitations · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `POST /projects/:projectKey/invitations` and `POST /organizations/:orgKey/invitations` send an email on
  every call, with no limit per inviter or per address. Inviting an address again revokes the pending invitation and
  sends a new email.
- **Where:** The two routes in `internal/adapter/inbound/rest/routes.go`; `InvitationDomainService.Invite` and
  `OrganizationInvitationDomainService.Invite` in `internal/core/service/`.
- **Impact:** Any verified user can loop invitations from their own project to flood one inbox, or many, from Beacon's
  sender address, which also puts the sending domain's reputation at risk.
- **Fix:** Limit invitation emails per inviter and per recipient, as ISS-049 did for password reset emails.
- **Notes:** The email quotes names the inviter chose (ISS-102).

### ISS-094 · Policies per role and roles per member have no cap

**Type:** Security · **Area:** server/authorization · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A policy document is capped at 20 statements of 20 actions and 20 resources, but nothing caps the
  policies on a role or the roles on a member. The invitation role check tests every catalog action on every
  environment against every statement, so its work has no bound.
- **Where:** `RoleDomainService.checkPolicies` in `internal/core/service/role.go`, `MemberDomainService.SetRoles` in
  `member.go`, `grantable` and `InvitationDomainService.ListRoles` in `invitation.go`, and `accessSelect` in
  `internal/adapter/outbound/postgres/access_repository.go`.
- **Impact:** A user can build roles of many full-size policies in their own project, then call
  `GET .../invitations/roles` as a non-owner, such as a project key with `member:invite`. Each role costs seconds of
  CPU, a page holds up to 100, and the loop ignores a cancelled request, so a few requests occupy every core. Every
  guarded request by a member holding such roles also loads all those documents.
- **Fix:** Cap `policy_ids` per role and `role_ids` per member, and stop `grantable` when the request is cancelled.
- **Notes:** Timed on a copy of the loop, not a running server: about 2.5 seconds for one role of 10 full policies in
  a project of 200 environments. FEAT-008 will cap environments on the hosted plan.

### ISS-095 · A flag rule value has no size limit

**Type:** Security · **Area:** server/flags · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `validateFlagValue` checks that a value is JSON of the flag's type but not its size, so one flag can
  hold close to the 1 MiB body limit, and every list returns full rows.
- **Where:** `validateFlagValue` and `validateRules` in `internal/core/service/flag.go`;
  `FlagRepository.FindByEnvironment` and `FindComparison`, `FlagVersionRepository.FindByFlag` and
  `ChangeRequestRepository.FindPageByProject` in `internal/adapter/outbound/postgres/`.
- **Impact:** 100 such flags make `GET .../flags?limit=100` read and encode about 100 MiB per request, and compare
  doubles it, so a few parallel requests can exhaust a small instance. Every PUT also keeps a full snapshot in
  `flag_versions` for good.
- **Fix:** Cap a rule value, such as at 32 KiB, and the total size of a flag's rules.

### ISS-096 · A segment can change under a pending flag request that names it

**Type:** Security · **Area:** server/change-requests · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A segment edit needs approval only when a saved flag in a protected environment uses the segment. A
  pending flag request that adds `in segment "s"` doesn't count, and approval checks only that the segment exists, so
  the segment can be rewritten between review and approval.
- **Where:** `SegmentDomainService.ProtectedEnvironments` in `internal/core/service/segment.go` and
  `FlagDomainService.checkSegments` in `flag.go`.
- **Impact:** A member with `flag:update` and `segment:manage`, which the built-in `EDITOR` has, raises a production
  flag request targeting a segment of one tester, widens the segment to everyone with a direct `PUT`, and the approval
  ships that audience.
- **Fix:** Store the versions of the segments a request refers to when it is raised, and fail approval when one
  changed.
- **Notes:** The README says a pending flag request doesn't count as using a segment, but not this result. A
  `FLAG_PROMOTE` request has the same gap for the source flag's `tags` and `temporary`, which are read at approval and
  don't bump `version`.

### ISS-097 · The Docker image runs on the repository's dev secrets under `GO_ENV=dev`

**Type:** Security · **Area:** infra · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The image copies `config-dev.yaml`, whose JWT secrets, TOTP key and proxy secret are in the repository
  and pass config validation, and sets `API_SERVER_ADDR=0.0.0.0`. Started with `GO_ENV=dev`, as the README's
  `docker run` example is, it listens on every interface with them.
- **Where:** `control-plane-server/Dockerfile` (`COPY control-plane-server/config-*.yaml`), `config-dev.yaml`, and
  `validate` in `internal/config/config.go`.
- **Impact:** Anyone who can reach such a deployment can sign an access token for any user, and send
  `X-Beacon-Proxy-Secret` to pick the IP their rate limit counts. Only deployments that run `GO_ENV=dev` without
  overriding the secrets are affected.
- **Fix:** Refuse to start on the dev secrets when the address isn't loopback, or leave `config-dev.yaml` out of the
  image.

### ISS-098 · `POST /me/totp/enable` doesn't count wrong codes

**Type:** Security · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Sign-in, `disable` and `DELETE /me` stop after 5 wrong codes, but `enable` checks a code without
  counting, and a setup that was started but never confirmed doesn't expire.
- **Where:** `TotpDomainService.Enable` in `internal/core/service/totp.go`; `UserTotpRepository.UpsertPending`.
- **Impact:** Someone holding a stolen access token for an account with an abandoned setup can try every 6-digit code,
  turn TOTP on and receive the recovery codes. The owner never saved that secret, so they are locked out: nothing turns
  TOTP off without a code.
- **Fix:** Count wrong codes on `enable` in `failed_totp_attempts`, and refuse a pending setup older than a few
  minutes.

### ISS-099 · `POST /sign-in/google` has no rate limit

**Type:** Security · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The route isn't under `authLimit`, and a token with Google's issuer, the public client id and a bad
  signature makes the verifier fetch Google's signing keys again: go-oidc refetches on every signature miss.
- **Where:** The route in `internal/adapter/inbound/rest/routes.go`; `googleidentity.New` in
  `internal/adapter/outbound/googleidentity/googleidentity.go`.
- **Impact:** An unauthenticated client can make the server call Google once per request and hold each request for
  that round trip.
- **Fix:** Put `authLimit` on the route.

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

### ISS-101 · A replayed OAuth refresh token doesn't revoke its grant

**Type:** Security · **Area:** server/oauth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Refreshing overwrites the grant's refresh token hash, so a token used a second time only answers
  `invalid_grant`. OAuth 2.1 expects the reuse of a rotated token to revoke the grant.
- **Where:** `OAuthDomainService.Refresh` in `internal/core/service/oauth.go`; `OAuthGrantRepository.Rotate`.
- **Impact:** When a stolen refresh token is used before the real client's, the thief keeps a working grant until the
  user disconnects the app, and the client sees only a failed refresh.
- **Fix:** Keep the previous hash on the grant and revoke the grant when it is presented.

### ISS-102 · Emails carry caller-chosen text to people who never signed up

**Type:** Security · **Area:** server/mail · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The verification email greets its recipient by the `name` given at sign-up, and invitation emails
  quote the inviter's, project's, organization's and role's names: each up to 255 characters of the caller's choosing.
- **Where:** `message` and the email builders in `internal/adapter/outbound/mailer/mailer.go`, and
  `templates/email.html`.
- **Impact:** `POST /sign-up` with someone else's address, or an invitation, delivers the sender's wording from
  Beacon's own address, which suits phishing. The template escapes HTML, so only text gets through.
- **Fix:** Leave the name out of mail to an unverified address, and shorten or drop the names in invitation emails.
- **Notes:** ISS-093 covers how many of these one user can send.

### ISS-103 · The invitation role check skips environments that don't exist yet

**Type:** Security · **Area:** server/invitations · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `grantable` tests a role on `project/<key>/environment/*` and on each existing environment, so a
  statement naming an environment that isn't created yet, or a glob such as `dev-*`, is never compared with the
  inviter's own access to it.
- **Where:** `grantable` in `internal/core/service/invitation.go`; `actionResources` in `policy.go`.
- **Impact:** A member with `member:invite` can invite with a role that allows `flag:*` on `production` before
  `production` exists; once it is created the invitee can change its flags and the inviter can't. The README says an
  invitation can't give more than its inviter has.
- **Fix:** Also test the environment patterns that the role's and the inviter's statements name.

### ISS-104 · Id lists in request bodies have no length cap

**Type:** Security · **Area:** server/validation · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `role_ids`, `policy_ids` and `action_ids` are checked for duplicates by comparing each id with all
  those before it, with no limit on the list, before any lookup.
- **Where:** `checkIds` and `checkFound` in `internal/core/service/role.go`; their callers in `member.go`, `role.go`
  and `api_key.go`.
- **Impact:** One `POST .../roles` with 150,000 distinct `policy_ids`, which fits the 1 MiB body, costs seconds of CPU
  before it answers `400`.
- **Fix:** Refuse lists longer than a small cap.
- **Notes:** Flag lists are already capped at 100.

### ISS-105 · Signed-in routes have no request limit

**Type:** Gap · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Only `/evaluate`, sign-up, sign-in, the code step, forgot password and client registration are rate
  limited. Every route behind a session or an API key, `POST /mcp` included, takes unlimited requests.
- **Where:** `RegisterRoutes` in `internal/adapter/inbound/rest/routes.go`.
- **Impact:** One session or key can keep the 10-connection pool and the CPU busy for every tenant. It is what makes
  ISS-094, ISS-095 and ISS-098 cheap to repeat.
- **Fix:** A per-user or per-key limit on authenticated routes.

### ISS-106 · Approving a flag update whose `starts_at` is `0001-01-01T00:00:00Z` answers 500

**Type:** Bug · **Area:** server/change-requests · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A change request stores `starts_at` as a `*time.Time` with `omitzero`, which drops a pointer to the zero
  time, and applying the request then dereferences `nil`. It should apply as the same PUT does in an unprotected
  environment.
- **Repro:** In a protected environment, `PUT .../flags/:flagId` with `"starts_at": "0001-01-01T00:00:00Z"` answers
  `202`; `POST .../change-requests/:changeRequestId/approve` then answers `500` every time.
- **Where:** `ChangeRequestChangeEntity` in `internal/adapter/outbound/postgres/entity.go`; `applyChange` in
  `internal/application/flag.go`.
- **Impact:** The request can only be closed. A `FLAG_CREATE` with that `starts_at` starts at approval time instead.
- **Fix:** Use `omitempty` on the two time pointers.

### ISS-107 · Patching a flag to the values it already has records an event

**Type:** Bug · **Area:** server/flags · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `PATCH .../flags/:flagId` doesn't compare the patch with the stored flag, so a patch that changes
  nothing still writes the row and an audit event. It should change and record nothing, as a repeated archive does.
- **Repro:** Send `PATCH .../flags/:flagId {"enabled": true}` twice: the audit log shows two `flag.enabled` events. In
  a protected environment the second raises a `FLAG_PATCH` request that changes nothing.
- **Where:** `applyPatch` in `internal/application/flag.go`; `FlagDomainService.CheckPatch`.
- **Impact:** The audit log shows changes that didn't happen, and the empty request blocks other requests on the flag
  until someone resolves it.
- **Fix:** Drop the fields that equal the stored values, and return early when none is left.

### ISS-108 · Setting an organization member's role to the one they hold records a role change

**Type:** Bug · **Area:** server/organizations · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `SetRole` has no check for an unchanged role, so it updates the row and the audit log gets an
  `organization_member.role_changed` event. It should return the member without writing.
- **Repro:** `PUT /organizations/:orgKey/members/:userId {"role": "MEMBER"}` for a `MEMBER` answers `200` and adds the
  event.
- **Where:** `OrganizationMemberDomainService.SetRole` in `internal/core/service/organization_member.go`;
  `SetOrganizationMemberRole` in `internal/application/organization_member.go`.
- **Impact:** The organization audit log shows role changes that didn't happen.
- **Fix:** Return early when the role is unchanged.

### ISS-109 · The mailer refuses SMTP servers that don't offer AUTH

**Type:** Bug · **Area:** server/mail · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `Mailer.send` fails unless the server advertises `AUTH`, and always authenticates. `mail.username` and
  `mail.password` aren't required, and the README describes them as "if the server needs them".
- **Repro:** Point `mail.host` at a relay that doesn't advertise `AUTH` and sign up: the log shows
  `smtp: server doesn't support AUTH` and no email arrives.
- **Where:** `Mailer.send` in `internal/adapter/outbound/mailer/mailer.go`.
- **Impact:** A self-hosted install behind an internal relay, or a local test without credentials, can't send mail.
- **Fix:** Skip `AUTH` when `mail.username` is empty.

### ISS-110 · A deadlock answers 500

**Type:** Bug · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Some flows lock the same rows in opposite orders, and `translate` has no case for Postgres's deadlock
  error (`40P01`), so the transaction Postgres aborts answers `500` instead of a `409`.
- **Repro:** Promote flags `[b, a]` into an environment while archiving the same two flags there; or approve a change
  request while its project is being deleted. Neither was run; the lock orders are read from the code.
- **Where:** `FlagDomainService.Promote` writes in request order while `FlagRepository.LockByIds` orders by id;
  `ApproveChangeRequest` locks the request then the flags while `ProjectDomainService.Delete` and
  `EnvironmentDomainService.Delete` write flags then requests; `OrganizationRepository.LockOwners` has no `ORDER BY`;
  `translate` in `internal/adapter/outbound/postgres/postgres.go`.
- **Impact:** Rare, and the loser rolls back cleanly, but its caller sees "internal server error" for a conflict.
- **Fix:** Lock promoted flags by id first, delete change requests before flags, order `LockOwners`, and map `40P01`
  to a conflict.

### ISS-111 · A join racing a removal or an organization delete leaves an orphan membership

**Type:** Bug · **Area:** server/members · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Accepting an invitation doesn't lock a row that removing the member or deleting the organization also
  locks, so both can commit. The result is a project member with no organization membership, or a live member of a
  deleted organization.
- **Repro:** Accept a project invitation while an admin removes that user from the organization; or accept an `OWNER`
  organization invitation while the organization is being deleted. Neither was run; the window is milliseconds.
- **Where:** `InvitationDomainService.Accept` (`CreateMemberIfAbsent` doesn't lock the row it finds),
  `OrganizationMemberDomainService.Remove`, `OrganizationInvitationDomainService.Accept`,
  `OrganizationDomainService.Delete`, and `OrganizationRepository.LockOwnersByUser`, which doesn't skip deleted
  organizations.
- **Impact:** The orphan project member has no access but is listed, and gets the role back on rejoining. The orphan
  owner's `DELETE /me` answers `404` from then on, because it tries to delete the deleted organization.
- **Fix:** Lock the organization row in both accepts, in the removal and in the delete.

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

### ISS-115 · No statement, lock or request timeout bounds database work

**Type:** Gap · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The pool sets no `statement_timeout`, `lock_timeout` or `idle_in_transaction_session_timeout`, and the
  60-second write timeout doesn't cancel a handler, so a slow or blocked query holds its connection until it ends.
- **Where:** `NewPool` in `internal/adapter/outbound/postgres/postgres.go`; `App.Run` in `cmd/init.go`.
- **Impact:** The pool has 10 connections, so ten slow queries stall every request, and the slow-query log reports
  them only afterwards.
- **Fix:** Set the three timeouts through the pool's runtime parameters, or give each request a deadline.

### ISS-116 · `/healthz` answers OK when the database is unreachable

**Type:** Gap · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `GET /healthz` returns a fixed `200`, and the pool is pinged only at startup.
- **Where:** `Health` in `internal/adapter/inbound/rest/handlers/health.go`.
- **Impact:** A host's health check keeps sending traffic to an instance whose every request fails.
- **Fix:** Ping the pool with a short timeout, or add a readiness route that does.

### ISS-117 · `cmd/migrate` can only roll back every migration

**Type:** Gap · **Area:** server/migrations · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `-down` runs every down migration. There is no way to step back one, go to a version, or clear a dirty
  state.
- **Where:** `cmd/migrate/main.go`.
- **Impact:** Undoing the last migration means dropping the whole schema and its data, and a failed migration needs
  `schema_migrations` fixed by hand.
- **Fix:** Add `-steps` and `-force` flags.

### ISS-118 · An empty `api.proxy.secret` starts without a warning

**Type:** Gap · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Without the proxy secret, Beacon counts every browser's request as the web app server's address, and
  `config-prod.yaml` leaves the secret empty. Startup warns about an empty Google client id but not about this.
- **Where:** `ClientIpExtractor` in `internal/adapter/inbound/rest/middleware.go`; `NewApp` in `cmd/init.go`.
- **Impact:** All users share the 10-a-minute auth limit and one per-IP sign-in count, so normal traffic locks people
  out, and nothing in the log says why.
- **Fix:** Warn at startup when the secret is empty.

### ISS-119 · Unverified sign-ups hold their email and are never purged

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A sign-up that is never verified keeps its user, personal organization, membership and audit event for
  good, and its email stays taken.
- **Where:** `SignUp` in `internal/application/auth.go`; `createUser` in `internal/core/service/auth.go`.
- **Impact:** Anyone can register someone else's address, 10 a minute per IP. The owner's own sign-up then answers
  `409`, and they must use forgot password or Google. Rows also grow with every abandoned sign-up.
- **Fix:** Purge accounts that were never verified after a few days, alongside the purges of ISS-066 and ISS-080.

### ISS-120 · The flag list has no index for its pagination

**Type:** Debt · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Flag lists filter by `environment_id` and page by `id`, but `flags` has only its primary key and the
  unique `(environment_id, key)` index, so each page reads every flag in the environment and sorts them.
- **Where:** `FlagRepository.FindByEnvironment` and `FindComparison`; `migrations/000010_flags.up.sql`.
- **Impact:** The main list and the compare page slow down as an environment's flags grow.
- **Fix:** Index `flags (environment_id, id) WHERE NOT is_deleted`.

### ISS-121 · Change request and role lookups scan without an index

**Type:** Debt · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Three queries have no index for their filter. `FindPending` walks every change request the project
  ever had on each raise, `DeleteByEnvironment` filters `change_requests` by `environment_id` alone, and the
  role-in-use check filters `invitations` by `role_id`.
- **Where:** `ChangeRequestRepository.FindPending` and `DeleteByEnvironment`; `RoleRepository.IsInUse`;
  `migrations/000030_change_requests.up.sql` and `000005_invitations.up.sql`.
- **Impact:** Every flag write in a protected environment gets slower as resolved requests pile up, while holding the
  environment lock. The other two scan a whole table on each environment or role delete.
- **Fix:** Index `change_requests (project_id, environment_id) WHERE status = 'PENDING' AND NOT is_deleted`, add
  `project_id` to `DeleteByEnvironment`, and index `invitations (role_id)` for pending rows.

### ISS-122 · Segment and attribute usage checks scan every flag's rules

**Type:** Debt · **Area:** server/segments · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Finding the flags that use a segment or an attribute runs `strpos` over each rule's expression in every
  flag of the project's environments, then parses the matches again in Go, 100 rows at a time.
- **Where:** `FlagRepository.FindBySegmentText` and `FindByAttributeText`; `SegmentDomainService.environmentsUsing`;
  `ContextAttributeDomainService.ListFlags`.
- **Impact:** Each segment edit in a project with a protected environment, and each segment delete, does this while
  holding the segment's lock, which blocks flag saves that name the segment.
- **Fix:** Record the segments and attributes a flag refers to when it is saved, in a table or column that can be
  indexed.

### ISS-123 · Batch writes run one statement per item

**Type:** Debt · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** Promote runs about six statements per flag for up to 100 flags, attribute import inserts up to 500
  attributes one at a time, an API key adds one scope per statement, and deleting an organization runs 11 statements
  per project.
- **Where:** `FlagDomainService.checkPromote` and `writePromoted`; `ContextAttributeDomainService.Import`;
  `ApiKeyDomainService.Create`; `ProjectDomainService.DeleteByOrganization`.
- **Impact:** Latency only, since all are bounded: a 100-flag promote is about 600 round trips in one transaction that
  holds its locks throughout.
- **Fix:** Multi-row statements through `unnest`, as `SetMemberRoles` uses, and one segment lookup for all promoted
  flags.

### ISS-124 · `GET /projects/access` returns every project unpaged

**Type:** Debt · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The route returns the caller's access to every project at once, each with its roles and all its policy
  documents, and the web app calls it to decide what to show.
- **Where:** `AuthorizationDomainService.ListProjectAccess` in `internal/core/service/authorization.go`;
  `AccessRepository.FindAccess`.
- **Impact:** For an organization owner or admin the response grows with every project in their organizations.
- **Fix:** Page it, or return only the decisions the page needs.
- **Notes:** The README documents it as unpaged. ISS-094 multiplies its cost.

### ISS-125 · MCP tool calls drop the caller's request context

**Type:** Debt · **Area:** server/mcp · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** A tool call runs its route on a new background context, so a client that disconnects doesn't cancel the
  route's queries.
- **Where:** `routes.call` in `internal/adapter/inbound/mcp/server.go`.
- **Impact:** Abandoned tool calls run to the end and hold a pool connection meanwhile.
- **Fix:** Derive the inner request's context from the tool handler's.

### ISS-126 · Verifying an email rewrites the whole user row

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** To set `email_verified_at`, `VerifyEmail` reads the user and writes back its name, email, image,
  `locked_until` and `is_deleted` too, with no version check.
- **Where:** `AuthDomainService.VerifyEmail` in `internal/core/service/auth.go`; `UserRepository.Update`, which has no
  other caller.
- **Impact:** A write to any of those columns between the read and the update would be undone. An unverified user has
  no session, so nothing realistic races it today, but the next caller of `Update` inherits the hazard.
- **Fix:** Replace it with one statement that sets `email_verified_at` where it is null.

### ISS-127 · An unused table and three unused mappers remain

**Type:** Debt · **Area:** server/db · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** `organization_attributes` is created by a migration and documented in the data model, but no code reads
  or writes it. `toActionEntity`, `toRolePolicyEntity` and `toMemberRoleEntity` are never called.
- **Where:** `migrations/000014_organization_attributes.up.sql` and `docs/data-model.jdl`;
  `internal/adapter/outbound/postgres/mapper.go`.
- **Impact:** A reader takes the table for a working feature. FEAT-008 puts plan limits in config, not here.
- **Fix:** Drop the table and its entity, or name the roadmap item that needs it, and delete the mappers.

### ISS-128 · Public routes are listed in config, apart from the routes

**Type:** Debt · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The paths that skip authentication are the `api.whitelisted_path` list, repeated in both config files,
  while the routes are in `routes.go`. An `API_WHITELISTED_PATH` override replaces the whole list.
- **Where:** `AuthMiddleware` in `internal/adapter/inbound/rest/middleware.go`; `config-dev.yaml` and
  `config-prod.yaml`.
- **Impact:** A new public route needs three edits, and a partial override turns sign-in or the OAuth endpoints into
  `401`s. It fails closed, since handlers still need a user.
- **Fix:** Mark public routes where they are registered and drop the config key.

### ISS-129 · The image installs `shadow` for a group the user already has

**Type:** Debt · **Area:** infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-11

- **Problem:** The Dockerfile installs the `shadow` package only to run `usermod -a -G 1000 beacon`, but `adduser -D`
  has already made `beacon`'s own group with that id.
- **Where:** `control-plane-server/Dockerfile`.
- **Impact:** Two extra layers and a set of account tools in the runtime image, for no effect.
- **Fix:** Remove both lines.
- **Notes:** Read from the Dockerfile; the image wasn't built to confirm the group id.

## Resolved

| ID      | Title                                                                                      | Resolution                                     | Date       |
|---------|--------------------------------------------------------------------------------------------|------------------------------------------------|------------|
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
