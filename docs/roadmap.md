# Roadmap

Features Beacon builds next, grouped into milestones that ship in order. Within a milestone, entries are in build order,
so the top entry of the first milestone is built first. Maintained with the `build-feature` skill
(`.claude/skills/build-feature/SKILL.md`), which defines the entry format and takes an item from here to done. Problems
in what already exists live in [`issues.md`](issues.md); an item names the issues it resolves. **Area:** one or more of
`engine`, `server` (the control plane), `client`, `distribution` (the distribution plane and the SDK) or `infra`.
**Status:** Planned or In progress.

## v1 · Core flag management

A team runs real flags safely from the app: targeting, testing, rollouts, history, promotion and an audit trail, on a
stack that deploys and is checked on every push.

### FEAT-018 · CI and deployment

**Area:** infra · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Every push is checked automatically, and the whole stack runs in production from images.
- **Scope:** A workflow at the repository root that lints, type-checks and tests the engine, server and client; a client
  Dockerfile; migrations that run before the server starts; and a compose file with a guide for running everything.
- **Resolves:** `ISS-035`.
- **Open questions:** Where Beacon is hosted, whether CI publishes images to a registry, and whether repository tests
  run against a Postgres service in CI.

### FEAT-014 · Targeting rules with fallback values

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** A flag serves a different value to each audience, and a defined value when no rule matches or the flag is
  off.
- **Scope:** An ordered list of rules on a flag, each a rule expression with a value of the flag's type, plus a default
  value when none match and an off value when the flag is disabled or outside its schedule; edited in the flag modal.
- **Out of scope:** Percentage rollouts, which `FEAT-006` adds.
- **Open questions:** Whether rules are rows of their own or a JSON column on the flag, how today's `expression` and
  `value` migrate, and whether a `BOOLEAN` flag's off value is always `false`.

### FEAT-015 · Flag testing

**Area:** engine, server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users see what a flag returns for sample data, and why, before services rely on it.
- **Scope:** Flag evaluation in `evaluation-engine` (enabled, schedule, rules in order, then the default and off values)
  for the SDK to reuse, a route that evaluates a flag against JSON data and returns the value, the matched rule and the
  reason, and a test panel in the flag modal.
- **Depends on:** `FEAT-014`.
- **Open questions:** Whether it tests unsaved edits or only the saved flag.

### FEAT-026 · Context schema

**Area:** engine, server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users see which attributes their services send, pick them while writing a rule, and are warned about an
  unknown attribute, a wrong type or an unexpected value before saving.
- **Scope:** A project's list of attributes, each a path, a type, a description, optional allowed values and an
  identifier mark, added by hand or from sample JSON; live rule checks that warn but never block; the flags using each
  attribute; and sample data for the flag test panel.
- **Out of scope:** Boolean literals in the rule language, and learning attributes from SDK traffic (`FEAT-027`).
- **Depends on:** `FEAT-014`, `FEAT-015`.

### FEAT-006 · Rollout strategies

**Area:** engine, server, client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** A flag turns on for a percentage of subjects, or ramps up over time.
- **Scope:** `RolloutStrategy` with `PERCENTAGE` and `GRADUAL` (`docs/data-model.jdl`), managed on a flag and applied
  wherever flags are evaluated, bucketing subjects by an identifier attribute from the context schema.
- **Depends on:** `FEAT-026`.
- **Open questions:** Whether each rollout picks its identifier attribute or the project sets a default one.

### FEAT-005 · Flag version history

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Every flag update keeps a snapshot, and users can see what a flag looked like at each version.
- **Scope:** Write a `FlagVersion` snapshot (`docs/data-model.jdl`) in the same transaction as each update, list a
  flag's versions, and show them in the client.
- **Open questions:** Whether users can restore an old version.

### FEAT-020 · Flag promotion

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users copy one or several flags from one environment to another in one step, after seeing what will change.
- **Scope:** A preview comparing the chosen flags in the source and target environments, and a route that applies them
  all or none, creating missing flags and checking each target flag's `version`; with an environment comparison view.
