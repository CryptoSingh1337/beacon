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

## Done

| ID | Title | Date |
|----|-------|------|
