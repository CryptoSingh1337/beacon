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

### ISS-022 · Client lists load every row at once and break on paged list routes

**Type:** Gap · **Area:** client/lists · **Severity:** Critical · **Status:** In progress · **Found:** 2026-10-27

- **Problem:** The control plane pages every list route as `{"data": {"items", "next_cursor"}}`, but the client still
  expects each list as one array and renders it from one `useQuery`.
- **Where:** The list proxies in `server/api/**/index.get.ts`, the list composables in `app/composables/`, and their
  readers: the dashboard layout, `flags.vue`, `members.vue`, `access.vue`, `api-keys.vue`, `environments.vue`, the
  organization pages, `UserApiKeys.vue`, `AppSearch` and the role, policy and environment pickers.
- **Impact:** Every signed-in page fails from the dashboard layout's organizations and projects on, so the client is
  unusable until it reads pages.
- **Fix:** Composables return infinite query options and list pages call `useInfiniteQuery`; pickers and lookups
  (organizations, projects, environments, roles, policies) follow every page; members pages rely on the server's `409`
  for the last owner.
- **Notes:** The server part is done in the `FEAT-001` server round (`docs/roadmap.md`); its client round resolves
  this. Installed `@pinia/colada` 1.4.8 has `useInfiniteQuery`; see
  https://pinia-colada.esm.dev/guide/infinite-queries.html.

## Resolved

| ID      | Title                                                                                      | Resolution | Date       |
|---------|--------------------------------------------------------------------------------------------|------------|------------|
| ISS-024 | A first sign-in in a browser opens the lowest-id organization, not the user's personal one | Fixed      | 2026-10-27 |
| ISS-023 | An organization owner or admin sees no role on projects they aren't a member of            | Fixed      | 2026-10-27 |
| ISS-019 | Client POST routes reject any value containing `<` or `>`                                  | Fixed      | 2026-10-27 |
| ISS-001 | Project lists include projects the user is denied `project:read` on                        | Fixed      | 2026-10-27 |
| ISS-020 | Edit modals keep a stale version after a `409`, so saving again fails                      | Fixed      | 2026-10-27 |
| ISS-021 | Client offers "Leave project" only to members with `member:remove`                         | Fixed      | 2026-10-27 |
| ISS-018 | Members without `member:remove` can't leave a project                                      | Fixed      | 2026-10-27 |
| ISS-014 | Failed sign-in counter compares database time with app time                                | Fixed      | 2026-10-27 |
| ISS-016 | Rolling back the flags migration fails when an API key holds a flag scope                  | Fixed      | 2026-10-26 |
| ISS-017 | Client uses the member and access API the policy engine replaced                           | Fixed      | 2026-10-25 |
| ISS-015 | Environments page hides Edit and Delete from users with an environment role there          | Fixed      | 2026-10-25 |
| ISS-012 | Client can't manage environment access and ignores it when showing actions                 | Fixed      | 2026-10-25 |
| ISS-013 | Each environment route must check the environment belongs to the project itself            | Fixed      | 2026-10-25 |
| ISS-004 | No API for environment roles and overrides                                                 | Fixed      | 2026-10-25 |
| ISS-003 | Access endpoints ignore environment roles and overrides                                    | Fixed      | 2026-10-25 |
| ISS-002 | Environment overrides on project permissions have no effect                                | Fixed      | 2026-10-25 |
| ISS-011 | Buttons inside page cards stretch to full width on large screens                           | Fixed      | 2026-10-25 |
| ISS-008 | Project API key create response can be cached with its secret                              | Fixed      | 2026-10-24 |
| ISS-010 | Passwords under 72 characters but over 72 bytes pass the client and fail on the server     | Fixed      | 2026-10-24 |
| ISS-009 | Names under 255 characters but over 255 bytes pass the client and fail on the server       | Fixed      | 2026-10-24 |
| ISS-007 | Leaving the landing page right after it loads sends a signed-in user to `/login`           | Fixed      | 2026-10-24 |
| ISS-005 | Client has no members list or member management                                            | Fixed      | 2026-10-24 |
