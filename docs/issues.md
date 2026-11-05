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

### ISS-040 · List checks re-parse and scan the whole list on every evaluation

**Type:** Debt · **Area:** engine · **Severity:** Low · **Status:** Open · **Found:** 2026-10-31

- **Problem:** `in one of` and `in all of` parse every literal in the list again and compare them one by one each time a
  rule is evaluated.
- **Where:** `VisitInOneOfComparison` and `VisitInAllOfComparison` in `evaluation-engine/internal/rules/evaluator.go`.
- **Impact:** Time grows with the list: 100 values take about 6.1 µs for `in one of` and 13.5 µs for `in all of`, so a
  rule listing many user IDs gets slow.
- **Fix:** Parse each list once at compile time into a set.
- **Notes:** Open question: where a literal that can't be parsed (`"\q"`, a 400-digit number) should fail. Today it
  compiles, then fails every evaluation with an error that wraps no sentinel, so `Validate` lets the rule be saved;
  `TestRule_Evaluate_InvalidLiteral` pins this. Parsing at compile time could make it `ErrSyntax` for lists only, or
  for every literal.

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
  page then renders the fatal `Could not load the environments` error before the session read fails.

### ISS-047 · Google-only accounts have no way to add a password

**Type:** Gap · **Area:** server/auth · **Severity:** Low · **Status:** In progress · **Found:** 2026-11-04

- **Problem:** An account created by Google sign-in has no password and can't get one, so it can never sign in with
  email and password as well. `POST /forgot-password` sends it no link, and the Account modal's Security section shows
  it a change-password form that always answers `400 current password is incorrect`.
- **Where:** `FindPasswordAccount` in `internal/core/service/auth.go`, which `ForgotPassword` and `ChangePassword` use
  and which skips accounts with no password, and the Security section of `app/components/account/AccountModal.vue`.
- **Impact:** Google users who want a password too are stuck with Google sign-in, and meanwhile get a form that fails
  with a misleading error.
- **Fix:** Let `POST /forgot-password` send the reset link to accounts with no password, so the emailed link adds one;
  and for accounts without one (`has_password: false` on `GET /me`), replace the form with an "Add a password" action
  that sends the link.
- **Notes:** An emailed link, not a form asking only for a new password, so a stolen session alone can't add a
  password and keep access. `has_password` came with `FEAT-029`. The server half is done: `POST /forgot-password`
  sends Google-only accounts an "Add a password" email whose link sets one. The client's Security section is left.

### ISS-048 · The auth rate limit counts the Nuxt server's IP, not the browser's

**Type:** Security · **Area:** server/auth · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-05

- **Problem:** The Nuxt server forwards the browser's IP in `X-Forwarded-For`, but Render appends the Vercel egress IP
  after it, and Echo's `ExtractIPFromXFFHeader` takes the rightmost public address. Every user behind one Vercel IP then
  shares the 10-a-minute auth limit.
- **Where:** `e.IPExtractor` in `cmd/server.go`, and the `X-Forwarded-For` header in
  `control-plane-client/server/utils/beacon.ts`.
- **Impact:** One client sending 10 requests a minute could block sign-up, sign-in, the code step and forgot password
  for everyone.
- **Fix:** Trust the Nuxt hop, for example by a shared secret header, and take the browser's IP from what it forwards.
- **Notes:** Unconfirmed in production: log the IP the server sees for one request first. Related to `ISS-006`.

### ISS-049 · No per-account limit on password reset emails

**Type:** Security · **Area:** server/auth · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-05

- **Problem:** Every `POST /forgot-password` for a password account sends a new reset email. Only the per-IP limit of 10
  a minute applies; verification emails have a resend guard, reset emails don't.
- **Where:** `ForgotPassword` in `internal/application/auth.go`.
- **Impact:** Anyone can flood a user's inbox with reset emails from a few IPs and use up the SMTP quota.
- **Fix:** Skip the send when one went out in the last few minutes, tracked in `user_metadata`.

### ISS-050 · Anyone who knows an email can keep its password sign-in blocked

**Type:** Security · **Area:** server/auth · **Severity:** Medium · **Status:** Open · **Found:** 2026-11-05

- **Problem:** Every attempt, blocked ones and the owner's right ones included, moves the counter's `updated_at`
  forward, so the 15-minute window restarts each time. Six wrong passwords, then one request every 14 minutes, keep
  `POST /sign-in` at `429` for as long as the sender likes.
