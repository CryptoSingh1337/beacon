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

**Type:** Gap · **Area:** server/auth · **Severity:** Low · **Status:** Open · **Found:** 2026-11-04

- **Problem:** An account created by Google sign-in has no password and can't get one, so it can never sign in with
  email and password as well. `POST /forgot-password` sends it no link, and the Account modal's Security section shows
  it a change-password form that always answers `400 current password is incorrect`.
- **Where:** `FindPasswordAccount` in `internal/core/service/auth.go`, which `ForgotPassword` and `ChangePassword` use
  and which skips accounts with no password; `UserResponse` in `handlers/auth.go`, which doesn't say whether the
  account has one; and the Security section of `app/components/account/AccountModal.vue`.
- **Impact:** Google users who want a password too are stuck with Google sign-in, and meanwhile get a form that fails
  with a misleading error.
- **Fix:** Let `POST /forgot-password` send the reset link to accounts with no password, so the emailed link adds one;
  expose whether the account has a password on `GET /me`; and for accounts without one, replace the form with an "Add
  a password" action that sends the link.
- **Notes:** An emailed link, not a form asking only for a new password, so a stolen session alone can't add a
  password and keep access.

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
