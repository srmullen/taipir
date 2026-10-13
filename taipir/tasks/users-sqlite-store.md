---
name: users-sqlite-store
description: 'Design the SQLite storage layer for users: schema and store interface/methods'
board: main
lane: done
tags: wayfinder:grilling
created-at: "2026-08-06"
created-by: seanmullen
parent: users-and-agents
depends-on: users-schema-and-layout
assigned-to: seanmullen
---

## Question

What does the SQLite storage layer for users look like — new table schema (mirroring how `pkg/store/sqlite` indexes Task), and what store interface/methods are needed (analogous to `store.Store`'s Build/Upsert/Delete/QueryAll/QueryByName) to support listing/filtering users by `kind`, `name`, and (once decided by the "Design how tasks reference users for assignment" ticket) the tasks assigned to them? Does this reuse the existing sqlc-generated pattern under `pkg/store/sqlite/db/`, or introduce a parallel one?

## Comments

Resolved via `/grill-with-docs`. Decision:

- New `UserStore` interface, separate from `Store` (which stays task-specific): `Close`, `Build`, `Upsert`, `Delete`, `QueryAll`, `QueryByName`. No hierarchy/lane/board-shaped methods — User has none of those.
- `users` table added to the *same* `schema.sql`/`queries.sql`, sqlc-generating into the *same* `pkg/store/sqlite/db` package — one SQLite connection/`db_path` per project, no parallel database.
- Columns: `name` (PK), `kind`, `description`, `created_at`, `created_by`, and a directory-path column (the user's `<users_dir>/<name>/` directory, not `user.md`'s own path).
- No dedicated `QueryByKind`/index — explicitly not needed; `QueryAll`/`QueryByName` cover it, per direct product feedback rejecting the lane-style treatment I'd initially proposed.
- "Tasks assigned to a user" needed no new method anywhere — already served by the existing `task.Store.QueryAll()` + `task.Filter{AssignedTo: name}.Apply(...)`.

Recorded in `docs/adr/0020-user-sqlite-store.md`.
