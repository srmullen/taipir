---
name: fs-boards-init-scaffold
description: taipir init scaffolds a board
board: main
lane: done
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
depends-on: fs-boards-from-boards-dir
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

A new project is usable immediately and teaches its owner how to shape it: `taipir init` creates one **Board** with a single lane whose **Lane workflow** explains how to add lanes, and a seed task asking for the project's lanes to be defined.

Constraint: this repo's own tracker (`taipir/`) stays on the legacy layout until `fs-boards-docs-and-dogfood`. Do not modify `taipir/` data, `taipir.toml`, or reinstall the installed `taipir` binary as part of this ticket.

## Acceptance criteria

- [ ] `init` creates `taipir.toml`, `tasks_dir`, `boards_dir`, `users_dir`, the Execution skill and `.gitignore`
- [ ] The generated `taipir.toml` sets `boards_dir` and contains no `lanes` or `boards` keys
- [ ] `init` creates one board, named by `--board`, defaulting to `main`
- [ ] That board has a single `todo` Lane file whose workflow explains that lanes are files in the board directory, both Lane file forms, the `order` and `completed` settings, and how to add lanes specific to the project
- [ ] `init` creates a seed task with that board and lane whose job is to define the project's lanes and write their workflows
- [ ] `taipir build` on a freshly initialised project succeeds, and `taipir list` shows the seed task
- [ ] Re-running `init` on an existing project keeps its current refuse-or-skip behaviour and overwrites nothing
- [ ] Covered at the CLI seam

## Blocked by

- `fs-boards-from-boards-dir`
