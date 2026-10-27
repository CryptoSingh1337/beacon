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

### ISS-022 · List endpoints and pages load every row at once

**Type:** Gap · **Area:** server/lists · **Severity:** Low · **Status:** Open · **Found:** 2026-10-27

- **Problem:** No list route pages its results: each repository query returns every row, ordered by `id`, with no
  `LIMIT`, and the client renders the whole list from one `useQuery`.
- **Where:** The `GET` list routes in `internal/adapter/inbound/rest/routes.go` (projects, environments, flags, members,
  invitations, roles, policies, API keys, `/me/api-keys`), their `FindBy*` and `FindMembers` methods in
  `internal/adapter/outbound/postgres/`, and the client composables and pages that list them (`flags.vue`,
  `members.vue`, `access.vue`, `api-keys.vue`, `environments.vue`, the dashboard layout, `UserApiKeys.vue`).
- **Impact:** Response size, query time and render time grow with every flag, member or key; a large project slows
  every visit to its pages.
- **Fix:** Keyset pagination on `id` with a capped `limit` and a next cursor in the response on the server; on the
  client, composables return infinite query options and pages call Pinia Colada's `useInfiniteQuery`, loading the next
  page on scroll.
- **Notes:** Planned as `FEAT-001` in `docs/roadmap.md`, which holds its scope and open questions. Pickers that need
  every item: roles in `InvitationModal`, environments in several modals and `AppSearch`. Installed `@pinia/colada`
  1.4.8 has `useInfiniteQuery`; see https://pinia-colada.esm.dev/guide/infinite-queries.html.

### ISS-023 · An organization owner or admin sees no role on projects they aren't a member of

**Type:** Bug · **Area:** client/projects · **Severity:** Low · **Status:** Open · **Found:** 2026-10-27

- **Problem:** An organization `OWNER` or `ADMIN` owns every project in it, but on a project they aren't a member of
  the Overview's "Your roles" tile is empty, the project switcher has no role line, and the project's card on the
  organization's Projects page has no role badge. It should say they own it through the organization.
- **Repro:** As an organization admin, open a project in that organization that someone else created.
- **Where:** `useProjectAccess().roles` in `app/composables/useProjects.ts`, which joins `access.roles`, empty for them
  (`owner` is true); used by `pages/projects/[projectKey]/index.vue`, `pages/organizations/[orgKey]/index.vue` and
  `app/layouts/dashboard.vue`.
- **Impact:** Admins can't tell from the page why they have full access, or that they do.
- **Fix:** Show "Owner" (or "Owner through the organization") when `owner` is true and `roles` is empty.

### ISS-024 · A first sign-in in a browser opens the lowest-id organization, not the user's personal one

**Type:** Gap · **Area:** client/organizations · **Severity:** Low · **Status:** Open · **Found:** 2026-10-27

- **Problem:** Without a `last-organization` cookie, `/dashboard` opens the first organization in `GET /organizations`,
  which is ordered by `id`. A user invited to an older organization lands there instead of in their personal one.
- **Where:** `lastOrganization` in `app/utils/organizations.ts`, used by `app/layouts/dashboard.vue` and
  `app/pages/dashboard.vue`; `OrganizationRepository` orders the list by `o.id`, and nothing marks an organization as
  personal.
- **Impact:** On every new browser or device, or after cookies are cleared, a user who belongs to another organization
  starts in it and has to switch.
- **Fix:** Decide the default: record the user's personal or default organization in `user_metadata` and prefer it
  over the first.

## Resolved

| ID      | Title                                                                                  | Resolution | Date       |
|---------|----------------------------------------------------------------------------------------|------------|------------|
| ISS-019 | Client POST routes reject any value containing `<` or `>`                              | Fixed      | 2026-10-27 |
| ISS-001 | Project lists include projects the user is denied `project:read` on                    | Fixed      | 2026-10-27 |
| ISS-020 | Edit modals keep a stale version after a `409`, so saving again fails                  | Fixed      | 2026-10-27 |
| ISS-021 | Client offers "Leave project" only to members with `member:remove`                     | Fixed      | 2026-10-27 |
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