- **Depends on:** `FEAT-014`, `FEAT-006`.
- **Open questions:** Whether promotion copies `enabled` as well as rules, values, schedule and rollout, and which
  actions it needs in the source and the target.

### FEAT-016 · Account management

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users change their name, picture and email, and delete their account.
- **Scope:** Routes to update the profile, to change the email with confirmation from the new address, and to delete
  the account, which signs it out everywhere, revokes its personal API keys and ends its memberships; with forms on the
  account page.
- **Open questions:** What happens to organizations and projects the user is the last owner of, whether a picture is an
  upload or a URL, and what an email change does to a linked Google sign-in.

### FEAT-022 · Flag search, tags and archive

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users find flags quickly in a large environment and retire flags without losing their history.
- **Scope:** Search by key and name, tags with a tag filter, an archived state that hides a flag from the list without
  deleting it, and marking a flag temporary or permanent.
- **Open questions:** Whether tags are free text or picked from a project list, whether an archived flag still serves
  its values, and whether tags and the temporary mark are shared across environments.

### FEAT-012 · Audit trail

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-28

- **Goal:** Owners see who changed a project's access and settings, what changed and when.
- **Scope:** An append-only record written in the same transaction as each change to members, roles, policies,
  invitations, API keys, environments and the project, with a paged list route and a page in the project.
- **Open questions:** Whether flag changes (beside `FEAT-005`'s versions), denied requests and organization changes are
  recorded, and how long records are kept.

## v2 · Teams, automation and billing

Scripts, AI tools and other systems work with Beacon, larger teams get finer access and approvals, and organizations
pay for Pro.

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
  and whether it is a Pro feature.

### FEAT-024 · Webhooks and Slack notifications

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Teams hear about flag changes where they already work, and other systems can react to them.
- **Scope:** Project webhooks that receive a signed request for each flag change, with retries, and Slack messages for
  changes in a channel; managed on a project page.
- **Open questions:** Which events beside flag changes are sent, whether events come from `FEAT-012`'s audit records,
  and whether Slack uses an app install or an incoming webhook URL.

### FEAT-008 · Organization billing

**Area:** server · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Owners subscribe an organization to Pro through Razorpay and buy extra seats; Beacon enforces each plan's
  limits and falls back to Free when payment stops.
- **Scope:** Free and Pro plans in config, Pro monthly or yearly in INR with included seats plus seats owners buy;
  routes to subscribe, change seats, cancel at period end and list invoices; a signature-verified webhook; and limits
  on projects, members, environments and flags.
- **Out of scope:** Trials, GST invoices with a GSTIN, usage-based pricing (needs `FEAT-004`), and blocking flag
  evaluation over billing.
- **Depends on:** `FEAT-007`.
- **Open questions:** How a base price plus seats maps onto Razorpay's plan-times-quantity subscriptions, and how seat
  and period changes apply to UPI and e-mandate subscriptions.

### FEAT-010 · Billing pages

**Area:** client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Owners upgrade to Pro, buy seats, cancel and see invoices in the app, and everyone sees when a plan limit
  stops them.
- **Scope:** A billing page under `/organizations/[orgKey]` with the plan, usage against limits, seats and invoices,
  Razorpay Checkout for upgrading, a past-due banner, and an upgrade prompt when a create hits a limit.
- **Depends on:** `FEAT-008`, `FEAT-009`.

### FEAT-017 · GitHub sign-in

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-29

- **Goal:** Users sign up and sign in with GitHub, which the landing page already advertises.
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

| ID       | Title                                | Date       |
|----------|--------------------------------------|------------|
| FEAT-001 | Paginated lists with infinite scroll | 2026-10-28 |
| FEAT-009 | Organization pages                   | 2026-10-27 |
| FEAT-007 | Organizations                        | 2026-10-27 |
