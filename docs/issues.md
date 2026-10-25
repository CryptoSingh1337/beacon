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

### ISS-012 · Client can't manage environment access and ignores it when showing actions

**Type:** Gap · **Area:** client/members · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-25

- **Problem:** The client has no UI for environment roles and overrides, and decides environment actions from project
  permissions only, ignoring the `environments` that the access endpoints and member list now return.
- **Where:** `useProjectAccess` in `app/composables/useProjects.ts`, `pages/projects/[projectKey]/environments.vue`,
  `members.vue`, `MemberRoleModal.vue` and `MemberPermissionsModal.vue`.
- **Impact:** Owners must use the API to restrict someone on production, and a member who is a Viewer there still sees
  Edit and Delete, which the server answers with `403`.
- **Fix:** A per-environment `can`, an Environments section in "Change role", and an environment scope in "Edit
  permissions".

### ISS-013 · Each environment route must check the environment belongs to the project itself

**Type:** Debt · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-10-25

- **Problem:** `RequirePermission` reads `:environmentId` but doesn't check it belongs to `:projectKey`. `FindGrants`
  then drops another project's environment and decides on the caller's project role.
- **Where:** `RequirePermission` in `internal/adapter/inbound/rest/middleware.go`; today's checks are
  `checkEnvironmentMember` in `internal/core/service/member.go` and the `project_id` filter in the environment SQL.
- **Impact:** None today, but a new environment route, such as for flags, that forgets the check and keys its data by
  `environment_id` alone can act on another project's environment.
- **Fix:** Look the environment up by project in the middleware and answer `404` before authorizing; drop the
  per-route checks.

## Resolved

| ID      | Title                                                                                  | Resolution | Date       |
|---------|----------------------------------------------------------------------------------------|------------|------------|
| ISS-004 | No API for environment roles and overrides                                             | Fixed      | 2026-10-25 |
| ISS-003 | Access endpoints ignore environment roles and overrides                                | Fixed      | 2026-10-25 |
| ISS-002 | Environment overrides on project permissions have no effect                            | Fixed      | 2026-10-25 |
| ISS-011 | Buttons inside page cards stretch to full width on large screens                       | Fixed      | 2026-10-25 |
| ISS-008 | Project API key create response can be cached with its secret                          | Fixed      | 2026-10-24 |
| ISS-010 | Passwords under 72 characters but over 72 bytes pass the client and fail on the server | Fixed      | 2026-10-24 |
| ISS-009 | Names under 255 characters but over 255 bytes pass the client and fail on the server   | Fixed      | 2026-10-24 |
| ISS-007 | Leaving the landing page right after it loads sends a signed-in user to `/login`       | Fixed      | 2026-10-24 |
| ISS-005 | Client has no members list or member management                                        | Fixed      | 2026-10-24 |
