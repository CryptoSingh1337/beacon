---
name: build-feature
description: Build a Beacon feature in a fixed order, from a roadmap item or a request to finished code. Frames the item, gets a brief approved, changes the data model, builds the server, then the client as its own round, verifies, syncs the docs and closes the item. Also keeps docs/roadmap.md, the features to build grouped into ordered milestones. Use when asked to build, add or implement a feature, to pick up, add, reorder or plan a roadmap item, or "what should we build next?".
---

# Building a feature

A feature goes through the same steps every time, and each step gates the next: no code before the brief is approved,
and no client work until the server round is done and the user asks for it. `docs/roadmap.md` says what to build and in
which order.

This skill is for new capability. A bug or a small fix to existing behavior goes through `issue-tracker` and is fixed
directly.

## The roadmap

```markdown
# Roadmap

<one-paragraph header with the legend>

## v1 · <theme>

<one-line goal: what the milestone lets users do>

### FEAT-001 · <title>
...

## v2 · <theme>

...

## Done

| ID | Title | Date |
|----|-------|------|
```

- **Milestones** (`## v1 · <theme>`, then `v2`, ...) ship in order and hold full entries in build order, so the top
  entry of the first milestone is built first. An item in progress sits at the top of its milestone.
- A milestone whose last item finishes is deleted, and the next one becomes the first. Add, rename, split or merge
  milestones only when the user asks.
- **Done** is one table row per finished item, newest first. The full entry is deleted; `git log -S 'FEAT-001' --
  docs/roadmap.md` finds it.
- Keep the header, the milestone format and **Done** as they are.
- The landing page's roadmap section, `control-plane-client/app/components/landing/Roadmap.vue`, lists every item by
  a short name. Every operation below updates it in the same change: an item added, moved or dropped there too, and a
  finished item moved into `today`.

An entry, for example (not a real item):

```markdown
### FEAT-007 · Flag tags

**Area:** server, client · **Status:** Planned · **Added:** 2026-11-02

- **Goal:** Users tag flags and filter an environment's flags by tag.
- **Scope:** Tags on a flag, set on create and update, and a tag filter on the flags list and page.
- **Out of scope:** Tags shared across environments.
- **Depends on:** `FEAT-001`.
- **Open questions:** Whether tags are free text or picked from a project list.
```

| Field          | Rule                                                                                           |
|----------------|------------------------------------------------------------------------------------------------|
| ID             | `FEAT-` and three digits. Next = highest ID in the file, plus one. Never reuse or renumber     |
| Title          | One line naming the capability, not the work: "Flag tags", "API key authentication"            |
| Area           | One or more of `engine`, `server`, `client`, `distribution` or `infra`                         |
| Status         | `Planned` or `In progress`                                                                     |
| Added          | Absolute date it was added, `YYYY-MM-DD`                                                       |
| Goal           | Required. What a user or caller can do once it's done                                          |
| Scope          | Required. What's in, in a sentence or two                                                      |
| Out of scope   | Optional. What's deliberately left out                                                         |
| Depends on     | Optional. Items that must be done first                                                        |
| Resolves       | Optional. Issues in `docs/issues.md` it closes                                                 |
| Open questions | Optional. Decisions the user must make before or during the brief                              |

| Operation | How                                                                                                      |
|-----------|----------------------------------------------------------------------------------------------------------|
| Add       | Write an entry where the user asks, or last in its milestone. Tell the user its ID, title and milestone  |
| Reorder   | Move entries within or between milestones; IDs never change. An item never sits above one it depends on  |
| Start     | Set `In progress` and move it to the top of its milestone                                                |
| Finish    | Delete the entry and add a row at the top of **Done** with today's date, in the commit that finishes it  |
| Drop      | Delete the entry when the user decides not to build it. No row in **Done**                               |

## 1. Frame

1. Take the item from `docs/roadmap.md`. For a request that isn't there, add it first. Set it `In progress`.
2. Read the README of each area it touches, the entities it touches in `docs/data-model.jdl`, the issues it resolves,
   and open issues in the same area (`rg -n -i '<term>' docs/issues.md`).
3. Read the closest existing feature of the same shape end to end, from route to repository and from page to
   composable. The new code follows it.

## 2. Brief

Write the brief in the conversation, in plan mode when it's available, and get the user's approval before any code.
Settle the item's open questions here, not halfway through the build.

