---
name: fs-boards-module
description: Boards module reads boards and lanes from a directory
board: main
lane: todo
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

A prefactor: one module that owns reading a boards directory, so nothing else in the codebase needs to know its layout. Given a directory it lists the **Board**s in it, and for a board returns its name, **Prefix**, description and ordered **Lane**s; for a lane it returns `order`, `completed` and the **Lane workflow**. It is stateless and reads disk on every call. Nothing uses it yet — it replaces the lane-workflow reader in a later ticket.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] Every subdirectory of the given directory is a board, named after the directory; a directory with no subdirectories yields zero boards
- [ ] A lane is defined by `<lane>.md` in the board directory or by `<lane>/lane.md`; when both exist the directory form wins
- [ ] A board subdirectory without `lane.md` is not a lane, and `board.md` is never a lane
- [ ] An empty Lane file, and a Lane file with no frontmatter block, both define a lane; with no frontmatter the whole content is the workflow
- [ ] Lane frontmatter `order` (integer, optional) and `completed` (boolean, default false) are read; unknown keys are ignored
- [ ] Lanes are returned ordered by `order` ascending, ties by name, then lanes without `order` by name
- [ ] The workflow returned for a lane is the body only, without frontmatter
- [ ] Optional `board.md` frontmatter `prefix` and `description` are read; with no `board.md` the prefix is the directory name
- [ ] Asking for a board or lane that does not exist is distinguishable from one that exists and is empty
- [ ] Covered by direct tests against temp directories, in the style of the existing lane-workflow package tests

## Blocked by

None (can start immediately)
