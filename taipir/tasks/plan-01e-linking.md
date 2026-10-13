---
name: plan-01e-linking
description: Task linking design (parent/child/related)
board: main
lane: done
status: complete
tags: plan, task-01
created-at: 2026-02-16
created-by: Claude
parent: task-01
depends-on: plan-01b-parser
---

# Phase 5: Task Linking

## Goal

Define how tasks reference each other and how those links are stored, queried, and validated.

## Link Types

| Field | Cardinality | Meaning |
|-------|-------------|---------|
| `parent` | 0..1 | This task is a subtask of `parent`. A task has at most one parent. |
| `depends-on` | 0..N | This task is **blocked by** the listed tasks. It cannot start until they reach a completed lane (e.g. `done`). |
| `related` | 0..N | Informational link — "see also". No blocking semantics. |

### Why these three?

- **`parent`** enables task decomposition (epics -> stories -> subtasks). It's a tree structure: one parent, many children.
- **`depends-on`** enables sequencing. Agents can query "what's blocking me?" and "what does completing this unblock?"
- **`related`** is a loose association for context. It carries no workflow implications.

## How Linking Works

Links are expressed **in the frontmatter of the dependent/child task**, by referencing the `name` of the target task.

```yaml
---
name: implement-auth
parent: epic-security
depends-on: design-auth-api, setup-database
related: implement-logging
---
```

This means:
- `implement-auth` is a child of `epic-security`
- `implement-auth` is blocked by `design-auth-api` and `setup-database`
- `implement-auth` is related to `implement-logging`

### Why link from the child/dependent?

- It's the natural direction: "I depend on X" is stated where the dependency exists.
- The parent task doesn't need to enumerate all its children — they can be discovered by querying `WHERE parent = 'epic-security'`.
- Adding a new subtask doesn't require editing the parent file.

## Querying Links

Link queries are defined as sqlc-annotated SQL in `pkg/store/sqlite/queries.sql` (see Phase 3). The key queries already defined there:

```sql
-- name: ListTasksByParent :many
SELECT * FROM tasks WHERE parent = ? ORDER BY name;

-- name: ListTasksWithDependency :many
SELECT * FROM tasks WHERE ',' || depends_on || ',' LIKE '%,' || ? || ',%' ORDER BY name;
```

Additional queries to add for this phase:

```sql
-- name: GetDependsOn :one
SELECT depends_on FROM tasks WHERE name = ?;

-- name: ListUnblockedTasks :many
SELECT * FROM tasks WHERE depends_on IS NULL OR depends_on = '' ORDER BY name;
```

For `Unblocked()` (tasks whose dependencies are all in a completed lane), the full check is done in Go: fetch tasks with non-empty `depends_on`, resolve each dependency's lane, and filter. What counts as "completed" is determined by configuration — e.g. the last N lanes in the ordered list, or a configurable `completed_lanes` set in `.taipir.toml`.

### Go Helper Functions

These link-query methods are added to the `store.Store` interface (see Phase 3) so all backends support them:

```go
// Children returns all tasks whose parent is the given name.
Children(parentName string) ([]*task.Task, error)

// Blockers returns the tasks that block the given task.
// Resolves the depends-on names to full Task objects.
Blockers(taskName string) ([]*task.Task, error)

// Unblocked returns tasks whose depends-on list is empty
// or whose dependencies are all in a completed lane (e.g. "done").
Unblocked() ([]*task.Task, error)
```

## Validation

During `taipir build`, after parsing all files, validate links:

| Check | Severity |
|-------|----------|
| `parent` references a name that doesn't exist | **Warning** |
| `depends-on` references a name that doesn't exist | **Warning** |
| Circular dependency in `depends-on` chain | **Error** |
| Circular parent chain (A is parent of B, B is parent of A) | **Error** |

Circular dependency detection uses a simple DFS from each task, tracking visited nodes.

## Future Enhancements (Out of Scope for Now)

- **Normalized link table**: If link queries become complex, migrate to a `task_links(source TEXT, target TEXT, type TEXT)` table.
- **Bi-directional display**: `taipir show task-01` could display "Blocked by: ..." and "Blocks: ..." by querying both directions.
- **Gantt / dependency graph**: Visualize the dependency DAG.

## Implementation Steps

1. Add `GetDependsOn`, `ListUnblockedTasks` queries to `pkg/store/sqlite/queries.sql` and re-run `sqlc generate`.
2. Add `Children`, `Blockers`, and `Unblocked` to the `store.Store` interface and implement in `pkg/store/sqlite/sqlite.go` using the generated query functions.
3. Write tests for each query method (add cases to the contract test suite).
3. Add link validation to `taipir build` (circular dependency detection).
4. Add a `--check` flag to `taipir build` that only validates without writing the database.
