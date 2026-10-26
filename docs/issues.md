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

### ISS-021 · Client offers "Leave project" only to members with `member:remove`

**Type:** Gap · **Area:** client/members · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-27

- **Problem:** The members page shows "Leave project" only when the user has `member:remove`, and leaves through
  `DELETE .../members/:userId`, which needs it, instead of `DELETE /projects/:projectKey/members/me`, which doesn't.
- **Where:** `canRemoveMember` and the `remove` mutation in
  `control-plane-client/app/pages/projects/[projectKey]/members.vue`; `removeMember` in `app/composables/useMembers.ts`;
  the routes under `server/api/projects/[projectKey]/members/`.
- **Impact:** Editors and Viewers still can't leave a project from the client.
- **Fix:** Offer "Leave project" on the user's own row to every member but the last owner, and send it to `members/me`.
- **Notes:** The server side was ISS-018.

## Resolved

| ID      | Title                                                                                  | Resolution | Date       |
|---------|----------------------------------------------------------------------------------------|------------|------------|
| ISS-018 | Members without `member:remove` can't leave a project                                  | Fixed      | 2026-10-27 |
| ISS-014 | Failed sign-in counter compares database time with app time                            | Fixed      | 2026-10-27 |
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
