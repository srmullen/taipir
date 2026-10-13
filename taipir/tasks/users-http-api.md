---
name: users-http-api
description: Full CRUD on /api/users
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-08-10"
created-by: Claude
parent: users-and-agents-implementation
depends-on: users-store-and-cli
---

## Parent

users-and-agents-implementation

## What to build

Add `/api/users` handlers to `pkg/server`, mirroring `/api/tasks`'s existing shape and conventions in `handlers.go`/`types.go`: `GET /api/users`, `GET /api/users/{name}`, `POST /api/users`, `PUT /api/users/{name}`, `PATCH /api/users/{name}`, `DELETE /api/users/{name}` (full CRUD parity, unlike the CLI which has no `update` — `docs/adr/0022-user-http-api-surface.md`). Add a `UserResponse` type (`name`, `kind`, `description`, `body` — recovered by reading `user.md` directly the same way `handleGetTask` recovers `TaskResponse.Body`, a directory-path field, `created_at`, `created_by`) plus `CreateUserRequest`/`UpdateUserRequest` (same fields, minus the derived path) and `PatchUserRequest` (pointer fields for `description`/`kind`/`body`, no `name` — renaming means moving the directory). No skills info on this basic response — that's `users-agent-bundle-endpoint`'s job.

Write path matches Task's: write the `.md` file first, then sync to the `UserStore` from `users-store-and-cli`.

## Acceptance criteria

- [x] `GET /api/users` lists all users; `GET /api/users/{name}` returns one, 404 if missing
- [x] `POST /api/users` creates a user (file + DB), `PUT`/`PATCH` update it, `DELETE` removes it
- [x] `PatchUserRequest` correctly distinguishes absent-vs-empty via pointer fields, and rejects attempts to change `name`
- [x] CORS headers present on every response, matching existing `/api/tasks` behavior
- [x] Server-level test coverage mirroring `pkg/server/server_test.go`'s task CRUD tests

## Blocked by

users-store-and-cli

## Comments

Added `handleListUsers`/`handleGetUser`/`handleCreateUser`/`handleUpdateUser`/
`handlePatchUser`/`handleDeleteUser` to `pkg/server/handlers.go`, plus
`UserResponse`/`CreateUserRequest`/`UpdateUserRequest`/`PatchUserRequest` and
`userToResponse`/`applyUserPatch` to `pkg/server/types.go`, mirroring the
Task handlers' shape line for line (same not-found detection, same
`writeJSON`/`writeError` helpers, same write-file-then-sync ordering).
`Server` gained a `userStore store.UserStore` field and `server.New` a third
parameter; `cmd/server.go` passes `s.UserStore()`. Generalized
`pkg/writepath.Update` into `writepath.UpdateFile(filePath, content,
upsert)` (mirroring the existing `CreateFile`/`Create` split) so both Task's
and User's update paths share it, preserving the ADR-0007 rollback
asymmetry (leave the file in place on a failed sync, unlike Create's
rollback). `os/user`'s import in handlers.go was renamed to `osuser` to
free up `user` for `pkg/user`. Full test suite (`go build/vet/test ./...`)
green; reviewed via /code-review (Standards and Spec both clean, no
findings).
