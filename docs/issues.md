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

### ISS-031 · Each guarded request makes up to four queries before its handler runs

**Type:** Gap · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-10-28

- **Problem:** `AuthMiddleware` loads the user to check the token's version, then `RequirePermission` loads the project,
  the environment on environment routes, and the access row, each in its own query. The access query also aggregates
  every role's policy documents as JSON on each request.
- **Where:** `AuthMiddleware` and `RequirePermission` in `internal/adapter/inbound/rest/middleware.go`; `accessSelect`
  in `internal/adapter/outbound/postgres/access_repository.go`.
- **Impact:** Not measured. Latency and database load grow with traffic before any real work is done; only matters at a
  scale Beacon isn't at yet.
- **Fix:** Analyse with real traffic first. If it matters, find the project and environment by key inside the access
  query so authorization is one round trip.
- **Notes:** Don't cache access: reading it on every request is what makes a revocation apply to the next request.

### ISS-032 · Invitation modal offers roles the inviter can't grant

**Type:** Gap · **Area:** client/members · **Severity:** Low · **Status:** Open · **Found:** 2026-10-28

- **Problem:** The role picker lists every role but `OWNER` to anyone with `member:invite`, while the server refuses a
  role that grants more than the inviter has, so the inviter only finds out from the error toast after submitting.
- **Where:** `roleItems` in `app/components/InvitationModal.vue`; the server rule is
  `InvitationDomainService.checkGrantable`.
- **Impact:** Non-owners with `member:invite` are offered roles they can't use. Owners aren't affected.
- **Fix:** Hide roles the inviter can't grant, decided by the server rather than by evaluating role policies in the
  client.

### ISS-035 · No CI runs on push

**Type:** Gap · **Area:** infra · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-29

- **Problem:** The only workflow is `control-plane-client/.github/workflows/ci.yml`, and GitHub runs workflows only
  from `.github/workflows` at the repository root, so it never runs. The engine and the server have no workflow.
- **Where:** `control-plane-client/.github/workflows/ci.yml`; no root `.github/`.
- **Impact:** Lint, type-check and test failures reach `master` unless someone runs them locally.
- **Fix:** A root workflow that checks all three components (`FEAT-018`).

### ISS-036 · Landing page roadmap shows the flag management API as not built

**Type:** Bug · **Area:** client/landing · **Severity:** Low · **Status:** Open · **Found:** 2026-10-29

- **Problem:** The landing page's roadmap marks "Flag and rule management API" as not done, though flags, rules and
  schedules ship (root README, Status).
- **Where:** `app/components/landing/Roadmap.vue`.
- **Impact:** Visitors think Beacon can't manage flags yet.
- **Fix:** Mark it done, and keep the list in step with the root README's Status table.

## Resolved

| ID      | Title                                                                                      | Resolution                                     | Date       |
|---------|--------------------------------------------------------------------------------------------|------------------------------------------------|------------|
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
