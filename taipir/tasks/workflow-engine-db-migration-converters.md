---
name: workflow-engine-db-migration-converters
description: Update toUpsertParams and fromRow in sqlite.go so State/Type roundtrip correctly, with lane kept in sync for backward compatibility.
lane: done
status: complete
tags: database, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-db-migration
depends-on: workflow-engine-db-migration-queries
---

# Goals

- Update `toUpsertParams` to write `state` and `type` columns; always populate `lane` from `state` for backward-compat tooling.
- Update `fromRow` to read `State` from `row.State` (not from `row.Lane`); read `Type` from `row.Type`.
- Update `Unblocked()` to check `state` (not `lane`) when deciding whether a dependency is complete.

# Implementation

All changes are in `pkg/store/sqlite/sqlite.go`.

## `toUpsertParams`

The current implementation already routes `t.State` → `lane` as a stopgap. Replace it so both columns are written:

```go
func toUpsertParams(t *task.Task) db.UpsertTaskParams {
    // lane is kept populated for backward compat; state is the canonical value.
    lane := t.State
    if lane == "" {
        lane = t.Lane
    }
    return db.UpsertTaskParams{
        Name:        t.Name,
        Lane:        lane,
        Description: toNullString(t.Description),
        Status:      toNullString(t.Status),
        Tags:        toNullString(t.Tags),
        CreatedAt:   toNullString(t.CreatedAt),
        CreatedBy:   toNullString(t.CreatedBy),
        AssignedTo:  toNullString(t.AssignedTo),
        Priority:    toNullString(t.Priority),
        Parent:      toNullString(t.Parent),
        DependsOn:   toNullString(t.DependsOn),
        Related:     toNullString(t.Related),
        DueDate:     toNullString(t.DueDate),
        UpdatedAt:   toNullString(t.UpdatedAt),
        Estimate:    toNullString(t.Estimate),
        Executor:    toNullString(t.Executor),
        State:       toNullString(t.State),
        Type:        toNullString(t.Type),
        FilePath:    t.FilePath,
    }
}
```

## `fromRow`

Stop aliasing `State` from `Lane`; read from the dedicated columns:

```go
func fromRow(row db.Task) *task.Task {
    return &task.Task{
        Name:        row.Name,
        Lane:        row.Lane,
        State:       nullStr(row.State),
        Type:        nullStr(row.Type),
        Description: nullStr(row.Description),
        Status:      nullStr(row.Status),
        Tags:        nullStr(row.Tags),
        CreatedAt:   nullStr(row.CreatedAt),
        CreatedBy:   nullStr(row.CreatedBy),
        AssignedTo:  nullStr(row.AssignedTo),
        Priority:    nullStr(row.Priority),
        Parent:      nullStr(row.Parent),
        DependsOn:   nullStr(row.DependsOn),
        Related:     nullStr(row.Related),
        DueDate:     nullStr(row.DueDate),
        UpdatedAt:   nullStr(row.UpdatedAt),
        Estimate:    nullStr(row.Estimate),
        Executor:    nullStr(row.Executor),
        FilePath:    row.FilePath,
    }
}
```

## `Unblocked`

The current implementation checks `laneByName[dep]` against `completedSet`. Update it to use the `State` field so the check is against statechart states rather than legacy lanes:

```go
// Build a map of task name -> state for quick lookup
stateByName := make(map[string]string)
for _, t := range allTasks {
    state := fromRow(t).State
    if state == "" {
        state = t.Lane // fallback for rows not yet migrated
    }
    stateByName[t.Name] = state
}
// ... rest of the function uses stateByName instead of laneByName
```

Also check `task.Type` field: verify the `task.Task` struct in `pkg/task/` has a `Type` field. If it doesn't, add it as part of this subtask (it will be a plain `string` field mirroring the existing `State` field pattern).

# Acceptance Criteria

- A task with `State: "in-progress"` written via `Upsert` and read back via `QueryByName` has `State == "in-progress"`.
- A task with `Type: "story"` written via `Upsert` and read back has `Type == "story"`.
- `lane` column in the DB equals the `state` value after an upsert (verify with a direct SQL query in the test).
- `Unblocked([]string{"done"})` returns tasks whose `state` is "done", not only tasks whose `lane` is "done".
- `go test ./pkg/store/...` passes with no errors.
