# User gets its own `UserStore` interface, sharing the project's one SQLite schema and connection

With the User entity's file layout fixed (docs/adr/0018-user-schema-and-layout.md), it needed a derived-index counterpart — the same file-is-truth/SQLite-is-projection relationship `Task` already has (see **Task** and **Write path** in GLOSSARY.md).

`UserStore` is a new interface, not an extension of the existing `Store`. `Store`'s own doc comment already scopes it to "task persistence backends," and its `Children`/`Blockers`/`Unblocked`/`QueryByLane`/`QueryByBoard` methods exist specifically because `Task` has parent/depends-on hierarchy and lane/board partitioning — none of which `User` has. Folding User into `Store` would force either dead methods on every implementer or an interface that's a grab-bag of two unrelated entities. `UserStore` carries only what `User` actually needs: `Close`, `Build`, `Upsert`, `Delete`, `QueryAll`, `QueryByName`.

Notably absent: a dedicated `QueryByKind` (or any kind-based index). `kind` looks superficially like `lane` — a required, fixed-vocabulary field — but there's no expected need to list users by kind alone; the working set is small enough that "get all users" (`QueryAll`) or "get one user" (`QueryByName`) covers every anticipated case. If kind-based filtering becomes a real need later, it can be layered on client-side over `QueryAll`'s results (the same way `assigned_to`/`tags`/`priority` are already filtered over `Task.QueryAll()` via `task.Filter.Apply`, per pkg/task/filter.go), without requiring a schema or interface change.

The `users` table is added to the *same* `schema.sql`/`queries.sql` files that already define `tasks`, sqlc-generating into the *same* `pkg/store/sqlite/db` package. There is exactly one SQLite connection and one `db_path` per project today; a parallel schema/generated-package pair would either still point at that one file (buying nothing) or imply a second database, which nothing in this design calls for. A `SQLiteStore`-equivalent implementing `UserStore` shares the project's one `*sql.DB` connection and one self-heal/staleness lifecycle (`ErrStaleSchema`/`OpenReset`, docs/adr/0005-schema-self-heal-only-on-build-init.md) rather than managing a second one.

Columns: `name` (primary key), `kind`, `description`, `created_at`, `created_by`, and a directory-path column. That last one is where User's storage genuinely differs from Task's: Task's `file_path` column points at its one `.md` file, because a Task *is* one file. A User is a directory (`<users_dir>/<name>/`, per docs/adr/0018-user-schema-and-layout.md) containing `user.md` plus, for agents, a `skills/` subdirectory — so the stored path is the directory, not `user.md` specifically. The directory is the entity's actual identity boundary (it's what you'd hand to something that needs the whole bundle); `user.md`'s own path is trivially derived by joining `/user.md` onto it whenever code needs the record file specifically, which is the less common direction to need.

"Which tasks are assigned to a user" needed no new method on either side. Since `assigned-to` stays a soft, unindexed string reference (docs/adr/0019-assigned-to-references-user.md), it's already fully served by the existing `Store.QueryAll()` + `task.Filter{AssignedTo: name}.Apply(...)` on the task side — the same mechanism that already answers "which tasks have this assignee" today, before any User entity existed.

## Considered Options

- Extending `Store` to cover both `Task` and `User` — rejected: `Store` is already documented and shaped around Task's hierarchy (parent/depends-on) and partitioning (lane/board) concepts, none of which apply to User; extending it would blur its contract for every implementer.
- A dedicated `QueryByKind` + index on `kind`, mirroring `QueryByLane` — rejected (per explicit product direction): no anticipated need to list users by kind alone; `QueryAll`/`QueryByName` cover the expected access patterns, and client-side filtering remains available later without a schema change if that changes.
- A parallel schema/queries/generated-package pair isolating the `users` table from `tasks` — rejected: there's one SQLite connection and one `db_path` per project; splitting the generated code buys no isolation since both still write to the same file, and it doubles the self-heal/staleness lifecycle for no benefit.
- Storing `user.md`'s file path (mirroring `Task.file_path` literally) instead of the directory path — rejected: the directory, not the record file, is User's actual identity/bundle boundary, and is the path more code will need directly (e.g. anything locating `skills/`).
- A new SQL-level foreign key or join from `tasks.assigned_to` to `users.name` — rejected: docs/adr/0019 already decided `assigned-to` stays a soft, unenforced reference; adding a hard FK at the storage layer would contradict that decision.

## Status

accepted
