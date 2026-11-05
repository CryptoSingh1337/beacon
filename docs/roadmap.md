# Roadmap

Features Beacon builds next, grouped into milestones that ship in order. Within a milestone, entries are in build order,
so the top entry of the first milestone is built first. Maintained with the `build-feature` skill
(`.claude/skills/build-feature/SKILL.md`), which defines the entry format and takes an item from here to done. Problems
in what already exists live in [`issues.md`](issues.md); an item names the issues it resolves. **Area:** one or more of
`engine`, `server` (the control plane), `client`, `distribution` (the distribution plane and the SDK) or `infra`.
**Status:** Planned or In progress.

## v1 · Core flag management

A team runs real flags safely from the app: targeting, testing, rollouts, history, promotion and an audit trail.

### FEAT-028 · Account deletion

**Area:** server, client · **Status:** In progress · **Added:** 2026-11-04

- **Goal:** Users delete their account.
- **Scope:** A route that signs the account out everywhere, revokes its personal API keys, ends its memberships and
  deletes the organizations it is the only owner of, with a preview of those organizations and a confirmation in the
  Account modal, plus a code when TOTP is on.

## v2 · Teams, automation and plans

Scripts, AI tools and other systems work with Beacon, and larger teams get finer access and approvals. Teams try Beacon
on the hosted Free plan and run Enterprise on their own infrastructure.

### FEAT-002 · API key authentication

**Area:** server · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Services and scripts call Beacon with a project or personal API key instead of a user session.
- **Scope:** Accept a key on requests, refuse expired and revoked ones, limit a project key to its scoped actions, and
  update `last_used_at` at most once a minute.
- **Open questions:** Which header carries the key, which routes accept one, and what a personal key may do.

### FEAT-019 · MCP server

**Area:** server · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** AI tools such as Claude, Cursor and Copilot list, create, change and test flags over MCP, with the caller's
  own API key and permissions.
- **Scope:** MCP tools over Beacon's routes for projects, environments and flags, each authorized exactly as its route
  is, so a tool can do nothing its key can't.
- **Out of scope:** An AI agent inside Beacon, and managing members, roles, policies or API keys over MCP.
- **Depends on:** `FEAT-002`.
- **Open questions:** Whether it runs inside the control plane over HTTP or as its own binary over stdio, and whether it
  authenticates with a personal API key or OAuth.

### FEAT-021 · Segments

**Area:** engine, server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users define an audience such as "Beta riders" once and target it from any flag, so changing it changes
  every flag that uses it.
- **Scope:** Named segments with a rule expression, managed in the project, rules that refer to a segment in the rule
  language, and flag evaluation that resolves them.
- **Depends on:** `FEAT-014`, `FEAT-015`.
- **Open questions:** Whether segments belong to the project or to each environment, whether a segment can also hold a
  list of IDs, and what happens to the flags using a segment when it is deleted.

### FEAT-013 · Flag-level resources

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-28

- **Goal:** Policies grant or deny actions on individual flags, so a team can own its flags in a shared environment.
- **Scope:** A `project/<key>/environment/<env>/flag/<flagKey>` resource with patterns such as `flag/checkout-*`, flag
  routes authorized on it, and policy validation and the client matcher accepting it.
- **Open questions:** How `flag:create` is checked before the flag exists, and whether listing an environment's flags
  shows only those the member may read.

### FEAT-023 · Change requests

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** In a protected environment, flag changes wait for someone else's approval before they apply.
- **Scope:** A protected setting on environments, a request holding each proposed flag change and the version it
  started from, an approve action, approval that applies the request or fails if a flag changed since, and a promotion
  into a protected environment as one request.
- **Out of scope:** Multi-step approvals and scheduled requests.
- **Depends on:** `FEAT-012`, `FEAT-020`.
- **Open questions:** Whether turning a flag on or off skips approval, whether authors can approve their own requests,
  and whether the Free plan includes it.

### FEAT-024 · Webhooks and Slack notifications

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Teams hear about flag changes where they already work, and other systems can react to them.
- **Scope:** Project webhooks that receive a signed request for each flag change, with retries, and Slack messages for
  changes in a channel; managed on a project page.
- **Open questions:** Which events beside flag changes are sent, whether events come from `FEAT-012`'s audit records,
  and whether Slack uses an app install or an incoming webhook URL.

### FEAT-008 · Free plan limits

**Area:** server · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** On the hosted Beacon, every organization is on the Free plan, which gives enough room for a proof of
  concept; self-hosted Enterprise installs run without limits.
- **Scope:** Limits in config on projects and members per organization, environments per project and flags per
  environment, checked when something is created, with pending invitations counted as members. A create past a limit
  answers `403` naming the limit. A route returns an organization's usage against its limits. Unset limits mean none.
- **Out of scope:** Payments and paid plans, time limits, and blocking flag evaluation.
- **Depends on:** `FEAT-007`.

### FEAT-031 · Pricing and Enterprise contact

**Area:** server, client · **Status:** Planned · **Added:** 2026-11-05

- **Goal:** Visitors compare the Free and Enterprise plans and ask for Enterprise.
- **Scope:** A pricing section on the landing page: Free, hosted, for trying Beacon and building a proof of concept;
  Enterprise, self-hosted on the customer's infrastructure. An Enterprise contact form (name, work email, company and
  message) behind Turnstile and a rate limit, which the server emails to a sales address set in config.
