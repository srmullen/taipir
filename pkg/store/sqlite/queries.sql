-- name: GetTaskByName :one
SELECT * FROM tasks WHERE name = ?;

-- name: ListTasks :many
SELECT * FROM tasks ORDER BY name;

-- name: ListTasksByLane :many
SELECT * FROM tasks WHERE lane = ? ORDER BY name;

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

-- name: DeleteAllTasks :exec
DELETE FROM tasks;

-- name: ListTasksByParent :many
SELECT * FROM tasks WHERE parent = ? ORDER BY name;

-- name: ListTasksWithDependency :many
SELECT * FROM tasks WHERE ',' || depends_on || ',' LIKE '%,' || ? || ',%' ORDER BY name;

-- name: GetDependsOn :one
SELECT depends_on FROM tasks WHERE name = ?;

-- name: ListTasksWithDeps :many
SELECT * FROM tasks WHERE depends_on IS NOT NULL AND depends_on != '' ORDER BY name;
