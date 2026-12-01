---
name: server-write-handlers
description: Implement POST, PUT, PATCH, and DELETE handlers in pkg/server/handlers.go.
board: main
lane: done
tags: server
created-at: 2026-02-20
created-by: Claude
parent: server
depends-on: server-scaffold
---

# Goals

Fill in the four mutating handler methods in `pkg/server/handlers.go`. All follow the same write path:
1. Validate the task struct (`name` and `lane` required; lane in `s.cfg.Lanes`)
2. Compute `filePath := filepath.Join(s.cfg.TasksDir, name+".md")`
3. Write/update/delete the `.md` file using `task.Format()` or `os.Remove()`
4. Sync the SQLite database via `s.store.Upsert()` or `s.store.Delete()`

# Handlers

## handleCreateTask

```
POST /api/tasks
Content-Type: application/json

{ "name": "my-task", "lane": "backlog", "description": "..." }
```

Logic:
1. Decode the request body into `CreateRequest`
2. Populate a `task.Task`; default `CreatedAt` to today (`time.Now().Format("2006-01-02")`) if empty; default `CreatedBy` to `os/user.Current().Username` if empty
3. Validate: return `400` if `name` or `lane` is missing, or `lane` is not in `s.cfg.Lanes`
4. Check if `<tasks-dir>/<name>.md` already exists; return `409 Conflict` if so
5. Write the file with `task.Format()`
6. `s.store.Upsert(t)`
7. Return `201 Created` with the full `TaskResponse`

## handleUpdateTask

```
PUT /api/tasks/{name}
Content-Type: application/json

{ "name": "my-task", "lane": "in-progress", "description": "updated" }
```

Logic:
1. Extract `name` from `r.PathValue("name")`
2. Decode the request body into `UpdateRequest`
3. The name in the body must match the URL name; return `400` if they differ
4. Validate: `lane` required and in configured lanes
5. Verify the task exists (`s.store.QueryByName(name)`); return `404` if not
6. Overwrite `<tasks-dir>/<name>.md` with `task.Format()`
7. `s.store.Upsert(t)`
8. Return `200 OK` with the updated `TaskResponse`

## handlePatchTask

```
PATCH /api/tasks/{name}
Content-Type: application/json

{ "lane": "in-progress" }
```

Logic:
1. Extract `name` from `r.PathValue("name")`
2. Fetch the existing task with `s.store.QueryByName(name)`; return `404` if not found
3. Also read the file to recover `BodyMD` (the store doesn't persist body): `task.ParseFile(existing.FilePath)`
4. Decode the request body into `PatchRequest`
5. Apply non-nil fields to the task using `applyPatch()` from `types.go`
6. Validate lane if it was changed
7. Overwrite the file with `task.Format()`
8. `s.store.Upsert(t)`
9. Return `200 OK` with the updated `TaskResponse`

## handleDeleteTask

```
DELETE /api/tasks/{name}
```

Logic:
1. Extract `name` from `r.PathValue("name")`
2. Fetch the task to get its `FilePath` (`s.store.QueryByName(name)`); return `404` if not found
3. `os.Remove(task.FilePath)`
4. `s.store.Delete(name)`
5. Return `204 No Content`

# Implementation Notes

- All file I/O uses `os.WriteFile` / `os.Remove`
- `task.Format()` is in `pkg/task/task.go`
- For PATCH, the body field (`BodyMD`) is not stored in SQLite; read it from the markdown file before applying patches
- If writing the file succeeds but the DB sync fails, log the error and return `500` — the next `taipir build` will reconcile the state
- Import `os/user` for the `created_by` default in POST

# Acceptance Criteria

- `go build ./...` succeeds
- `go test ./...` passes (tests added by `server-tests`)
- `go vet ./...` is clean
