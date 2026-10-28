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

### ISS-026 · CORS allowed origin is hardcoded to localhost and not configurable

**Type:** Gap · **Area:** server/infra · **Severity:** Medium · **Status:** Open · **Found:** 2026-10-28

- **Problem:** `NewServer` always sets `AllowOrigins: ["http://localhost:3000"]` regardless of environment, and
  `config-prod.yaml` has no CORS key, so allowed origins can't be set per environment.
- **Where:** `NewServer` in `cmd/server.go`.
- **Impact:** Works today only because the Nuxt server proxies requests; direct browser access in production has no
  correct origin and no way to configure one.
- **Fix:** Drive allowed origins from config.

### ISS-027 · Startup logs the full config including JWT secrets and SMTP password

**Type:** Security · **Area:** server · **Severity:** Low · **Status:** Open · **Found:** 2026-10-28

- **Problem:** `config.Load` logs the whole config at startup for every `GO_ENV` except `prod`, printing the JWT
  signing secrets and the mail password. It is documented as intentional, but any non-prod deployment with shipped
  logs leaks signing keys.
- **Where:** `Load` in `internal/config/config.go` (`slog.Info("Configuration loaded", "config", cfg)`); noted in the
  README under Configuration and Logging.
- **Impact:** Anyone who reads non-prod logs obtains the token-signing secrets and can forge tokens.
- **Fix:** Redact secret fields when logging the loaded config, even outside prod.

### ISS-028 · HTTP server sets no write or idle timeout

**Type:** Security · **Area:** server/infra · **Severity:** Low · **Status:** Open · **Found:** 2026-10-28

- **Problem:** Echo's `StartConfig` sets only `ReadTimeout` (30s); `WriteTimeout` and `IdleTimeout` are left unset,
  leaving slow-response and idle-connection exhaustion open.
- **Where:** `App.Run` in `cmd/server.go` (`echo.StartConfig`).
- **Impact:** A client holding responses or idle connections open can tie up server resources (Slowloris-style).
- **Fix:** Set write and idle timeouts on the server start config.

## Resolved

| ID      | Title                                                                                      | Resolution | Date       |
|---------|--------------------------------------------------------------------------------------------|------------|------------|
| ISS-025 | Unauthenticated `/evaluate` crashes the server with a deeply nested rule                   | Fixed      | 2026-10-28 |
| ISS-022 | Client lists load every row at once and break on paged list routes                         | Fixed      | 2026-10-28 |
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
