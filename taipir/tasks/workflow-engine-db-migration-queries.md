---
name: workflow-engine-db-migration-queries
description: Update queries.sql and manually sync the sqlc-generated db/ files to include state and type columns.
lane: done
status: complete
tags: database, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-db-migration
depends-on: workflow-engine-db-migration-schema
---

# Goals

- Add `state` and `type` to the `UpsertTask` INSERT and ON CONFLICT UPDATE in `queries.sql`.
- Add `state` and `type` to all `SELECT *` queries' explicit column lists (since sqlc expands them).
- Manually update `db/models.go` to add `State` and `Type` fields to `Task` and `UpsertTaskParams`.
- Manually update `db/queries.sql.go` to include the new fields in every `Scan` call, the `UpsertTask` function, and `UpsertTaskParams`.

# Implementation

> **Note:** `sqlc` is not installed. The generated files under `pkg/store/sqlite/db/` must be updated by hand to stay in sync with the SQL changes. The header comment says "DO NOT EDIT" but that refers to regenerating — in the absence of the tool, manual edits are the correct approach.

## `pkg/store/sqlite/queries.sql`

Update `UpsertTask`:

```sql
-- name: UpsertTask :exec
INSERT INTO tasks (
    name, lane, description, status, tags, created_at, created_by,
    assigned_to, priority, parent, depends_on, related,
    due_date, updated_at, estimate, executor, state, type, file_path
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(name) DO UPDATE SET
    lane        = excluded.lane,
    description = excluded.description,
    status      = excluded.status,
    tags        = excluded.tags,
    created_at  = excluded.created_at,
    created_by  = excluded.created_by,
    assigned_to = excluded.assigned_to,
    priority    = excluded.priority,
    parent      = excluded.parent,
    depends_on  = excluded.depends_on,
    related     = excluded.related,
    due_date    = excluded.due_date,
    updated_at  = excluded.updated_at,
    estimate    = excluded.estimate,
    executor    = excluded.executor,
    state       = excluded.state,
    type        = excluded.type,
    file_path   = excluded.file_path;
```

The `SELECT *` queries (`GetTaskByName`, `ListTasks`, `ListTasksByLane`, `ListTasksByParent`, `ListTasksWithDependency`, `ListTasksWithDeps`) use `SELECT *` in the `.sql` source but sqlc expands them to explicit column lists in `queries.sql.go`. Each of those explicit lists in `queries.sql.go` must gain `, state, type` (before `file_path`).

## `pkg/store/sqlite/db/models.go`

Add two fields to `Task`:

```go
type Task struct {
    Name        string
    Lane        string
    Description sql.NullString
    Status      sql.NullString
    Tags        sql.NullString
    CreatedAt   sql.NullString
    CreatedBy   sql.NullString
    AssignedTo  sql.NullString
    Priority    sql.NullString
    Parent      sql.NullString
    DependsOn   sql.NullString
    Related     sql.NullString
    DueDate     sql.NullString
    UpdatedAt   sql.NullString
    Estimate    sql.NullString
    Executor    sql.NullString
    State       sql.NullString  // new
    Type        sql.NullString  // new
    FilePath    string
}
```

Add matching fields to `UpsertTaskParams` in `queries.sql.go`:

```go
type UpsertTaskParams struct {
    // ... existing fields ...
    Executor    sql.NullString
    State       sql.NullString  // new
    Type        sql.NullString  // new
    FilePath    string
}
```

## `pkg/store/sqlite/db/queries.sql.go`

1. Update the `upsertTask` SQL string constant to include `state, type` in the column list and placeholders (`?, ?` added before the last `?` for `file_path`), and add those fields to the `ON CONFLICT UPDATE` clause.
2. Update `UpsertTask` to pass `arg.State` and `arg.Type` as positional args.
3. Update every `row.Scan(...)` call (in `GetTaskByName`, `ListTasks`, `ListTasksByLane`, `ListTasksByParent`, `ListTasksWithDependency`, `ListTasksWithDeps`) to scan into `&i.State` and `&i.Type` — insert them between `&i.Executor` and `&i.FilePath`.
4. Update the column lists in every SQL string constant (e.g. the `SELECT name, lane, ... executor, file_path` strings) to include `state, type` before `file_path`.

# Acceptance Criteria

- `go build ./...` compiles with no errors after the changes.
- A round-trip test (insert a task with `State = "in-progress"`, query it back) returns the correct `State` value via `db.Queries`.
- The `UpsertTask` function in `queries.sql.go` passes the correct number of positional arguments to `ExecContext` (19 total: 17 original + `state` + `type`).
- All existing `go test ./pkg/store/...` tests still pass.
