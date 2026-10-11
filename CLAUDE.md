# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Taipir is a task manager for agents and humans. Tasks are represented as Markdown files, with a SQLite database built from those files to enable status querying. Tasks support linking, Git-based persistence, and multiple states/swim-lanes/columns (Kanban-style).

## Tech Stack

- **Language**: Go 1.23.4
- **Module**: `srmullen/taipir`
- **Database**: SQLite (`modernc.org/sqlite` — pure Go, no cgo)
- **CLI framework**: Cobra (`github.com/spf13/cobra`)
- **Config format**: TOML (`github.com/BurntSushi/toml`)
- **Task frontmatter**: YAML (`gopkg.in/yaml.v3`)
- **SQL codegen**: sqlc (generated files live under `pkg/store/sqlite/db/` — do not edit them by hand)

## Build & Run Commands

`pkg/server` embeds the built web UI (`web/dist`) via `go:embed`, so `web/dist`
must exist before any `go build`/`go vet`/`go test` — run `make web` once
first (or `make build` to also produce `bin/taipir`). See CONTRIBUTING.md.

```bash
make web              # Build web/dist (required before the commands below)
go build ./...        # Build
go run ./main.go      # Run
go test ./...         # Run all tests
go test ./pkg/...     # Run tests in a specific package
go test -run TestName # Run a single test by name
go vet ./...          # Static analysis
```

## CLI Commands

```
taipir init           # Scaffold a new project (config, tasks dir, index, .gitignore)
taipir build          # Scan tasks/ dir and rebuild the SQLite index
taipir sync <file>    # Sync a single task file to the SQLite index
taipir list           # List tasks (supports --lane, --status, --assigned filters)
taipir show <name>    # Show a single task
taipir create         # Interactively create a new task
taipir server         # Start the HTTP API server (default port 8080, --port to override)
```

Global flags: `--tasks-dir`, `--users-dir`, `--db-path`

## Architecture

### Package structure

```
main.go                        — Entry point; delegates to cmd.Execute()
cmd/                           — Cobra CLI commands (init, build, sync, list, show, create, server)
pkg/
  config/                      — Config loading from taipir.toml with defaults
  task/                        — Task struct, Parse/Format/Validate, ParseDir
  store/
    store.go                   — Store interface (Build, Upsert, Delete, QueryAll, QueryByName, QueryByLane, Children, Blockers, Unblocked)
    sqlite/
      sqlite.go                — SQLiteStore implementation
      db/                      — sqlc-generated files (DO NOT EDIT)
    storetest/
      contract.go              — Reusable contract tests for all Store implementations
  server/
    server.go                  — Server struct, CORS middleware, request logging, writeJSON/writeError
    handlers.go                — HTTP handlers for all endpoints
    types.go                   — JSON wire types (TaskResponse, CreateRequest, PatchRequest) and conversion helpers
    static.go                  — Serves the embedded web UI (web/dist) at "/"
  validate/
    links.go                   — Task link validation helpers
web/                            — Svelte UI; embed.go go:embeds the built web/dist for pkg/server
```

### Core Concepts

- **Tasks as Markdown**: Each task is a `.md` file with YAML frontmatter. `task.Format()` serializes; `task.Parse()` / `task.ParseFile()` deserializes.
- **SQLite index**: Built from markdown files for fast querying. Markdown files are the source of truth — the DB is a derived index.
- **Write path**: For all mutating operations, write the `.md` file first, then sync to the DB via `store.Upsert()` or `store.Delete()`.
- **Git integration**: Task files are committed to Git.
- **Task linking**: Tasks reference each other via `parent`, `depends-on`, and `related` frontmatter fields.
- **Lanes**: Configurable Kanban-style swim-lanes defined in `taipir.toml` (defaults: backlog, todo, in-progress, review, done, cancelled).

### HTTP API

The server (`pkg/server`) exposes a JSON REST API:

| Method | Path                  | Description                          |
|--------|-----------------------|--------------------------------------|
| GET    | /health               | Health check                         |
| GET    | /api/lanes            | List configured lanes                |
| GET    | /api/tasks            | List tasks (?lane=, ?status=, ?assigned=) |
| GET    | /api/tasks/{name}     | Get a single task                    |
| POST   | /api/tasks            | Create a task                        |
| PUT    | /api/tasks/{name}     | Full replace a task                  |
| PATCH  | /api/tasks/{name}     | Partial update a task                |
| DELETE | /api/tasks/{name}     | Delete a task                        |

CORS headers are set on every response (`Access-Control-Allow-Origin: *`).

`/` (and any other path not matching `/api`/`/health`) serves the embedded
web UI (`web/dist`, via `go:embed`) as static files — no SPA fallback, so
unmatched paths 404 rather than redirecting to `index.html`.

### Configuration

`taipir.toml` (optional, all fields have defaults):

```toml
tasks_dir = "tasks"
users_dir = "users"
db_path   = ".taipir/index.db"
lanes     = ["backlog", "todo", "in-progress", "review", "done", "cancelled"]
```

## Agent skills

### Issue tracker

Work items live as taipir tasks (this repo's own task manager) under `taipir/tasks/`, managed via the `taipir` CLI. No PR concept. See `docs/agents/issue-tracker.md`.

### Triage labels

Default label vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as taipir tags — no repo-specific overrides. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout: `GLOSSARY.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
