---
name: issue-tracker
description: Track Beacon's bugs, gaps, security problems and tech debt in docs/issues.md, using a fixed entry format. Log a new issue, update one, resolve one, or list what's open. Use when asked to log, record, track, list, triage or close an issue, bug or gap, when a fix resolves a tracked issue, or when you notice a real problem outside the current task's scope.
---

# Tracking issues

`docs/issues.md` is the single list of known problems in Beacon: what is wrong, where, how much it matters, and how it
was resolved. Git history holds the rest, so entries stay short.

## The file

```markdown
# Issues

<one-paragraph header with the legend>

## Open

### ISS-001 · <title>
...

## Resolved

| ID | Title | Resolution | Date |
|----|-------|------------|------|
```

- **Open** holds full entries in ID order, oldest first. New entries go at the end.
- **Resolved** is one table row per closed issue, newest first. The full entry is deleted; `git log -S 'ISS-001' --
  docs/issues.md` finds it and the commit that closed it.
- Keep the header and the section names as they are.

## An entry

For example (not a real issue):

```markdown
### ISS-007 · Accepting an expired invitation answers 500

**Type:** Bug · **Area:** server/invitations · **Severity:** High · **Status:** Open · **Found:** 2026-10-24

- **Problem:** `POST /accept-invitation` with an expired token answers `500` instead of `404`.
- **Repro:** Create an invitation, set its `expires_at` in the past, then accept it while signed in as the invitee.
- **Where:** `InvitationDomainService.Accept` in `internal/core/service/invitation.go`.
- **Impact:** The invitee sees "internal server error" instead of "This invitation is no longer valid".
- **Fix:** Map the expired case to `domain.ErrNotFound`.
```

| Field    | Rule                                                                                                        |
|----------|-------------------------------------------------------------------------------------------------------------|
| ID       | `ISS-` and three digits. Next = highest ID in the file, open or resolved, plus one. Never reuse or renumber |
| Title    | One line naming the problem, not the fix: "X does Y", "No way to Z"                                         |
| Type     | `Bug`, `Gap`, `Security` or `Debt` (below)                                                                  |
| Area     | `engine`, `server`, `client` or `infra`, optionally `/<part>`: `server/auth`, `client/data`                 |
| Severity | `Critical`, `High`, `Medium` or `Low` (below)                                                               |
| Status   | `Open` or `In progress`                                                                                     |
| Found    | Absolute date it was logged, `YYYY-MM-DD`                                                                   |
| Problem  | Required. What happens, and for a bug what should happen instead                                            |
| Repro    | Required for a `Bug`: the shortest steps or request that shows it. Omit for other types                     |
| Where    | Required. Files, functions, routes or pages, so the next person can start there                             |
| Impact   | Required. Who hits it and what it costs them                                                                |
| Fix      | Optional. The likely fix or the decision taken, in a sentence. No code                                      |
| Notes    | Optional. Links to related issues (`ISS-003`), workarounds, open questions                                  |

### Type

| Type       | Use for                                                                                   |
|------------|-------------------------------------------------------------------------------------------|
| `Bug`      | The code does something other than what it, its README or its API contract says it should |
| `Gap`      | Something the product needs or implies is missing or only partly done                     |
| `Security` | A way to read, change or deny access to something without permission, or to leak secrets  |
| `Debt`     | Works today but is fragile, duplicated or hard to change, with a concrete cost            |

### Severity

| Severity   | Meaning                                                                                  |
|------------|------------------------------------------------------------------------------------------|
| `Critical` | Data loss, a security hole that is exploitable now, or the app unusable for everyone     |
| `High`     | A core flow is broken or wrong with no reasonable workaround                             |
| `Medium`   | Wrong or missing behavior with a workaround, or limited to some users or setups          |
| `Low`      | Edge cases, cosmetic problems, or limits that only matter at a scale Beacon isn't at yet |

## Operations

### Log an issue

1. **Confirm it.** Reproduce a bug, or point at the code that shows it. Don't log guesses; if something only looks
   wrong, check first or say so to the user instead.
2. **Check for duplicates.** Search titles and key terms in both sections:
   `rg -n -i '<term>' docs/issues.md`. If it's already there, update that entry instead.
3. **Write one entry per problem**, in the format above, at the end of **Open**.
4. **Tell the user** the ID and title.

### Update an issue

Edit fields in place: new findings in Problem, Where or Notes, a changed severity, or `In progress` when work starts.
Don't add dated change logs to an entry; git keeps them.

### Resolve an issue

1. Delete the entry from **Open**.
2. Add a row at the top of the **Resolved** table:

   | Resolution             | When                                             |
   |------------------------|--------------------------------------------------|
   | `Fixed`                | The fix is in this commit or an earlier one      |
   | `Won't fix: <reason>`  | Accepted as is, with the reason in a few words   |
   | `Duplicate of ISS-NNN` | Another entry covers it                          |
   | `Not a bug: <reason>`  | It works as intended                             |

3. Resolve in the same commit as the fix, so the commit that closes the issue also contains the fix.
4. If the README lists the problem, such as under the server's "Known gaps", run the `readme-sync` skill to remove it.

### List or triage

Read **Open** and summarize by severity, then area: ID, title and one line each. When asked what to work on next,
recommend from the highest severity down, and mention cheap fixes in lower ones.

## While doing other work

When you find a real problem outside the task you're on, don't fix it silently and don't drop it: log it, and mention
it in your reply. Fix it now only if it's in scope or the user asks.

## Rules

- Keep each field to a sentence or two. Long investigations go in the conversation or the commit, not the file.
- Use backticks for code, paths, routes and permissions, and absolute dates only.
- Never put secrets, tokens, personal data or real user emails in an entry.
- Don't change the file's structure, field names or vocabulary. If a new kind of issue doesn't fit, ask the user before
  extending it, then update this skill and the file's header together.
- Don't commit unless asked.
