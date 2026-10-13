---
name: users-cli-surface
description: Design the CLI command surface for managing users (create/list/show/update)
board: main
lane: done
tags: wayfinder:grilling
created-at: "2026-08-06"
created-by: seanmullen
parent: users-and-agents
depends-on: users-schema-and-layout,users-sqlite-store
assigned-to: seanmullen
---

## Question

What's the CLI command surface for managing users — new top-level commands (e.g. `taipir user create/list/show/update`) analogous to the existing `taipir create/list/show`, or a `--kind` extension of existing commands? What flags does `create` need for each kind (human vs agent), and what does the interactive prompt flow look like for creating an agent (system prompt entry, skills directory setup)?

## Comments

Resolved via `/grill-with-docs`. Decision:

- Nested `taipir user <verb>` command group (`create`, `list`, `show`) — the first nested group in this CLI, but User is genuinely a second top-level noun now, not a `--kind`-selected variant of Task.
- No `taipir user update` — mirrors Task, which has never had one either.
- `taipir build` extended to also rebuild the `users` table in the same pass (one "rebuild everything" command, since tasks/users share one SQLite connection). `taipir user sync <file>` added as a twin to `taipir sync`, not merged into it — sync is inherently per-entity.
- `taipir user create` flags: `--name`, `--kind` (required, `human`|`agent`, numbered-prompt when omitted), `--description`, `--created-by`. Writes frontmatter only — body (system prompt) stays empty, filled in by hand-editing `user.md` afterward, mirroring how `taipir create` never sets `Task.BodyMD`.
- No `skills/` scaffolding on agent creation — created when the first skill is actually added.
- `taipir user list`: `QueryAll()` + in-memory `--kind` filter (`user.Filter{Kind}`, no dedicated store query per docs/adr/0020). Columns: `NAME KIND DESCRIPTION CREATED-BY`.
- `taipir user show <name>`: prints non-empty fields like `taipir show`, plus a live `skills/` presence/count for agents.

Recorded in `docs/adr/0021-user-cli-surface.md`.
