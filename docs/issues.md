# Issues

Known bugs, gaps, security problems and tech debt in Beacon. Maintained with the `issue-tracker` skill
(`.claude/skills/issue-tracker/SKILL.md`), which defines the entry format. **Type:** Bug, Gap, Security or Debt.
**Severity:** Critical, High, Medium or Low. **Area:** `engine`, `server`, `client` or `infra`.

## Open

### ISS-001 · Project lists include projects the user is denied `project:read` on

**Type:** Gap · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** `GET /projects` and `GET /projects/access` return every project the user has a role in, including one
  where a `DENY` override on `project:read` stops them opening it.
- **Where:** `ProjectRepository.FindByMember` and `AccessRepository.FindProjectGrants` in
  `internal/adapter/outbound/postgres/`.
- **Impact:** The project shows in the client's sidebar and switcher, and opening it answers `403`.
- **Fix:** Leave out projects whose decided permissions lack `project:read`.

### ISS-006 · Per-IP auth rate limit is per server instance

**Type:** Gap · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** The 10-requests-a-minute limit on sign-up, sign-in and forgot password counts in memory.
- **Where:** `RateLimitMiddleware` in `internal/adapter/inbound/rest/middleware.go`.
- **Impact:** With several instances the effective limit multiplies, and a restart resets it. Fine for one instance.
- **Fix:** Move the counts to a shared store when Beacon runs more than one instance.

### ISS-014 · Failed sign-in counter compares database time with app time

**Type:** Debt · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-10-25

- **Problem:** `Increment` inserts with the app's `now`, but the `update_user_metadata_updated_at` trigger stamps
  `updated_at` with the database's `now()` on each update, and the reset check compares that with the app's
  `resetBefore`.
- **Where:** `UserMetadataRepository.Increment` in `internal/adapter/outbound/postgres/user_metadata_repository.go`,
  called by `internal/core/service/auth.go`; `TestUserMetadataRepository` in `postgres_test.go`.
- **Impact:** `TestUserMetadataRepository` fails when the database clock runs about 2 seconds ahead of the host's, as
  it did on 2026-10-25 against a Docker Desktop Postgres. In production the lockout window shifts by the clock skew.
- **Fix:** Use one clock for both the stamp and the reset check.

### ISS-015 · Environments page hides Edit and Delete from users with an environment role there

**Type:** Bug · **Area:** client/access · **Severity:** Low · **Status:** Open · **Found:** 2026-10-25

- **Problem:** `environment:update` and `environment:delete` are project permissions, but the environments page checks
  them with the environment id, against that environment's entry in `GET /projects/:projectKey/access`, which lists
  only environment permissions.
- **Repro:** Make a project Editor a Viewer in Production and open the environments page as them: Production has no
  Edit, though `PUT /projects/:projectKey/environments/:environmentId` answers `200`.
- **Where:** The `access.can(..., environment.id)` calls in
  `control-plane-client/app/pages/projects/[projectKey]/environments.vue`; the client README's Project access table
  and its `can` bullet.
- **Impact:** Users with an environment role or override can't rename or delete that environment from the client.
- **Fix:** Drop the environment id from those checks; pass it for `environment:read` and the `flag:*` permissions once
  the client shows flags.

## Resolved

| ID      | Title                                                                                  | Resolution | Date       |
|---------|----------------------------------------------------------------------------------------|------------|------------|
| ISS-012 | Client can't manage environment access and ignores it when showing actions             | Fixed      | 2026-10-25 |
| ISS-013 | Each environment route must check the environment belongs to the project itself        | Fixed      | 2026-10-25 |
| ISS-004 | No API for environment roles and overrides                                             | Fixed      | 2026-10-25 |
| ISS-003 | Access endpoints ignore environment roles and overrides                                | Fixed      | 2026-10-25 |
| ISS-002 | Environment overrides on project permissions have no effect                            | Fixed      | 2026-10-25 |
| ISS-011 | Buttons inside page cards stretch to full width on large screens                       | Fixed      | 2026-10-25 |
| ISS-008 | Project API key create response can be cached with its secret                          | Fixed      | 2026-10-24 |
| ISS-010 | Passwords under 72 characters but over 72 bytes pass the client and fail on the server | Fixed      | 2026-10-24 |
| ISS-009 | Names under 255 characters but over 255 bytes pass the client and fail on the server   | Fixed      | 2026-10-24 |
| ISS-007 | Leaving the landing page right after it loads sends a signed-in user to `/login`       | Fixed      | 2026-10-24 |
| ISS-005 | Client has no members list or member management                                        | Fixed      | 2026-10-24 |