- **Where:** `Increment` in `internal/adapter/outbound/postgres/user_metadata_repository.go`, and `countSignInAttempt`
  in `internal/core/service/auth.go`.
- **Impact:** A targeted user can't sign in with their password. A password reset lifts the block until the next six
  requests; Google sign-in and open sessions keep working.
- **Fix:** Don't move the window on blocked attempts, so a block ends 15 minutes after it began, and consider counting
  per account and IP.
- **Notes:** The README documents the sliding window but not this consequence. `failed_totp_attempts` slides the same
  way, but reaching the code step needs the password.

### ISS-051 · `POST /forgot-password` answers slower for emails that have an account

**Type:** Security · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** For a password account the route sends the email over SMTP before answering; for an unknown email it
  answers right after the lookup. The README says the route doesn't reveal which emails exist.
- **Where:** `ForgotPassword` in `internal/application/auth.go`, and `Mailer.send` in
  `internal/adapter/outbound/mailer/mailer.go`.
- **Impact:** Comparing response times tells which emails have accounts. `smtp.SendMail` has no timeout, so a stalled
  SMTP server also holds these requests until the 60-second write timeout.
- **Fix:** Send the email after answering, and give the SMTP connection a timeout.

### ISS-052 · Ids and cursors above the BIGINT maximum answer 500

**Type:** Bug · **Area:** server/api · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** Path ids and `cursor` are parsed as `uint64` and passed to pgx, which refuses values over the `BIGINT`
  maximum, so the request answers `500` instead of `400 invalid <name>` or `400 invalid cursor or limit`.
- **Repro:** `GET /projects/<key>/environments/18446744073709551615/flags` as a project member.
- **Where:** `parseId` in `internal/adapter/inbound/rest/handlers/params.go`, and every `Cursor uint64` request field in
  `handlers/`.
- **Impact:** Bad input logs an error and shows "internal server error"; no data is at risk.
- **Fix:** Reject values above `math.MaxInt64` where ids and cursors are parsed.

### ISS-053 · A lost race on the identity or TOTP unique index answers 500

**Type:** Bug · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `uniqueErrors` has no entry for `user_identities_provider_subject_key` or `user_totp_user_id_key`, so a
  unique violation on either answers `500` instead of a conflict.
- **Repro:** Sign in with Google for the first time on an existing email account from two tabs at once.
- **Where:** `uniqueErrors` in `internal/adapter/outbound/postgres/postgres.go`.
- **Impact:** Rare: the losing request shows "internal server error", and a retry works.
- **Fix:** Map both indexes to domain errors, or look the identity up again after the conflict.

### ISS-054 · Archiving an archived flag records another audit event

**Type:** Bug · **Area:** server/flags · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `Archive` and `Unarchive` return every flag they lock, while the SQL changes only flags in the other
  state, so a flag already archived (or live) gets a `flag.archived` (or `flag.unarchived`) event for no change.
- **Repro:** Send `POST .../flags/archive` with `{"flag_ids": [5]}` twice; the project audit log shows two
  `flag.archived` events.
- **Where:** `FlagDomainService.Archive` and `Unarchive` in `internal/core/service/flag.go`.
- **Impact:** The audit log shows changes nobody made.
- **Fix:** Return only the flags whose `archived_at` changes, and record events for those.

### ISS-055 · Google sign-in relies on the identity row alone to refuse deleted accounts

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** Account deletion removed the `IsDeleted` check from `ResolveExternalIdentity`. A known identity loads its
  user with `FindById`, which doesn't filter deleted users, and `checkAccess` doesn't check `IsDeleted`.
- **Where:** `ResolveExternalIdentity` and `findOrCreateByIdentity` in `internal/core/service/auth.go`.
- **Impact:** None today, because `DeleteUser` marks the identities deleted in the same transaction. A user deleted any
  other way, by hand or by a future path, would get tokens from Google sign-in.
- **Fix:** Check `IsDeleted` in `checkAccess`.

### ISS-056 · Deleting a policy gives no warning when roles use it

**Type:** Gap · **Area:** server/policies · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** Deleting a policy detaches it from every role with no check, while a role in use can't be deleted
  (`ErrRoleInUse`).
- **Where:** `PolicyDomainService.Delete` in `internal/core/service/policy.go`, and `PolicyRepository.Delete`.
- **Impact:** Deleting a policy that holds a `DENY` widens the access of everyone with its roles, with no prompt. Only
  owners can do it.
