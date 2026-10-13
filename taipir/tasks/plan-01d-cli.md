---
name: plan-01d-cli
description: CLI commands (build, sync, config)
board: main
lane: done
status: complete
tags: plan, task-01
created-at: 2026-02-16
created-by: Claude
parent: task-01
depends-on: plan-01c-database
---

# Phase 4: CLI Commands

## Goal

Wire the parser and database packages into Cobra commands so users and agents can build and query the task index from the terminal.

## Configuration File

Create a `.taipir.toml` at the project root:

```toml
# .taipir.toml

# Directory containing task markdown files (relative to project root)
tasks_dir = "tasks"

# Path to the SQLite index database (relative to project root)
db_path = ".taipir/index.db"

# Ordered list of board lanes. Order defines workflow progression
# (first = earliest stage, last = most complete).
lanes = [
    "backlog",
    "todo",
    "in-progress",
    "review",
    "done",
    "cancelled",
]
```

### Config loading

Create `pkg/config/config.go`:

```go
package config

type Config struct {
    TasksDir string   `toml:"tasks_dir"`
    DBPath   string   `toml:"db_path"`
    Lanes    []string `toml:"lanes"`
}

// Load reads .taipir.toml from the given root directory.
// Returns defaults if the file doesn't exist.
func Load(rootDir string) (*Config, error)

// Defaults
// TasksDir = "tasks"
// DBPath   = ".taipir/index.db"
// Lanes    = ["backlog", "todo", "in-progress", "review", "done", "cancelled"]
```

New dependency: `github.com/BurntSushi/toml`

## Commands

### `taipir build`

Reads all markdown files from the configured tasks directory, parses them, and rebuilds the SQLite database from scratch.

```
$ taipir build
Parsed 42 tasks from ./tasks
Built database at .taipir/index.db
```

Implementation in `cmd/build.go`:
1. Load config.
2. Call `task.ParseDir(config.TasksDir)`.
3. Report any validation warnings to stderr.
4. Call `db.Open(config.DBPath)` then `store.Build(tasks)`.
5. Print summary to stdout.

### `taipir sync <file>`

Updates a single task in the database after its markdown file has been edited. This is the lightweight alternative to a full rebuild.

```
$ taipir sync tasks/task-01.md
Synced task "task-01" to database
```

Implementation in `cmd/sync.go`:
1. Load config.
2. Call `task.ParseFile(file)`.
3. Validate the task.
4. Call `db.Open(config.DBPath)` then `store.Upsert(t)`.
5. Print confirmation.

### `taipir list [--lane <lane>] [--status <status>] [--assigned <person>]`

Queries the database and prints a table of tasks. This is a convenience command for quick lookups.

```
$ taipir list --lane in-progress
NAME          LANE          STATUS      ASSIGNED    PRIORITY
task-03       in-progress   blocked     agent-1     high
task-07       in-progress               Sean        medium
```

Implementation in `cmd/list.go`:
1. Load config, open database.
2. Query with optional filters.
3. Print as aligned text table to stdout.

### `taipir show <name>`

Prints full details of a single task (frontmatter fields + body preview).

```
$ taipir show task-01
Name:        task-01
Lane:        backlog
Status:
Description: Create task markdown file structure
Tags:        markdown
Created:     2026-02-16
...
```

## CLI Flag: `--tasks-dir`

All commands accept `--tasks-dir` to override the config file. The Cobra persistent flag is defined on the root command.

```go
rootCmd.PersistentFlags().String("tasks-dir", "", "override tasks directory")
```

Precedence: CLI flag > `.taipir.toml` > default (`"tasks"`)

## Package Layout

```
cmd/
    root.go       # existing, add persistent flags
    build.go      # taipir build
    build_test.go
    sync.go       # taipir sync <file>
    sync_test.go
    list.go       # taipir list
    list_test.go
    show.go       # taipir show <name>
    show_test.go
pkg/
    config/
        config.go
        config_test.go
```

## Implementation Steps

1. `go get github.com/BurntSushi/toml`
2. Create `pkg/config/config.go` and tests.
3. Add `--tasks-dir` persistent flag to `cmd/root.go`.
4. Create `cmd/build.go` + tests.
5. Create `cmd/sync.go` + tests.
6. Create `cmd/list.go` + tests.
7. Create `cmd/show.go` + tests.
8. Create `.taipir.toml` with defaults at the project root.
9. Add `.taipir/` to `.gitignore`.
