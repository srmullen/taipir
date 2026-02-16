---
name: plan-01c-database
description: Database interface and SQLite implementation
status: backlog
tags: plan, task-01
created-at: 2026-02-16
created-by: Claude
parent: task-01
depends-on: plan-01b-parser
---

# Phase 3: Database Layer

## Goal

Create a storage abstraction (`pkg/store`) that defines an interface for task persistence, and a SQLite implementation (`pkg/store/sqlite`) as the first backend. The database is a **derived index** — it can always be rebuilt from the markdown files. Its purpose is to let agents and humans query task status quickly without reading every file.

## Architecture

```
pkg/
  store/
    store.go              # Store interface + any shared types
    store_test.go         # Contract tests (reusable by all implementations)
    sqlite/
      sqlite.go           # SQLite implementation of Store
      sqlite_test.go      # SQLite-specific tests + contract test runner
      schema.go           # SQL constants
```

All consumers (CLI commands, future APIs) depend on the `store.Store` interface, never on the SQLite package directly. The concrete implementation is wired up at the CLI layer in `cmd/` based on configuration.

## Store Interface

```go
package store

import "srmullen/taipir/pkg/task"

// Store defines the contract for task persistence backends.
type Store interface {
    // Close releases any resources held by the store.
    Close() error

    // Build drops all existing data and inserts the provided tasks.
    // This is the "full rebuild" operation.
    Build(tasks []*task.Task) error

    // Upsert inserts or updates a single task.
    Upsert(t *task.Task) error

    // QueryAll returns all tasks.
    QueryAll() ([]*task.Task, error)

    // QueryByName returns a single task by name, or an error if not found.
    QueryByName(name string) (*task.Task, error)

    // QueryByStatus returns all tasks with the given status.
    QueryByStatus(status string) ([]*task.Task, error)
}
```

### Why an interface?

- **Testability.** Command-level tests can use a simple in-memory fake without touching SQLite at all.
- **Swappability.** A PostgreSQL, BoltDB, or even flat-JSON implementation can be added later by implementing the same interface — no changes to CLI or business logic.
- **Separation of concerns.** Query logic stays in the store; the CLI and parser don't know how data is persisted.

## Contract Tests

To ensure every implementation behaves identically, write a shared test suite in `pkg/store/store_test.go`:

```go
package store_test

import "srmullen/taipir/pkg/store"

// ContractTests runs the full behavioral test suite against any Store.
// Each implementation calls this from its own _test.go file.
func ContractTests(t *testing.T, newStore func() store.Store) {
    t.Run("Build and QueryAll", func(t *testing.T) { ... })
    t.Run("Upsert inserts new", func(t *testing.T) { ... })
    t.Run("Upsert updates existing", func(t *testing.T) { ... })
    t.Run("QueryByStatus filters", func(t *testing.T) { ... })
    t.Run("QueryByName not found", func(t *testing.T) { ... })
    t.Run("Build is idempotent", func(t *testing.T) { ... })
}
```

Then in `pkg/store/sqlite/sqlite_test.go`:

```go
func TestSQLiteContract(t *testing.T) {
    store_test.ContractTests(t, func() store.Store {
        s, _ := sqlite.Open(":memory:")
        return s
    })
}
```

Any future backend does the same — pass its constructor into `ContractTests` and get full coverage for free.

## SQLite Implementation

### New Dependency

- `modernc.org/sqlite` (pure Go, no CGo required)

Used via the standard `database/sql` interface.

### Database Location

- Default: `.taipir/index.db` relative to the project root.
- Configurable via `.taipir.toml` (see Phase 4).
- The `.taipir/` directory should be added to `.gitignore` — the database is not committed.

### Schema

```sql
CREATE TABLE IF NOT EXISTS tasks (
    name        TEXT PRIMARY KEY,
    status      TEXT NOT NULL,
    description TEXT,
    tags        TEXT,          -- stored as comma-separated string
    created_at  TEXT,          -- ISO 8601
    created_by  TEXT,
    assigned_to TEXT,
    priority    TEXT,
    parent      TEXT,          -- references tasks(name), nullable
    depends_on  TEXT,          -- comma-separated task names
    related     TEXT,          -- comma-separated task names
    due_date    TEXT,
    updated_at  TEXT,
    column_name TEXT,          -- "column" is a SQL reserved word
    estimate    TEXT,
    file_path   TEXT NOT NULL, -- absolute path to the .md file
    FOREIGN KEY (parent) REFERENCES tasks(name)
);

CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_parent ON tasks(parent);
CREATE INDEX IF NOT EXISTS idx_tasks_assigned ON tasks(assigned_to);
```

### Design Decisions

- **Flat table, not normalized.** Tags, depends-on, and related are stored as comma-separated text. This mirrors the frontmatter directly and keeps the schema simple. For queries like "find all tasks with tag X", use `LIKE '%X%'` or, for correctness, a helper function in Go.
- **No separate links table (for now).** A normalized `task_links(source, target, type)` table would be cleaner for link queries but adds complexity. Start flat; refactor later if link queries become a bottleneck.
- **`name` is the primary key.** It must be unique across all task files.

## Wiring It Up

In `cmd/build.go` (and other commands), the store is created via a factory that reads the config:

```go
func openStore(cfg *config.Config) (store.Store, error) {
    // For now, always SQLite. In the future, this could switch
    // on a cfg.StoreBackend field.
    return sqlite.Open(cfg.DBPath)
}
```

This keeps the decision in one place. Adding a new backend means adding one case here and a new package under `pkg/store/`.

## Implementation Steps

1. `go get modernc.org/sqlite`
2. Create `pkg/store/store.go` with the `Store` interface.
3. Create `pkg/store/store_test.go` with `ContractTests`.
4. Create `pkg/store/sqlite/schema.go` with SQL constants.
5. Create `pkg/store/sqlite/sqlite.go` implementing the `Store` interface.
6. Create `pkg/store/sqlite/sqlite_test.go` running the contract tests with `:memory:`.
7. Verify all tests pass.
