# Issues

Known bugs, gaps, security problems and tech debt in Beacon. Maintained with the `issue-tracker` skill
(`.claude/skills/issue-tracker/SKILL.md`), which defines the entry format. **Type:** Bug, Gap, Security or Debt.
**Severity:** Critical, High, Medium or Low. **Area:** `engine`, `server`, `client` or `infra`.

## Open

### ISS-001 · Project lists include projects the user is denied `project:read` on

**Type:** Gap · **Area:** server/authorization · **Severity:** Low · **Status:** Open · **Found:** 2026-10-24

- **Problem:** `GET /projects` and `GET /projects/access` return every project the user is a member of, including one
  where a `DENY` statement on `project:read` stops them opening it.
- **Where:** `ProjectRepository.FindByMember` and `AccessRepository.FindAccess` in
  `internal/adapter/outbound/postgres/`.
- **Impact:** The project shows in the client's sidebar and switcher, and opening it answers `403`.
- **Fix:** Leave out projects where `decide` refuses `project:read` on the project.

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

### ISS-018 · Members without `member:remove` can't leave a project

**Type:** Gap · **Area:** server/members · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-25

- **Problem:** `DELETE /projects/:projectKey/members/:userId` needs `member:remove` even when users remove themselves,
  and the built-in Editor access and Viewer access policies don't grant it.
- **Where:** The `can(domain.MemberRemove)` guard in `internal/adapter/inbound/rest/routes.go`;
  `MemberDomainService.Remove` in `internal/core/service/member.go`; the built-in policies in
  `migrations/000011_policies.up.sql`.
- **Impact:** Editors and Viewers get no "Leave project" in the client, and can leave only by asking someone with
  `member:remove` to remove them.
- **Fix:** Let members remove themselves without `member:remove`, keeping the last-owner check.
- **Notes:** This predates the policy engine: the built-in `EDITOR` and `VIEWER` roles never had `member:remove`.

### ISS-019 · Client POST routes reject any value containing `<` or `>`

**Type:** Bug · **Area:** client/security · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-26

- **Problem:** nuxt-security's default `xssValidator` answers a bare `400 Bad Request` to any POST body value that
  holds `<` or `>`, before the Nuxt route runs, so the request never reaches Beacon. PUT isn't checked.
- **Repro:** Create a project from "New project" with the description `Orders > 100 go to review`: the toast says
  "Bad Request". Saving the same description in Settings, a PUT, works.
- **Where:** The `security` defaults in `control-plane-client/nuxt.config.ts`, which cover every `server/api/**` POST
  route except the flag routes, which opt out in `routeRules`.
- **Impact:** A password, name or description with `<` or `>` can't be used to sign up, sign in, reset or change a
  password, or create a project, environment, role, policy, invitation or API key, and the error doesn't say why.
- **Fix:** Turn off `xssValidator` for `/api/**`: Vue escapes rendered text, and the validator blocks legitimate input.

### ISS-020 · Edit modals keep a stale version after a `409`, so saving again fails

**Type:** Bug · **Area:** client/data · **Severity:** Low · **Status:** Open · **Found:** 2026-10-26

- **Problem:** After a `409`, `onError` refetches the list, but the open modal still sends the `version` from the props
  it was opened with, so every later save answers `409` too.
- **Repro:** Open the same flag in two tabs and save it in the first. Save it in the second: the toast reports the
  conflict. Save again: the same `409`.
- **Where:** The `save` mutation in `control-plane-client/app/components/FlagModal.vue`, and the same pattern in
  `PolicyModal.vue`.
- **Impact:** Anyone editing a flag or policy someone else just changed can't save it from the open modal. Closing
  and reopening it works, but drops their unsaved edits.
- **Fix:** On a `409`, say the item changed and close the modal, so reopening it loads the current version.

## Resolved

| ID      | Title                                                                                  | Resolution | Date       |
|---------|----------------------------------------------------------------------------------------|------------|------------|
| ISS-016 | Rolling back the flags migration fails when an API key holds a flag scope              | Fixed      | 2026-10-26 |
| ISS-017 | Client uses the member and access API the policy engine replaced                       | Fixed      | 2026-10-25 |
| ISS-015 | Environments page hides Edit and Delete from users with an environment role there      | Fixed      | 2026-10-25 |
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
