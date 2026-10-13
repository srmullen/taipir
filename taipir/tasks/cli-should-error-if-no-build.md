---
name: cli-should-error-if-no-build
description: If no db exists sync/create/list command should error.
board: main
lane: done
status: complete
tags: enhancement
created-at: "2026-02-24"
created-by: srmullen
---

# Description

I ran `taipir list` in a directory that was not configured for taipir. It created a db file and showed my an empty list. Instead it should have given me an error that I wasn't in a taipir project.

## Requirements

- Error when `sync` is called in non taipir directory.
- Error when `list` is called in non taipir directory.
- Error when `create` is called in non taipir directory.

## Considerations

- Where can the taipir tool be run? Is it only in the directory with the .taipir.toml config file? It would be best if it could be run in any subdirectory of the taipir project.

---

## Execution Report

**Date:** 2026-02-24

### Changes

- `cmd/root.go`: Added `requireDB(cfg *config.Config) error` helper that checks whether the database file exists before any command that reads from or writes to the index. In-memory databases (`:memory:`) are always considered present so tests using in-memory stores are unaffected.
- `cmd/list.go`: Called `requireDB(cfg)` immediately after `loadConfig`; returns a clear error message directing the user to run `taipir build`.
- `cmd/sync.go`: Same `requireDB(cfg)` guard added after `loadConfig`.
- `cmd/create.go`: Same `requireDB(cfg)` guard added after `loadConfig`, before any interactive prompting, so the user is not asked for input that will ultimately be discarded.
- `cmd/cmd_test.go`: Added `initDB` test helper that calls `taipir build` on an empty directory to initialise the database file, used by tests that need an existing DB.
- `cmd/create_test.go`: Updated all existing success-path tests to call `initDB` first; added `TestCreateCmd_NoBuild` that asserts an error when the DB is absent.
- `cmd/list_test.go`: Added `TestListCmd_NoBuild` that asserts an error when the DB is absent.
- `cmd/sync_test.go`: New file with `TestSyncCmd_NoBuild` (error case) and `TestSyncCmd_ValidTask` (happy path after `initDB`).

### Decisions & Trade-offs

- The check is placed as early as possible (right after config resolution) so the user gets immediate feedback rather than wasting time on interactive prompts before the failure.
- The DB existence check uses `os.Stat` rather than adding a method to the `Store` interface, keeping the change minimal and localised to the CLI layer.
- Subdirectory traversal (walking up to find `.taipir.toml` / the DB) is out of scope for this task; the consideration is noted as a follow-up.

### Follow-up Tasks

- Support running taipir commands from any subdirectory of the project (walk up from cwd to find `.taipir.toml` and resolve DB path relative to that root).