| Section        | Holds                                                                                             |
|----------------|---------------------------------------------------------------------------------------------------|
| Goal           | From the entry, sharpened                                                                         |
| Data model     | New or changed entities and columns, checked against `docs/data-model.jdl`                        |
| API            | Route rows (route, body, action, success) and status rows (status, when), as in the server README |
| Authorization  | The action each route needs, any new action, and the absolute resource path it checks             |
| Client         | Pages and components, query keys, and the action that shows each control. Marked as a later round |
| Verification   | Tests to add, and the e2e skill that runs                                                         |
| Out of scope   | What the feature leaves out                                                                       |
| Open questions | Anything still undecided                                                                          |

Plan only what the feature needs: no speculative routes, options, helpers or abstractions. If the brief outgrows one
round of work, split it into several roadmap items.

Steps 4 and 5 cover the control plane and the client. Work in another component, such as the engine, the distribution
plane or the SDK, follows that component's README. A feature that starts a new component also lays out its directory,
module and README in the brief, after `control-plane-server/`, and adds it to the root README's layout and the
component list at the top of `AGENTS.md` when it lands.

## 3. Data model

- Check `docs/data-model.jdl` before changing the schema, and update it in the same change.
- Per-user bookkeeping goes in `user_metadata`, not new `users` columns. A public string ID is a generated `key`
  column; BIGINT ids and foreign keys stay.
- Add a migration pair, `migrations/0000NN_<name>.up.sql` and `.down.sql`, with the next number. The down migration
  undoes everything the up one did, including the rows it seeded and the rows that point at them.
- A new action is a row a migration seeds, plus a constant in `internal/core/domain/domain.go`.

## 4. Server round

Build inside out, following "Adding a service" and "Adding a repository" in the server README:

1. Domain types and errors in `internal/core/domain/`.
2. Ports in `internal/core/port/inbound.go` and `outbound.go`.
3. The repository in `internal/adapter/outbound/postgres/`: an `XEntity` in `entity.go` per table, an `XProjection`
   in `projection.go` per query-shaped struct. A counter changes in SQL (`version = version + 1`) in its own method.
4. The domain service in `internal/core/service/`.
5. The application service in `internal/application/`. Atomic work goes in `Transactor.WithinTx`; email goes after
   the commit, and a failed send is logged and reported to the caller.
6. The handler in `internal/adapter/inbound/rest/handlers/`, with its own request type and binding. New domain errors
   get a status in `statusFor` in `handlers/errors.go`.
7. One `e.GET(path, v1(handler), can(action))` line per route in `internal/adapter/inbound/rest/routes.go`.
8. Tests beside the code, in the style of the neighboring `_test.go` files.

Verify in `control-plane-server/`:

- `go vet ./...` and `go test ./...`, with `BEACON_TEST_DATABASE_URL` set when repositories changed (server README,
  Tests).
- The two layer checks under Architecture in the server README print nothing.
- `e2e-backend` for the new and changed routes.

Then run `readme-sync`, report the round and stop. Keep the item `In progress` until the client round is done, or
finish it now if the feature has no client part.

## 5. Client round

Start only when the user asks.

1. A proxy route in `server/api/` that calls Beacon through `beaconSessionFetch`.
2. A composable in `app/composables/` that returns query options and write functions, with its key in
   `app/utils/keys.ts`. Writes send the CSRF headers.
3. Pages and components call `useQuery` and `useMutation`; a mutation's hooks toast, invalidate the changed keys,
   then close or navigate. Controls show only when `useProjectAccess().can(...)` allows their action.
4. Follow the `design-system` skill for layout, tables, forms and copy, and reuse the client README's shared pieces.
   Tables show short columns only; a row click opens the long content. A new project section follows "Adding a
   project section".

Verify in `control-plane-client/` with `pnpm lint` and `pnpm typecheck`, then run `e2e`.

## 6. Finish

1. Run `readme-sync`, including the root README's Status table.
2. Resolve the issues the item resolves with `issue-tracker`, and log real problems found on the way.
3. Finish the item in `docs/roadmap.md`.
4. Report what changed, how it was verified, and what's left.
5. Commit only when asked, per AGENTS.md. Each round can be its own commit, with its docs, issues and roadmap changes.

## Rules

- One item in progress at a time unless the user says otherwise.
- A change of scope during the build goes back to the user and into the brief before the code.
- Keep each roadmap field to a sentence or two. Designs go in the brief and the READMEs, not the roadmap.
- Use backticks for code, paths, routes and actions, and absolute dates only.
- Don't change the roadmap's structure, field names or vocabulary without asking; update this skill and the file's
  header together.
