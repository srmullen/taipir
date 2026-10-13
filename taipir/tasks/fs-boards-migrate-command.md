---
name: fs-boards-migrate-command
description: taipir migrate
board: main
lane: todo
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
depends-on: fs-boards-from-boards-dir
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

An existing project moves to the new layout with one command. `taipir migrate` reads a legacy `taipir.toml` (which every other command now refuses) and rewrites the project so that it loads and behaves as it did before.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] `taipir migrate` runs against a `taipir.toml` containing `lanes` and/or `boards`, using a dedicated legacy reader
- [ ] `--default-board <name>` is required whenever the old default board has tasks or lanes; without it the command fails before changing anything
- [ ] A board directory is created under `boards_dir` for the old default board and for each named board
- [ ] Each old lane becomes a Lane file whose `order` preserves its position in the old list
- [ ] An existing `workflows/<lane>.md` becomes the body of that lane's Lane file; lanes with no workflow doc get empty Lane files
- [ ] Lanes that were `hidden` become ordinary lanes; no task's `lane` is changed or removed
- [ ] `completed: true` is written into every lane the old completion logic treated as done, including the second-to-last-lane fallback case
- [ ] Every task is moved into the flat `tasks_dir` with `board:` set to its old board
- [ ] A per-board `prefix` override is written to that board's `board.md`
- [ ] `lanes` and `boards` are removed from `taipir.toml` and `boards_dir` is added; other keys and comments are preserved where practical
- [ ] The index is rebuilt at the end, and `taipir list` afterwards shows the same tasks with the same lanes
- [ ] Running `migrate` on a project with no legacy keys refuses and changes nothing
- [ ] When `taipir.toml` is a **Pointer**, the resolved project is migrated
- [ ] Covered at the CLI seam with a legacy fixture project in and assertions on the resulting files and command output

## Blocked by

- `fs-boards-from-boards-dir`
