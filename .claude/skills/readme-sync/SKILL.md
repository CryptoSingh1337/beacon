---
name: readme-sync
description: Check whether the current code changes need a README update, then make the update so the READMEs always match the code. Decides what belongs in a README and what doesn't, finds stale mentions of changed or removed code, and edits the right README in its existing style. Use after finishing a change in evaluation-engine, control-plane-server or control-plane-client, before committing, or when asked to check, sync or update the READMEs.
---

# Keeping the READMEs in sync

The READMEs describe what the code does **now**: how to run it, how to call it, how to configure it, the rules that
aren't obvious from one file, and how to extend it. After every change, decide whether any of that moved, and update
the README in the same change. A README that is wrong is worse than one that is silent.

| README                           | Owns                                                                                    |
|----------------------------------|-----------------------------------------------------------------------------------------|
| `README.md`                      | What Beacon is, how it works, the Status table, the repository layout                   |
| `evaluation-engine/README.md`    | The engine's Go API, errors, the rule language, development                             |
| `control-plane-server/README.md` | Running the server, configuration, the HTTP API contract, authorization, architecture   |
| `control-plane-client/README.md` | Running the client, its auth and session handling, app shell, data layer, shared pieces |

The server README owns the API contract. The client README links to it rather than repeating routes, status codes or
limits.

The client's look and feel (tokens, component defaults, building blocks, layout and copy rules) lives in the
`design-system` skill, `.claude/skills/design-system/SKILL.md`, not in the client README. Keep it in sync the same way.

## 1. Collect the change

Start from the uncommitted work, including untracked files:

```sh
git status --short
git diff HEAD --name-status
git diff HEAD
```

If the tree is clean, use what the user names (a commit, a range or a branch), or else the last commit:
`git show --name-status HEAD`. Note which module each file belongs to.

## 2. Find the sections each file touches

