---
name: cli-execute-command-schema
description: Add executor field to the task data model, DB schema, sqlc codegen, and config.
board: main
lane: done
tags: epic, cli, planning
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
---

# Goals

- Add an `executor` field to `task.Task` so tasks can declare which executor to use.
- Persist the field in SQLite (schema + sqlc regeneration + store conversion helpers).
- Add executor configuration to `pkg/config` so `.taipir.toml` can define per-executor settings.

# Implementation

## 1. `pkg/task/task.go`

Add `Executor string \`yaml:"executor"\`` to the `Task` struct, after the `Estimate` field in the
"Optional" block:

```go
// Optional
DueDate   string `yaml:"due-date"`
UpdatedAt string `yaml:"updated-at"`
Estimate  string `yaml:"estimate"`
Executor  string `yaml:"executor"`
```

Add a `writeFMField` call for it in `Format()` alongside the other optional fields:

```go
writeFMField(&sb, "executor", t.Executor)
```

## 2. DB schema — two places

**`pkg/store/sqlite/schema.sql`** — add the column to the CREATE TABLE statement:

```sql
    estimate    TEXT,
    executor    TEXT,
    file_path   TEXT NOT NULL,
```

**`pkg/store/sqlite/sqlite.go`** — the embedded `schema` const mirrors `schema.sql`.
Add `executor    TEXT,` in the same position there too.

## 3. sqlc query — `pkg/store/sqlite/queries.sql`

Add `executor` to the `UpsertTask` INSERT column list and VALUES placeholder,
and to the `ON CONFLICT DO UPDATE SET` clause:

```sql
-- name: UpsertTask :exec
INSERT INTO tasks (
    name, lane, description, status, tags, created_at, created_by,
    assigned_to, priority, parent, depends_on, related,
    due_date, updated_at, estimate, executor, file_path
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(name) DO UPDATE SET
    ...
    estimate = excluded.estimate,
    executor = excluded.executor,
    file_path = excluded.file_path;
```

## 4. Regenerate sqlc

From the project root:

```bash
sqlc generate -f pkg/store/sqlite/sqlc.yaml
```

This updates `pkg/store/sqlite/db/models.go` and `pkg/store/sqlite/db/queries.sql.go`.
The generated `db.Task` struct will gain an `Executor sql.NullString` field; the
generated `UpsertTaskParams` will gain a matching `Executor sql.NullString` field.

## 5. `pkg/store/sqlite/sqlite.go` conversion helpers

Update `toUpsertParams`:

```go
Executor: toNullString(t.Executor),
```

Update `fromRow`:

```go
Executor: nullStr(row.Executor),
```

## 6. `pkg/config/config.go`

Add an `ExecutorConfig` struct and an `Executors` map to `Config`:

```go
// ExecutorConfig holds configuration for a named executor.
type ExecutorConfig struct {
    ScriptDir string `toml:"script_dir"`
}

type Config struct {
    TasksDir  string                    `toml:"tasks_dir"`
    DBPath    string                    `toml:"db_path"`
    Lanes     []string                  `toml:"lanes"`
    Executors map[string]ExecutorConfig `toml:"executors"`
}
```

No default is needed for `Executors` — an empty map is the correct zero value.

In `.taipir.toml` (documentation only, no code change required here), users can now configure:

```toml
[executors.local]
script_dir = ".taipir/executors/local"
```

# Acceptance Criteria

- `task.Task` has an `Executor` field that round-trips through `Parse` / `Format` without data loss.
- `go test ./pkg/task/...` passes.
- `schema.sql` and the embedded `schema` const in `sqlite.go` both contain `executor TEXT`.
- `sqlc generate` succeeds and the regenerated `db/models.go` contains `Executor sql.NullString`.
- `toUpsertParams` and `fromRow` in `sqlite.go` include the `executor` field.
- `config.Config` has an `Executors map[string]ExecutorConfig` field.
- `go build ./...` and `go vet ./...` pass.
- `go test ./...` passes (no regressions).
