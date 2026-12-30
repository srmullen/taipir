# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Taipir is a task manager for agents and humans. Tasks are represented as Markdown files, with a SQLite database built from those files to enable status querying. Tasks support linking, Git-based persistence, and Kanban-style boards and lanes, which are themselves directories and Markdown files.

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
taipir init           # Scaffold a new project: config, tasks/boards/users dirs, one board (--board, default "main")
                      #   with a starter todo Lane file and a seed task, the Execution skill, index, .gitignore
                      #   --base-dir <path> nests the default tasks/boards/users dirs under <path> (init only; not a config key)
                      #   --root is the exact directory to create it in (default: cwd; no walk-up)
taipir build          # Scan tasks_dir and rebuild the SQLite index
taipir sync <file>    # Sync a single task file to the SQLite index
taipir list           # List every task (filters: --board, --lane, --unassigned, --status, --assigned, --tags, --priority, --parent)
taipir show <name>    # Show a single task
taipir create         # Create a new task (--board suggests a name from the board's prefix; otherwise --name is required)
taipir lane workflow <lane> --board <board>   # Print a lane's Lane workflow (the body of its Lane file)
taipir execute <name> # Run a task's executor; on success move it to its board's first completed lane
taipir migrate        # One-shot conversion of a legacy project (lanes/boards in taipir.toml) to the boards_dir layout
taipir user ...       # create / list / show / sync users
taipir skill install  # Copy the Execution skill (and an Agent's skills) into an agent runtime's skill directory
taipir config         # Print the resolved configuration
taipir server         # Rebuild the index (as build does), then start the HTTP API server (default port 8080, --port to override)
```

Global flags: `--root`, `--tasks-dir`, `--boards-dir`, `--users-dir`, `--db-path`

## Architecture

### Package structure

```
main.go                        — Entry point; delegates to cmd.Execute()
cmd/                           — Cobra CLI commands (init, build, sync, list, show, create, lane, execute, migrate, user, skill, config, server)
  execution_skill.md           — The shipped Execution skill text, embedded and scaffolded by init
pkg/
  config/                      — Config loading from taipir.toml with defaults; refuses legacy lanes/boards keys
  boards/                      — Reads boards_dir: boards, lanes, Lane files, Lane workflows; plus the few write helpers init and migrate use (Create, WriteLane, WriteBoardFile) and name validation. The only code that touches boards_dir or knows its layout
  task/                        — Task struct, Parse/Format/Validate, ParseDir (flat scan of tasks_dir)
  store/
    store.go                   — Store interface (Build, Upsert, Delete, QueryAll, QueryByName, QueryByLane, QueryByBoard, Children, Blockers, Unblocked, Unassigned)
    sqlite/
      sqlite.go                — SQLiteStore implementation
      db/                      — sqlc-generated files (DO NOT EDIT)
    storetest/
      contract.go              — Reusable contract tests for all Store implementations
  writepath/                   — Create/Update: write the .md file, then sync the index
  migrate/                     — taipir migrate; the only code that reads the legacy layout
  executor/                    — Local executor used by taipir execute
  user/                        — User struct and parsing (humans and agents)
  server/
    server.go                  — Server struct, CORS middleware, request logging, writeJSON/writeError
    handlers.go                — HTTP handlers for all endpoints
    types.go                   — JSON wire types (TaskResponse, CreateRequest, PatchRequest) and conversion helpers
    laneworkflow.go            — GET /api/lanes/{name}/workflow
    static.go                  — Serves the embedded web UI (web/dist) at "/"
  validate/
    links.go                   — Task link validation helpers
