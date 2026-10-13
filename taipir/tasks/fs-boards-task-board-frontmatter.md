---
name: fs-boards-task-board-frontmatter
description: Tasks name their board in frontmatter; board and lane are optional
board: main
lane: done
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

A **Task** lives flat in `tasks_dir` and names its board in an optional `board:` frontmatter field instead of by which directory it sits in. `lane:` becomes optional too. Taipir accepts any value for either, including none and values that match nothing, everywhere a task is read or written. Boards are still defined in `taipir.toml` at this stage, and a task with no `board:` still counts as being on the default board; both of those change in `fs-boards-from-boards-dir`.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] `board` is parsed from and formatted to task frontmatter; it is omitted from the file when empty
- [ ] Tasks are read with a single flat scan of `tasks_dir`; subdirectories are not scanned for tasks
- [ ] A task with no `lane` is valid; a task with no `board` is valid; all four set/unset combinations build, sync and show without error
- [ ] `taipir build` and `taipir sync` emit no error or warning for an unset or unknown `board` or `lane`
- [ ] `taipir create` writes new tasks into `tasks_dir` regardless of `--board`, and records `--board` in frontmatter; `--lane` is optional
- [ ] The interactive create flow lets board and lane be skipped
- [ ] `POST`, `PUT` and `PATCH /api/tasks` accept `board` as an ordinary optional field with no validation of `board` or `lane`; `PATCH` can clear either to empty
- [ ] Changing a task's board leaves its `lane` untouched
- [ ] Task responses include `board` from frontmatter
- [ ] The index stores `board` and `lane` as plain text with no constraint; sqlc-generated files are regenerated, not hand-edited
- [ ] Existing tests encoding directory-derived board membership and lane-membership warnings are rewritten or removed
- [ ] Covered at the CLI seam (command-execution helper, temp project, real SQLite), the HTTP seam (httptest, in-memory SQLite) and the store contract tests

## Blocked by

None (can start immediately)
