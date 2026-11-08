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
  lands on `/login`.

### ISS-066 · Per-IP sign-in counters are never purged

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-06

- **Problem:** Each IPv4 address or IPv6 /64 that signs in or fails a sign-in leaves a `failed_sign_in_attempts:<ip>`
  row in `user_metadata` for that account. A right password sets it to `0`, and nothing deletes it.
- **Where:** `countSignInAttempt` and `resetAttempts` in `internal/core/service/auth.go`.
- **Impact:** Rows grow with the networks each account has seen. Normal users add a few; an attacker rotating
  addresses adds one per address per targeted account.
- **Fix:** Purge rows older than the 15-minute window on a schedule.

### ISS-075 · Text with a NUL character answers 500

**Type:** Bug · **Area:** server · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** A `\u0000` in a stored text field reaches Postgres, which refuses it (`SQLSTATE 22021`, or `22P05` in
  JSONB), so the route answers `500` instead of `400`. A NUL in a path key answers `500` instead of `404`.
- **Repro:** `PUT /me` with `{"name": "a\u0000b"}`, or `GET /projects/%00`.
- **Where:** `validateName` and `validateKey` in `internal/core/service/project.go` check only emptiness and length,
  and descriptions, flag rule values and expressions, attribute allowed values and segment expressions aren't checked.
  Environment names, attribute paths and flag tags already answer `400` through their patterns.
- **Impact:** Nothing leaks, but anyone can write `ERROR` lines on demand, without signing in through `POST /sign-up`.
- **Fix:** Reject NUL, and probably other control characters, in the shared text checks and in path keys.
- **Notes:** Names also accept newlines and right-to-left overrides. Found in an `e2e-backend` run. Same class as
  ISS-041 and ISS-052.

### ISS-076 · Invalid UTF-8 in a flag rule value answers 500

**Type:** Bug · **Area:** server/flags · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** A rule `value` holding bytes that aren't UTF-8 is stored as sent, Postgres refuses it
  (`SQLSTATE 22021`), and the flag routes answer `500` instead of `400`. String fields are safe, since Go's JSON
  decoder replaces bad bytes with U+FFFD.
- **Repro:** `POST .../flags` with `curl --data-binary` and a `JSON` flag whose rule value is `{"a": "caf\xe9"}`, with
  `\xe9` as the raw byte.
- **Where:** `validateFlagValue` in `internal/core/service/flag.go`: `json.Unmarshal` accepts invalid UTF-8 and
  `json.Compact` keeps the raw bytes.
- **Impact:** Only crafted requests hit it; each one writes an `ERROR` line.
- **Fix:** Reject a value that isn't valid UTF-8.
- **Notes:** Related to ISS-075. Other `json.RawMessage` request fields, such as `rollout`, weren't checked.

### ISS-077 · Descriptions have no length limit

**Type:** Gap · **Area:** server · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** Names stop at 255 characters, but descriptions on projects, environments, flags, attributes, roles and
  policies are unchecked `TEXT`: a 1 MB project description was accepted. Only the 1 MiB body limit bounds them.
- **Where:** The create and update methods that take a `description` in `internal/core/service/`; the server README
  names no limit.
- **Impact:** Any member who can write a resource can store about a megabyte in each row, and every list that row
  appears in carries it.
- **Fix:** Pick a cap and check it in the services and the client forms.

### ISS-078 · An expiring API key can create a key that never expires

**Type:** Security · **Area:** server/api-keys · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** A project key with `api_key:create` is checked against its own scopes when it creates a key, but not
  against its own `expires_at`, so a key that expires tomorrow can create one with no `expires_at`.
- **Where:** `ApiKeyDomainService.Create` in `internal/core/service/api_key.go`.
- **Impact:** Whoever holds a short-lived key with `api_key:create` can turn it into lasting access, until an owner
  notices the new key and revokes it.
- **Fix:** When a key creates a key, require an `expires_at` no later than its own.
- **Notes:** Not ISS-058, which is about keys outliving their creator's access.

### ISS-079 · Clearing a member policy that isn't set records a change

**Type:** Bug · **Area:** server/members · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** `DELETE /projects/:projectKey/members/:userId/policy` on a member with no inline policy answers `200`,
  adds 1 to the member's `version` and records `member.policy_changed`. It should change nothing, as archiving an
  archived flag does since ISS-054.
- **Repro:** Call the route twice for the same member; the project audit log shows two `member.policy_changed` events.
- **Where:** `AccessRepository.RemoveMemberPolicy` in `internal/adapter/outbound/postgres/access_repository.go` and
  `MemberApplicationService.RemoveMemberPolicy` in `internal/application/member.go`.
- **Impact:** The audit log shows changes that didn't happen. A client holding the member's `version` gets a needless
  `409` on its next save.
- **Notes:** The route takes no `version`, so it also clears a policy saved in the meantime.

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

### ISS-081 · The audit log doesn't show that a change came through MCP

**Type:** Gap · **Area:** client/audit · **Severity:** Medium · **Status:** In progress · **Found:** 2026-11-08

- **Problem:** The audit routes return `mcp`, but the log's Who column doesn't show it. With an OAuth grant or a
  personal key the row shows only the user, as if they made the change by hand; with a project key it shows "via" and
  the key's name, the same as a direct API call. The row should also say the change came through MCP.
- **Where:** The actor cell in `control-plane-client/app/components/audit/AuditLogSection.vue` and the `AuditEvent` type
  in `control-plane-client/shared/utils/audit.ts`.
- **Impact:** Anyone reading a project's audit log in the app can't tell what an AI tool changed from what a person
  changed.
- **Fix:** Show "via MCP" and `mcp.name` in the actor cell when `mcp` is set, with a project key's name only once.
- **Notes:** Personal keys used directly on the REST API record as their user by design, so only MCP changes. For an
  OAuth grant, `mcp.name` is what the app registered as at `POST /oauth/register`, which nothing verifies. A session
  token through MCP leaves `mcp` `null`, having nothing to name.

### ISS-082 · The e2e skills name the developer's control plane port as 8080

**Type:** Debt · **Area:** infra/skills · **Severity:** Low · **Status:** Open · **Found:** 2026-11-08

- **Problem:** `config-dev.yaml` serves the dev API on port 9090, but both e2e skills list the developer's port as 8080.
- **Where:** The port tables in `.claude/skills/e2e-backend/SKILL.md` and `.claude/skills/e2e/SKILL.md`, and the note
  on checking the developer's server in `e2e-backend`.
- **Impact:** Whoever follows `e2e-backend` checks a port nothing listens on, so the teardown check that a run left the
  developer's server alone proves nothing.
- **Fix:** Change 8080 to 9090 in both skills.

## Resolved

| ID      | Title                                                                                      | Resolution                                     | Date       |
|---------|--------------------------------------------------------------------------------------------|------------------------------------------------|------------|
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
