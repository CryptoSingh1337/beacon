# AGENTS.md

Beacon is a feature flag platform: `evaluation-engine/` (Go rule engine), `control-plane-server/` (Go API) and
`control-plane-client/` (Nuxt app). Read the README of the area you change. The data model is `docs/data-model.jdl`;
known problems are in `docs/issues.md`, and the features to build next, by milestone and in order, in `docs/roadmap.md`.

## Skills

`skill-index` maps tasks to skills; load only the one you need. Build a new feature with `build-feature`. Build or
change client UI with `design-system`. After a change, run `readme-sync`. Log problems outside the task with
`issue-tracker`.

## Code

- Build only what the task needs. Prefer readable, explicit code over abstractions.
- No code comments. Explanations go in the README or your reply.
- Server (ports and adapters; see Architecture in its README):
  - One plain `e.GET(path, v1(handler), can(action))` line per route in `routes.go`. Each handler has its own
    request type and binding; no registration or bind helpers.
  - `XEntity` in `entity.go` maps a table; a query-shaped struct is an `XProjection` in `projection.go`.
  - Counters change in SQL (`version = version + 1`) in a dedicated repository method, never `++` then `Update`.
  - Send email after the transaction commits. On failure keep the record, log it and tell the caller.
  - Check `docs/data-model.jdl` before a schema change. Per-user bookkeeping goes in `user_metadata`, not new `users`
    columns. Public string IDs are a generated `key` column; BIGINT ids and foreign keys stay.
  - Routes take actions, roles and policies by id, as lists where a route acts on several; policy documents name
    actions.
  - Resources are absolute paths from the app root (`project/<key>/...`), never relative to a project.
- Client: composables are services that return query options; pages call `useQuery` and `useMutation`. See Data in its
  README.

## Git

- Commit only when asked, directly on `master`. Never push unless asked.
- The message is one subject line of at most 72 characters naming the main change: no body, no co-author or AI
  attribution trailers.
