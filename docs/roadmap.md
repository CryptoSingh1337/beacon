# Roadmap

Features Beacon builds next, in the order it builds them. Maintained with the `build-feature` skill
(`.claude/skills/build-feature/SKILL.md`), which defines the entry format and takes an item from here to done. Problems
in what already exists live in [`issues.md`](issues.md); an item names the issues it resolves. **Area:** one or more of
`engine`, `server` (the control plane), `client`, `distribution` (the distribution plane and the SDK) or `infra`.
**Status:** Planned or In progress.

## Next

### FEAT-001 · Paginated lists with infinite scroll

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Lists load one page at a time, and list pages fetch the next page as the user scrolls.
- **Scope:** Server: keyset pagination on `id` with a capped `limit` and a next cursor on every list route. Client: list
  composables return infinite query options, and pages call Pinia Colada's `useInfiniteQuery`.
- **Out of scope:** `/actions` and `/projects/access`, which are lookups and stay whole.
- **Resolves:** `ISS-022`.
- **Open questions:** How pickers that need every item (roles, environments) get them: a search or "load more".

### FEAT-007 · Organizations

**Area:** server · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Projects belong to an organization. Its owners and admins create its projects and act as `OWNER` on each;
  members see only the projects they're added to.
- **Scope:** An `Organization` with a generated `key`, `OWNER`, `ADMIN` and `MEMBER` roles, a personal organization at
  signup, organization invitations, and routes under `/organizations/:orgKey`, while project routes and resource paths
  stay as they are. Existing projects move into their earliest current owner's personal organization.
- **Out of scope:** Moving a project between organizations, and custom organization roles or policies.

### FEAT-009 · Organization pages

**Area:** client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Users switch between their organizations and manage each one's projects, members and settings in the app.
- **Scope:** An organization switcher above the project switcher, which then lists only that organization's projects,
  and `/organizations/[orgKey]` pages for its projects, members, invitations and settings.
- **Depends on:** `FEAT-007`.

### FEAT-002 · API key authentication

**Area:** server · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Services and scripts call Beacon with a project or personal API key instead of a user session.
- **Scope:** Accept a key on requests, refuse expired and revoked ones, limit a project key to its scoped actions, and
  update `last_used_at` at most once a minute.
- **Open questions:** Which header carries the key, which routes accept one, and what a personal key may do.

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

### FEAT-005 · Flag version history

**Area:** server, client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** Every flag update keeps a snapshot, and users can see what a flag looked like at each version.
- **Scope:** Write a `FlagVersion` snapshot (`docs/data-model.jdl`) in the same transaction as each update, list a
  flag's versions, and show them in the client.
- **Open questions:** Whether users can restore an old version.

### FEAT-006 · Rollout strategies

**Area:** engine, server, client · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** A flag turns on for a percentage of subjects, or ramps up over time.
- **Scope:** `RolloutStrategy` with `PERCENTAGE` and `GRADUAL` (`docs/data-model.jdl`), managed on a flag and applied
  wherever flags are evaluated.
- **Open questions:** Which value in the evaluated data identifies a subject for stable bucketing.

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

## Done

| ID | Title | Date |
|----|-------|------|
