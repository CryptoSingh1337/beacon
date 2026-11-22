# Roadmap

Features Beacon builds next, grouped into milestones that ship in order. Within a milestone, entries are in build order,
so the top entry of the first milestone is built first. Maintained with the `build-feature` skill
(`.claude/skills/build-feature/SKILL.md`), which defines the entry format and takes an item from here to done. Problems
in what already exists live in [`issues.md`](issues.md); an item names the issues it resolves. **Area:** one or more of
`engine`, `server` (the control plane), `client`, `distribution` (the distribution plane and the SDK) or `infra`.
**Status:** Planned or In progress.

## v3 · SDK and distribution

Services check flags in-process through the SDK, every change reaches them as it happens, and Beacon learns which flags
and attributes they use.

### FEAT-003 · Distribution plane for live flag updates

**Area:** distribution, server, infra · **Status:** In progress · **Added:** 2026-10-27

- **Goal:** [Centrifugo](https://github.com/centrifugal/centrifugo), run apart from the control plane, holds every SDK
  connection and pushes each flag change to the services in its environment. The control plane only manages flags.
- **Scope:** The proof of concept publishes flag creates, edits and on/off after they commit, issues Centrifugo tokens
  for API keys, and replays missed changes on reconnect over WebSocket. Left: publishing every other write that changes
  what an SDK holds (approved change requests, restore, promote, archive, unarchive, delete, environment delete and
  segment edits), a delete event, the project's segments in the SDK state, and Redis when Centrifugo runs on several
  nodes.
- **Out of scope:** Centrifugo PRO features, a connection server of Beacon's own, and a PostgreSQL outbox.
- **Depends on:** `FEAT-002`.
- **Open questions:** Whether a segment edit publishes the segment or every flag that uses it, and how SDKs order
  publications from a PATCH, which doesn't change `version`.

### FEAT-004 · Go service SDK

**Area:** distribution, engine · **Status:** Planned · **Added:** 2026-10-27

- **Goal:** A Go service checks flags in-process from a local cache that the distribution plane keeps current.
- **Scope:** The proof of concept in `go-sdk/` connects with a project API key, reconnects, and keeps one environment's
  flags in memory. Left: a package services import in place of the demo `main`, flags evaluated with
  `evaluation-engine` (rules, segments, rollouts and schedules) from cached compiled rules, and usage reported in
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
- **Open questions:** How long counts are kept, and the stale threshold.

## Done

| ID       | Title                                 | Date       |
|----------|---------------------------------------|------------|
| FEAT-034 | Resend email delivery                 | 2026-11-15 |
| FEAT-023 | Change requests                       | 2026-11-09 |
| FEAT-033 | MCP OAuth sign-in                     | 2026-11-08 |
| FEAT-019 | MCP server                            | 2026-11-08 |
| FEAT-021 | Segments                              | 2026-11-07 |
| FEAT-002 | API key authentication                | 2026-11-07 |
| FEAT-028 | Account deletion                      | 2026-11-05 |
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