- **Fix:** Refuse to delete a policy attached to roles, as for roles, or have the client warn with the role count.
- **Notes:** The README documents the detaching ("Deleting a policy also detaches it from every role").

### ISS-057 · An admin can change a new owner's role in a race with the promotion

**Type:** Security · **Area:** server/organizations · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `SetRole` and `Remove` read the target's role without a lock and check for the owner role on that copy,
  and `SetMemberRole` and `DeleteMember` don't check the role again in SQL. An ADMIN's change that began while the
  target was an ADMIN still applies after an OWNER promotes them.
- **Where:** `OrganizationMemberDomainService.SetRole` and `Remove` in `internal/core/service/organization_member.go`.
- **Impact:** Needs a precise race: an ADMIN could demote or remove a member who just became an OWNER. The last-owner
  check still holds.
- **Fix:** Lock the target's member row (`FOR UPDATE`) before the checks.

### ISS-058 · Project API keys outlive their creator's access

**Type:** Gap · **Area:** server/api-keys · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** A key's scopes are checked against its creator only when it is made. Removing the creator from the
  organization, or reducing their access, leaves their keys in place.
- **Where:** `checkScopes` in `internal/core/service/api_key.go`, and `Remove` in
  `internal/core/service/organization_member.go`.
- **Impact:** None yet, since API key authentication isn't built. Once it is, a removed member's keys keep working until
  an owner revokes them.
- **Fix:** Decide before API key authentication ships: revoke a member's keys on removal, or leave them to owners like
  invitations (`ISS-033`).

### ISS-059 · The engine's compiled-rule cache never shrinks

**Type:** Debt · **Area:** engine · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** Compiled rules are cached by rule id and replaced on a new version, but never removed, so rules that were
  deleted or belong to deleted flags stay in memory.
- **Where:** `EvaluationEngine.compile` in `evaluation-engine/engine.go`.
- **Impact:** Memory grows with every rule evaluated since the last restart; small at today's volume.
- **Fix:** Bound the cache, for example as an LRU.

### ISS-060 · Shutdown waits 3 seconds for requests that may take 60

**Type:** Gap · **Area:** server · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `GracefulTimeout` is 3 seconds while a response may take up to 60, so a stop or deploy cuts off slower
  requests.
- **Where:** `App.Run` in `cmd/init.go`.
- **Impact:** A request that committed but hadn't answered loses its response and its email; one still in its
  transaction rolls back, and the client sees a reset connection.
- **Fix:** Raise the timeout to fit the host's shutdown grace period.

### ISS-061 · JWT secrets of any length pass config validation

**Type:** Security · **Area:** server/config · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `validSecrets` only requires a non-empty list with no empty items, so a one-character JWT secret starts
  the server.
- **Where:** `validSecrets` in `internal/config/config.go`.
- **Impact:** A careless production config makes HS256 tokens guessable offline, and anyone who guesses the access
  secret can act as any user.
- **Fix:** Require at least 32 bytes per secret.

### ISS-062 · The Docker build context includes `.env.secret`

**Type:** Debt · **Area:** infra · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `Dockerfile.dockerignore` excludes `**/.env` but not `.env.secret`, so `COPY control-plane-server ./`
  puts it in the build stage.
- **Where:** `control-plane-server/Dockerfile.dockerignore` and `control-plane-server/Dockerfile`.
- **Impact:** None today: the final stage copies only the binary and configs. A later `COPY` change or a cache export
  could ship the secrets.
- **Fix:** Ignore `**/.env*`.

### ISS-063 · Environments are saved without a version check

**Type:** Gap · **Area:** server/environments · **Severity:** Low · **Status:** Open · **Found:** 2026-11-05

- **Problem:** `PUT /projects/:projectKey/environments/:environmentId` takes no `version`, so of two concurrent edits
  the later one silently overwrites the earlier. Flags, roles, policies, attributes and strategies all check one.
- **Where:** `EnvironmentDomainService.Update` in `internal/core/service/environment.go`, and
  `EnvironmentRepository.Update`.
- **Impact:** Only an environment's name and description can be lost.
- **Fix:** Take a `version`, as `ISS-030` did for roles.

## Resolved

| ID      | Title                                                                                      | Resolution                                     | Date       |
|---------|--------------------------------------------------------------------------------------------|------------------------------------------------|------------|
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
