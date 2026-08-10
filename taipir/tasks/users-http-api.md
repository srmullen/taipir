---
name: users-http-api
description: Full CRUD on /api/users
lane: backlog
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

- [ ] `GET /api/users` lists all users; `GET /api/users/{name}` returns one, 404 if missing
- [ ] `POST /api/users` creates a user (file + DB), `PUT`/`PATCH` update it, `DELETE` removes it
- [ ] `PatchUserRequest` correctly distinguishes absent-vs-empty via pointer fields, and rejects attempts to change `name`
- [ ] CORS headers present on every response, matching existing `/api/tasks` behavior
- [ ] Server-level test coverage mirroring `pkg/server/server_test.go`'s task CRUD tests

## Blocked by

users-store-and-cli
