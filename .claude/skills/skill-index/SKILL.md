---
name: skill-index
description: Start here to pick a Beacon skill. A navigation-only index of every project skill, saying what each is for, when to use it and where it lives, so you load only the one you need. Use when unsure which skill fits a task, or to see which skills exist.
---

# Skill index

This file is for navigation only: it says which skill to use, not how to do the work. Load only the skill you pick,
by invoking it (`/e2e`) or reading its `SKILL.md`.

## Skills

| Skill           | Use it to                                                                                  | Not for                                     | File                                    |
|-----------------|--------------------------------------------------------------------------------------------|---------------------------------------------|-----------------------------------------|
| `e2e`           | Test the whole app in a real browser against a throwaway stack                             | Server-only changes (`e2e-backend`)         | `.claude/skills/e2e/SKILL.md`           |
| `e2e-backend`   | Test the server alone over HTTP: contracts, auth, validation, permissions, limits, storage | UI or browser session behavior (`e2e`)      | `.claude/skills/e2e-backend/SKILL.md`   |
| `readme-sync`   | Decide whether a change needs a README update, fix stale mentions and write it             | Tracking problems (`issue-tracker`)         | `.claude/skills/readme-sync/SKILL.md`   |
| `issue-tracker` | Log, update, resolve or list bugs, gaps, security problems and debt in `docs/issues.md`    | Documenting how things work (`readme-sync`) | `.claude/skills/issue-tracker/SKILL.md` |
| `build-feature` | Keep `docs/roadmap.md` and build a feature from brief to server, client, tests and docs    | Fixing a bug (`issue-tracker`)              | `.claude/skills/build-feature/SKILL.md` |
| `design-system` | Build, change or review client UI: surfaces, type, sections, tables, badges, forms, copy   | Data and session logic (client README)      | `.claude/skills/design-system/SKILL.md` |

## By task

| Task                                                     | Skill                                                              |
|----------------------------------------------------------|--------------------------------------------------------------------|
| Build a feature, or add, reorder or start a roadmap item | `build-feature`                                                    |
| Verify a server change end to end                        | `e2e-backend`                                                      |
| Verify a change that touches the client                  | `e2e`                                                              |
| Build or restyle a page, component, table or form        | `design-system`                                                    |
| Finished a code change, or about to commit               | `readme-sync`                                                      |
| Found a real problem outside the current task            | `issue-tracker`                                                    |
| A test failure that already exists in committed code     | `issue-tracker`                                                    |
| Fixed a tracked issue                                    | `issue-tracker` to resolve it, then `readme-sync`                  |
| "What's broken?"                                         | `issue-tracker`                                                    |
| "What should I work on next?"                            | `build-feature` for the roadmap, `issue-tracker` for open problems |

## Keeping this index current

When a skill is added, renamed or removed, update its rows here in the same change. Keep each row to one line; the
details belong in the skill itself.