- **Out of scope:** Prices, payments and a CRM.

### FEAT-010 · Plan and usage page

**Area:** client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Owners see the organization's plan and how close it is to each limit, and everyone sees why a create was
  stopped and how to get Enterprise.
- **Scope:** A plan section under `/organizations/[orgKey]` with Free's usage against each limit and a link to the
  Enterprise contact form, and a toast with that link when a create hits a limit. Without limits it doesn't show.
- **Depends on:** `FEAT-008`, `FEAT-009`, `FEAT-031`.

### FEAT-032 · Self-hosted Enterprise package

**Area:** infra · **Status:** Planned · **Added:** 2026-11-05

- **Goal:** Enterprise customers run Beacon on their own infrastructure.
- **Scope:** Published Docker images for the control plane and the client, a docker-compose with Postgres, and docs
  for installing, configuring, upgrading (running the migrations) and backing up. Plan limits are off by default.
- **Out of scope:** License keys, Helm charts and a managed upgrade service; terms are handled by contract.

### FEAT-017 · GitHub sign-in

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users sign up and sign in with GitHub.
- **Scope:** GitHub OAuth beside Google sign-in, creating a user with a personal organization or linking to the account
  with the same verified email as Google sign-in does, and a GitHub button on the sign-in and sign-up pages.
- **Open questions:** Whether Beacon or the Nuxt server exchanges GitHub's code, and whether users can link and unlink
  sign-in methods from the account page.

### FEAT-011 · Access decision explanations

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-28

- **Goal:** Owners see why a member is allowed or denied an action on a resource, and which role or inline policy
  decided it.
- **Scope:** An owner-only route that takes a member, an action and a resource and returns the decision, the reason
  from `judge` and the deciding statement with its policy and role, and a checker on the project's access page.
- **Open questions:** Whether members can check their own access, and whether a `403` names the deciding `DENY`.

## v3 · SDK and distribution

Services check flags in-process through the SDK, every change reaches them over SSE, and Beacon learns which flags and
attributes they use.

### FEAT-003 · Distribution plane for SSE flag updates

**Area:** distribution · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** A service separate from the control plane holds every SDK connection and pushes each flag change to the
  services in its environment over Server-Sent Events. The control plane only manages flags.
- **Scope:** A new component that authenticates connections with an API key, sends an environment's current flags on
  connect and each change after it, and owns broadcasting, heartbeats and reconnection with catch-up.
- **Depends on:** `FEAT-002`.
- **Open questions:** How a change reaches it from the control plane, how it verifies API keys, the event payload (the
  whole flag or the change), and fan-out across several instances.

### FEAT-004 · Go service SDK

**Area:** distribution, engine · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** A Go service checks flags in-process from a local cache that the distribution plane keeps current.
- **Scope:** Connect to the distribution plane with an API key and reconnect when the connection drops, cache flags and
  compiled rules, evaluate with `evaluation-engine`, keep the last known flags while disconnected, and report usage in
  batches for `last_evaluated_at`.
- **Depends on:** `FEAT-002`, `FEAT-003`.

### FEAT-027 · Attribute discovery

**Area:** distribution, server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** The context schema stays current without upkeep: Beacon shows which attributes services actually send and
  suggests adding the ones not on the list.
- **Scope:** SDK reports of the attribute paths and types it sees, never their values, a last-seen time per attribute,
  and suggestions to add undeclared attributes to the schema.
- **Depends on:** `FEAT-004`, `FEAT-026`.
- **Open questions:** How often the SDK reports, and whether declared attributes nothing has sent for a while are
  flagged.

### FEAT-025 · Flag usage analytics

**Area:** distribution, server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users see how often each flag and each variation is evaluated over time, and which flags nothing evaluates
  any more.
- **Scope:** SDK usage reports extended to counts per flag and variation per hour, stored and charted on a flag, and a
  stale badge and filter for temporary flags nothing has evaluated for a set number of days.
- **Out of scope:** Experiments and metric analysis.
- **Depends on:** `FEAT-004`, `FEAT-022`.
- **Open questions:** How long counts are kept, the stale threshold, and whether counts feed usage-based pricing.

## Done

| ID       | Title                                 | Date       |
|----------|---------------------------------------|------------|
| FEAT-030 | Organization audit trail              | 2026-11-05 |
| FEAT-012 | Project audit trail                   | 2026-11-05 |
| FEAT-029 | Multi-factor authentication with TOTP | 2026-11-04 |
| FEAT-016 | Profile editing                       | 2026-11-04 |
| FEAT-020 | Flag promotion                        | 2026-11-03 |
| FEAT-006 | Rollout strategies                    | 2026-11-03 |
| FEAT-022 | Flag search, tags and archive         | 2026-11-03 |
| FEAT-005 | Flag version history                  | 2026-11-03 |
| FEAT-026 | Context schema                        | 2026-11-02 |
| FEAT-015 | Flag testing                          | 2026-11-02 |
| FEAT-014 | Targeting rules                       | 2026-10-31 |
| FEAT-001 | Paginated lists with infinite scroll  | 2026-10-28 |
| FEAT-009 | Organization pages                    | 2026-10-27 |
| FEAT-007 | Organizations                         | 2026-10-27 |
