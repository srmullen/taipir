---
name: users-store-and-cli
description: User file format/layout, SQLite store, and taipir user create/list/show/sync
lane: backlog
tags: ready-for-agent,enhancement
created-at: "2026-08-10"
created-by: Claude
parent: users-and-agents-implementation
---

## Parent

users-and-agents-implementation

## What to build

Add a new `pkg/user` package mirroring `pkg/task`'s shape: a `User` struct (`Name`, `Kind` (`human`|`agent`), `Description`, `CreatedAt`, `CreatedBy`, plus non-frontmatter `FilePath`/`BodyMD`/directory fields), with `Parse`/`Format`/`ParseFile`/`ParseDir`-equivalents for the directory-per-user layout: `<users_dir>/<name>/user.md` (fixed filename) plus a `skills/` subdirectory for agent-kind users (not scaffolded on creation — its presence is purely on-disk convention, never referenced from frontmatter, per `docs/adr/0018-user-schema-and-layout.md`).

Add `users_dir` to `pkg/config.Config` (new `toml:"users_dir"` field, default `"users"`, sibling to `tasks_dir`, resolved to an absolute path the same way `TasksDir` is in `Config.Resolve`).

Add a `users` table to the existing `schema.sql`/`queries.sql` (columns: `name` PK, `kind`, `description`, `created_at`, `created_by`, and the user's directory path) and regenerate the sqlc package under `pkg/store/sqlite/db/` — same connection/`db_path` as tasks, no parallel database (`docs/adr/0020-user-sqlite-store.md`). Add a `UserStore` interface with `Close`/`Build`/`Upsert`/`Delete`/`QueryAll`/`QueryByName` only — no hierarchy/lane/board methods, no dedicated `QueryByKind` (`QueryAll` + in-memory filtering covers it).

Add a nested `taipir user` Cobra command group: `create` (`--name`, `--kind` required, `--description`, `--created-by`; writes frontmatter only, body/system-prompt left empty for hand-editing, no `skills/` scaffolding), `list` (`QueryAll()` + in-memory `--kind` filter, columns `NAME KIND DESCRIPTION CREATED-BY`), `show <name>` (prints non-empty fields like `taipir show`, plus a live `skills/` presence/count for agent-kind users read directly off disk), and `sync <file>` (twin of `taipir sync`, not merged into it). No `taipir user update` (mirrors Task, which has never had one). See `docs/adr/0021-user-cli-surface.md`.

Extend `taipir build` to also rebuild the `users` table in the same pass (one "rebuild everything" command, since tasks and users share one SQLite connection).

## Acceptance criteria

- [ ] `users_dir` config field (default `users`) resolves the same way `tasks_dir` does
- [ ] `taipir user create --name X --kind human|agent [...]` writes `<users_dir>/X/user.md` with the minimal frontmatter schema
- [ ] `taipir build` and `taipir user sync <file>` index users into the new `users` SQLite table
- [ ] `taipir user list [--kind human|agent]` and `taipir user show <name>` read from the index/disk correctly, including skill presence/count for agents
- [ ] Contract-style tests for the new store (mirroring `pkg/store/storetest/contract.go`'s pattern) and unit tests for `pkg/user`'s parse/format round-trip
- [ ] Both `human` and `agent` kind users can be created, listed, and shown end-to-end

## Blocked by

None - can start immediately
