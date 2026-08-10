-- name: GetTaskByName :one
SELECT * FROM tasks WHERE name = ?;

-- name: ListTasks :many
SELECT * FROM tasks ORDER BY name;

-- name: ListTasksByLane :many
SELECT * FROM tasks WHERE lane = ? ORDER BY name;

-- name: ListTasksByBoard :many
SELECT * FROM tasks WHERE board = ? ORDER BY name;

-- name: UpsertTask :exec
INSERT INTO tasks (
    name, lane, board, description, status, tags, created_at, created_by,
    assigned_to, priority, parent, depends_on, related,
    due_date, updated_at, estimate, executor, file_path
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
ON CONFLICT(name) DO UPDATE SET
    lane = excluded.lane,
    board = excluded.board,
    description = excluded.description,
    status = excluded.status,
    tags = excluded.tags,
    created_at = excluded.created_at,
    created_by = excluded.created_by,
    assigned_to = excluded.assigned_to,
    priority = excluded.priority,
    parent = excluded.parent,
    depends_on = excluded.depends_on,
    related = excluded.related,
    due_date = excluded.due_date,
    updated_at = excluded.updated_at,
    estimate = excluded.estimate,
    executor = excluded.executor,
    file_path = excluded.file_path;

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

-- name: GetUserByName :one
SELECT * FROM users WHERE name = ?;

-- name: ListUsers :many
SELECT * FROM users ORDER BY name;

-- name: UpsertUser :exec
INSERT INTO users (
    name, kind, description, created_at, created_by, dir_path
) VALUES (?, ?, ?, ?, ?, ?)
ON CONFLICT(name) DO UPDATE SET
    kind = excluded.kind,
    description = excluded.description,
    created_at = excluded.created_at,
    created_by = excluded.created_by,
    dir_path = excluded.dir_path;

-- name: DeleteAllUsers :exec
DELETE FROM users;
