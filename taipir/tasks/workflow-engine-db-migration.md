---
name: workflow-engine-db-migration
description: Add state and type columns to the SQLite schema so statechart state is stored separately from the legacy lane column.
lane: done
status: complete
tags: database, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- Add `state TEXT` and `type TEXT` columns to the `tasks` table.
- Write a migration that populates `state` from `lane` for existing rows.
- Update `toUpsertParams` and `fromRow` to use the new columns.
- Deprecate the `lane` column (keep it for backward compat with existing tooling; populate it from `state` on write).

# Child Tasks

| Task name                                    | Description                                                                                   |
|----------------------------------------------|-----------------------------------------------------------------------------------------------|
| `workflow-engine-db-migration-schema`        | Add state and type columns to DDL; wire up ALTER TABLE migration in Open()                    |
| `workflow-engine-db-migration-queries`       | Update queries.sql and manually sync sqlc-generated db/ files for the new columns            |
| `workflow-engine-db-migration-converters`    | Update toUpsertParams and fromRow so State/Type roundtrip; keep lane in sync for compat       |
| `workflow-engine-db-migration-tests`         | Add contract tests verifying State/Type roundtrip and confirm full test suite passes          |

---

## Execution Report

**Date:** 2026-03-16

### Changes

- `pkg/store/sqlite/schema.sql`: Added `state TEXT` and `type TEXT` columns after `executor`; added `idx_tasks_state` index.
- `pkg/store/sqlite/sqlite.go`: Mirrored schema changes in the inline `schema` const; added `migrate` const with `ALTER TABLE ADD COLUMN` statements; added migration loop in `Open()` that skips "duplicate column name" errors for idempotency.
- `pkg/store/sqlite/queries.sql`: Updated `UpsertTask` to include `state` and `type` in the INSERT column list, placeholders, and `ON CONFLICT UPDATE` clause.
- `pkg/store/sqlite/db/models.go`: Added `State sql.NullString` and `Type sql.NullString` fields to `Task` struct (manual sqlc sync since sqlc is not installed).
- `pkg/store/sqlite/db/queries.sql.go`: Added `State` and `Type` to `UpsertTaskParams`; updated all `Scan` calls and SQL string constants across all six query functions; updated `UpsertTask` to pass 19 positional args.
- `pkg/store/sqlite/sqlite.go` (converters): Updated `toUpsertParams` to populate `State` and `Type` columns in addition to keeping `lane` in sync; updated `fromRow` to read `State` from `row.State` with lane fallback for unmigrated rows, and `Type` from `row.Type`; updated `Unblocked` to use `stateByName` map instead of `laneByName`.
- `pkg/store/storetest/contract.go`: Added "State roundtrips" and "Type roundtrips" contract test cases.

### Decisions & Trade-offs

- **`lane` stays in sync on every write**: `toUpsertParams` always writes `lane = state` so existing tooling (`taipir list --lane`, `ListTasksByLane` query) continues to work without modification.
- **`fromRow` lane fallback**: Rows written before the migration have `state = NULL`; `fromRow` falls back to `row.Lane` so those rows aren't broken by a rebuild.
- **No `IF NOT EXISTS` for ALTER TABLE**: SQLite doesn't support it; the migration loop catches `"duplicate column name"` error instead of failing, making `Open()` idempotent against already-migrated databases.
- **Manual sqlc sync**: `sqlc` is not installed in this environment, so `db/models.go` and `db/queries.sql.go` were updated by hand to stay consistent with the SQL source files.
