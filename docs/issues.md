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

### ISS-002 · Environment overrides on project permissions have no effect

**Type:** Gap · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** An override on an environment for a project-level permission, such as `project:read`, is stored but
  never applied, because project routes load grants without an environment.
- **Where:** `AccessRepository.FindGrants` and `decide` in `internal/core/service/authorization.go`.
- **Impact:** An admin who sets such an override gets no error and no effect.
- **Fix:** Reject project permissions in environment overrides once environment override routes exist (ISS-004).

### ISS-003 · Access endpoints ignore environment roles and overrides

**Type:** Gap · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** `GET /projects/access` and `GET /projects/:projectKey/access` describe project-level access only.
- **Where:** `ListProjectAccess` and `GetProjectAccess` in `internal/core/service/authorization.go`.
- **Impact:** The client can show or hide environment actions wrongly for a user with an environment role or override;
  the server still decides each request correctly.
- **Notes:** Only reachable through SQL until ISS-004 is done.

### ISS-004 · No API for environment roles and overrides

**Type:** Gap · **Area:** server/members · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-24

- **Problem:** The member routes manage project roles and overrides only. Environment roles and overrides can only be
  changed with SQL.
- **Where:** `internal/adapter/inbound/rest/routes.go`, `MemberDomainService` in `internal/core/service/member.go`.
- **Impact:** Per-environment access, which the authorization model supports, can't be used from the app.

### ISS-006 · Per-IP auth rate limit is per server instance

**Type:** Gap · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** The 10-requests-a-minute limit on sign-up, sign-in and forgot password counts in memory.
- **Where:** `RateLimitMiddleware` in `internal/adapter/inbound/rest/middleware.go`.
- **Impact:** With several instances the effective limit multiplies, and a restart resets it. Fine for one instance.
- **Fix:** Move the counts to a shared store when Beacon runs more than one instance.

### ISS-008 · Project API key create response can be cached with its secret

**Type:** Security · **Area:** server/api-keys · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** `POST /projects/:projectKey/api-keys` returns the one-time `key` without `Cache-Control: no-store`,
  while `POST /me/api-keys` sets it per route in both the Go handler and the Nuxt proxy.
- **Where:** `ApiKeyHandler.Create` in `internal/adapter/inbound/rest/handlers/api_key.go` and the client's
  `server/api/projects/[projectKey]/api-keys/index.post.ts`.
- **Impact:** A cache between the caller and Beacon could keep a project key's secret. Unlikely for a POST, but each
  new secret-returning route has to remember the header in two places.
- **Fix:** Set `no-store` once per layer: a `routeRules` header for `/api/**` in the client and one Go middleware, then
  drop the per-route lines.

## Resolved

| ID      | Title                                                                                  | Resolution | Date       |
|---------|----------------------------------------------------------------------------------------|------------|------------|
| ISS-010 | Passwords under 72 characters but over 72 bytes pass the client and fail on the server | Fixed      | 2026-10-24 |
| ISS-009 | Names under 255 characters but over 255 bytes pass the client and fail on the server   | Fixed      | 2026-10-24 |
| ISS-007 | Leaving the landing page right after it loads sends a signed-in user to `/login`       | Fixed      | 2026-10-24 |
| ISS-005 | Client has no members list or member management                                        | Fixed      | 2026-10-24 |