web/                            — Svelte UI; embed.go go:embeds the built web/dist for pkg/server
```

### Core Concepts

- **Tasks as Markdown**: Each task is a `.md` file with YAML frontmatter, directly in `tasks_dir` (flat; subdirectories are not scanned). `task.Format()` serializes; `task.Parse()` / `task.ParseFile()` deserializes.
- **SQLite index**: Built from markdown files for fast querying. Markdown files are the source of truth — the DB is a derived index.
- **Write path**: For all mutating operations, write the `.md` file first, then sync to the DB via `store.Upsert()` or `store.Delete()`.
- **Git integration**: Task files are committed to Git.
- **Task linking**: Tasks reference each other via `parent`, `depends-on`, and `related` frontmatter fields.
- **Boards and lanes are files** (ADR 0028): every subdirectory of `boards_dir` is a board. A lane exists if and only if its **Lane file** does — `<boards_dir>/<board>/<lane>.md`, or `<boards_dir>/<board>/<lane>/lane.md` (wins if both exist). Lane file frontmatter: `order` (display position) and `completed` (default false); its body is the **Lane workflow**. An optional `<board>/board.md` carries the board's `prefix` and `description`. They are read from disk on demand, so the server needs no restart when they change.
- **`board` and `lane` are optional, unvalidated task fields**: a task names its board and lane in frontmatter. Either may be unset or match nothing, and taipir never rejects or warns about that on build, sync, CLI or API writes. Such tasks are found with the unassigned filter (`taipir list --unassigned`, `GET /api/tasks?unassigned=true`): no board, no lane, or a board/lane pair that does not exist.
- **Completion**: a task is finished when its lane is marked `completed: true` on its own board. `taipir execute` uses that for blocker checks and for where a successful task moves.

### HTTP API

The server (`pkg/server`) exposes a JSON REST API:

| Method | Path                            | Description                          |
|--------|---------------------------------|--------------------------------------|
| GET    | /health                         | Health check                         |
| GET    | /api/project                    | Project title                        |
| GET    | /api/boards                     | Boards: name, prefix, description, ordered lanes (name, order, completed) |
| GET    | /api/lanes/{name}/workflow      | A lane's Lane workflow (`?board=` required; 404 if the lane does not exist) |
| GET    | /api/tasks                      | List every task (?board=, ?lane=, ?unassigned=true, ?status=, ?assigned=, ?tags=, ?priority=, ?parent=) |
| GET    | /api/tasks/{name}               | Get a single task                    |
| POST   | /api/tasks                      | Create a task                        |
| PUT    | /api/tasks/{name}               | Full replace a task                  |
| PATCH  | /api/tasks/{name}               | Partial update a task (`board`/`lane` can be set to `""`) |
| DELETE | /api/tasks/{name}               | Delete a task                        |
| *      | /api/users, /api/users/{name}   | User CRUD; `GET /api/users/{name}/bundle` returns an Agent bundle |

CORS headers are set on every response (`Access-Control-Allow-Origin: *`).

`/` (and any other path not matching `/api`/`/health`) serves the embedded
web UI (`web/dist`, via `go:embed`) as static files — no SPA fallback, so
unmatched paths 404 rather than redirecting to `index.html`.

### Configuration

`taipir.toml` (optional, all fields have defaults) holds a title, the index
location and where each kind of entity lives (plus optional
`[executors.<name>]` tables for `taipir execute`):

```toml
title      = ""                   # optional, shown in the web UI's browser tab
tasks_dir  = "tasks"
boards_dir = "boards"
users_dir  = "users"
db_path    = ".taipir/index.db"
```

Boards and lanes are never declared here. A `taipir.toml` that still has the
legacy `lanes` or `boards` keys is refused with an error naming
`taipir migrate`.

## Agent skills

### Issue tracker

Work items live as taipir tasks (this repo's own task manager) under `taipir/tasks/`, on the `main` board defined in `taipir/boards/main/`, managed via the `taipir` CLI. No PR concept. See `docs/agents/issue-tracker.md`.

### Triage labels

Default label vocabulary (`needs-triage`, `needs-info`, `ready-for-agent`, `ready-for-human`, `wontfix`), recorded as taipir tags — no repo-specific overrides. See `docs/agents/triage-labels.md`.

### Domain docs

Single-context layout: `GLOSSARY.md` + `docs/adr/` at the repo root. See `docs/agents/domain.md`.