| Changed                                                                 | README section to check                                         |
|-------------------------------------------------------------------------|-----------------------------------------------------------------|
| **Server**                                                              |                                                                 |
| `internal/adapter/inbound/rest/routes.go`, `handlers/`                  | API: route tables, bodies, responses, status tables             |
| `handlers/errors.go` (`statusFor`), `internal/core/domain/` errors      | Status tables                                                   |
| `rest/` middleware (auth, permissions, rate limit, version)             | API conventions, Sign-in protection, How a route is guarded     |
| `internal/core/service/auth.go`, `internal/application/auth.go`         | Authentication subsections                                      |
| `internal/core/service/policy.go`, role, policy or action migrations    | Authorization: built-in roles, actions, decision order, gaps    |
| `internal/core/service/<area>.go`, `internal/application/<area>.go`     | That area's API section and its bullets                         |
| `internal/config/`, `config-*.yaml`                                     | Configuration                                                   |
| `migrations/`                                                           | Usually none; seeded roles, policies or actions → Authorization |
| `cmd/`, `internal/core/port/`, `application.go`, `service.go`           | Architecture, Adding a service, Adding a repository             |
| `internal/adapter/outbound/`                                            | Architecture table, Adding a repository                         |
| `internal/logging/`                                                     | Logging                                                         |
| `Dockerfile`, `docker-compose.yaml`, `go.mod` Go version                | Quick start, Docker                                             |
| **Client**                                                              |                                                                 |
| `server/utils/beacon.ts`, `server/middleware/`, `server/plugins/`       | How the app talks to Beacon, Keeping the session current        |
| `server/api/auth/`, `server/routes/auth/`, auth pages                   | Authentication table                                            |
| `app/middleware/auth.global.ts`, `definePageMeta({ auth })`             | Route guard                                                     |
| `app/plugins/`                                                          | Keeping the session current, Data rules                         |
| `app/composables/`, `app/utils/keys.ts`, `colada.options.ts`            | Data: pattern, keys table, rules                                |
| `app/layouts/dashboard.vue`, `app/utils/navigation.ts`, `AppSearch.vue` | App shell, shortcuts, Adding a project section                  |
| `app/error.vue`, error handling in pages or layouts                     | Errors                                                          |
| Permission checks in pages (`access.can`)                               | Project access table                                            |
| `members.vue`, `MemberRoleModal.vue`, `MemberPolicyModal.vue`           | Members                                                         |
| `members.vue`, `accept-invitation.vue`, `InvitationModal.vue`           | Invitations                                                     |
| `app/assets/css/main.css`, `app/app.config.ts`, shared components       | The `design-system` skill; Shared pieces                        |
| `.env.example`, `runtimeConfig` in `nuxt.config.ts`                     | Configuration                                                   |
| `package.json` scripts, Node version                                    | Quick start                                                     |
| **Engine**                                                              |                                                                 |
| `engine.go`, `errors.go`                                                | Usage, Errors                                                   |
| `internal/parser/Rule.g4`, `internal/rules/`                            | Rule language (and the root README's examples)                  |
| `cmd/benchreport/`                                                      | Benchmarks                                                      |
| **Anywhere**                                                            |                                                                 |
| A feature lands, or a component's scope changes                         | Root README Status table                                        |
| A new top-level directory or module                                     | Root README Repository layout                                   |
| A skill added, renamed or removed                                       | The tables in `.claude/skills/skill-index/SKILL.md`             |

Read the sections you found before deciding anything.

## 3. Decide whether it belongs in a README

**Document it** when the change alters something a caller, user, operator or contributor relies on:

- A route, request or response shape, status code and when it happens, header, or error message clients match on.
- A configuration key, environment variable, default or required setting.
- How to run, build, test or deploy: commands, ports, prerequisites, versions.
- A behavior rule that isn't obvious from one file: security behavior (rate limits, lockouts, token invalidation),
  ordering requirements, invariants such as "a project always keeps an `OWNER`".
- Which action a route needs, or what a role or policy grants.
- Where something lives or how to extend it, when the "Adding a …" steps change.
- A tunable constant: its value and the file it's in.
- A known gap: add it when one appears, remove it when it's fixed.
- A shared component, recipe, token or copy rule that new UI should reuse (in the `design-system` skill).

**Leave it out** when the change is invisible from outside the code:

- Refactors, internal renames, moves or performance work that doesn't change behavior.
- Test-only changes, dependency bumps, lint and formatting fixes.
- Detail that one function makes obvious, or that the README already covers in general terms.
- Database columns and relations. Those go in `docs/data-model.jdl`, not a README.
- One-off UI details of a single page that set no pattern.
- Work in progress that isn't wired up yet.

**Always fix drift**, even for changes that need no new text. A refactor that renames a function the README names is a
README change. For every file, function, type, constant, route, config key, env var, permission or value the diff
renames, removes or changes, search all READMEs:

```sh
rg -n -F '<name or value>' --glob '**/README.md' --glob '!**/node_modules/**'
```

Check each hit is still true. Numbers drift silently, so compare stated limits (attempts, durations, lengths, lifetimes)
with the constants in code.

## 4. Write the update

Match the READMEs as they are:

- **Current state only.** No "now", "new", "recently", "no longer" or changelog wording. Describe the code, not its
  history.
- **Put it where it belongs.** Extend the existing section. Each README runs quick start → configuration → how it
  works → reference → how to extend. Add a section only for a new area.
- **Prefer table rows to prose.** Route tables are `Route | Body | Action | Success`, status tables are
  `Status | When`, and keys, variables and shortcuts have their own tables. Keep columns aligned.
- **One fact per bullet, point first.** Add the reason only when it isn't obvious, in one clause.
- **Name the code.** Paths, functions and constants in backticks, so readers can jump to them.
- **Link, don't repeat.** A fact lives in one README; others link to its heading.
- **Keep it crisp.** When adding, look for text the change made redundant and cut it. Lines wrap at 120 characters.

## 5. Verify

- Every path and identifier the README mentions exists: search for each one you added or kept near your edit.
- Cross-README links still resolve after a heading rename:
  `rg -n 'README\.md#' --glob '!**/node_modules/**'`, then check each anchor against the target's headings.
- Read the edited section once top to bottom.
- Show `git diff -- '*README.md'`.

## 6. Report

- If nothing needed updating, say so with the reason in one line, such as "internal refactor; no README mentions the
  renamed function".
- Otherwise list which README sections changed and why, and any drift you fixed that predates this change.
- Don't commit unless asked. When asked, commit the README update with the code it describes.
