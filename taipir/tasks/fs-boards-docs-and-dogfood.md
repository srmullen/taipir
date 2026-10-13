---
name: fs-boards-docs-and-dogfood
description: Docs, Execution skill text, and migrating this repo's own project
board: main
lane: done
tags: ready-for-agent
created-at: "2026-10-13"
created-by: seanmullen
parent: filesystem-defined-boards-and-lanes
depends-on: fs-boards-web-ui,fs-boards-all-and-unassigned-views,fs-boards-execute-completed-lanes,fs-boards-init-scaffold,fs-boards-migrate-command
---

## Parent

`filesystem-defined-boards-and-lanes` (spec). Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md.

## What to build

Everything an agent or contributor reads describes the new layout, and this repo's own taipir project uses it. This is the one ticket that modifies `taipir/` data and `taipir.toml`.

## Acceptance criteria

- [ ] `CLAUDE.md`, `README.md`, `CONTRIBUTING.md` where affected, and the agent issue-tracker doc describe `boards_dir`, Lane files, optional `board`/`lane`, the unassigned filter and `taipir migrate`, with no mention of `lanes` in `taipir.toml`, the default board or hidden lanes
- [ ] The issue-tracker doc's instructions for closing a task and for the wayfinder frontier query refer to `completed` lanes instead of lane names
- [ ] The shipped **Execution skill** text tells an agent to fetch its task's Lane workflow using the task's board
- [ ] Example projects are converted to the new layout
- [ ] This repo's `taipir/` project is migrated with `taipir migrate`, with a board name chosen by the maintainer for the old default board (ask; do not invent one)
- [ ] After migration `taipir build` succeeds and every pre-existing task is listed with its lane unchanged
- [ ] `GLOSSARY.md` and ADR 0028 still match the shipped behaviour; any drift found during implementation is corrected in them

## Blocked by

- `fs-boards-web-ui`
- `fs-boards-all-and-unassigned-views`
- `fs-boards-execute-completed-lanes`
- `fs-boards-init-scaffold`
- `fs-boards-migrate-command`
