---
name: workflow-engine-db-migration-schema
description: Add state and type columns to the SQLite schema DDL and wire up live-database migration in Open().
lane: done
status: complete
tags: database, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-db-migration
---

# Goals

- Add `state TEXT` and `type TEXT` columns to `schema.sql`.
- Mirror those columns in the inline `schema` const inside `pkg/store/sqlite/sqlite.go`.
- Add `ALTER TABLE ... ADD COLUMN` statements to `Open()` so existing databases gain the columns without requiring a full rebuild.

# Implementation

**`pkg/store/sqlite/schema.sql`** — append the two columns after `executor`:

```sql
CREATE TABLE IF NOT EXISTS tasks (
    name        TEXT PRIMARY KEY,
    lane        TEXT NOT NULL,
    ...
    executor    TEXT,
    state       TEXT,
    type        TEXT,
    file_path   TEXT NOT NULL,
    FOREIGN KEY (parent) REFERENCES tasks(name)
);
CREATE INDEX IF NOT EXISTS idx_tasks_state ON tasks(state);
```

**`pkg/store/sqlite/sqlite.go`** — update the `schema` const to match, then add a migration block in `Open()` after the `conn.ExecContext(schema)` call:

```go
const migrate = `
ALTER TABLE tasks ADD COLUMN state TEXT;
ALTER TABLE tasks ADD COLUMN type  TEXT;
`

// In Open(), after creating the schema:
for _, stmt := range strings.Split(migrate, ";") {
    stmt = strings.TrimSpace(stmt)
    if stmt == "" {
        continue
    }
    if _, err := conn.ExecContext(context.Background(), stmt); err != nil {
        // SQLite returns an error if the column already exists; ignore it.
        if !strings.Contains(err.Error(), "duplicate column name") {
            conn.Close()
            return nil, fmt.Errorf("migrating schema: %w", err)
        }
    }
}
```

The `"duplicate column name"` check is the idiomatic way to handle `ADD COLUMN IF NOT EXISTS` in SQLite (which does not support the `IF NOT EXISTS` syntax for `ALTER TABLE ADD COLUMN`).

# Acceptance Criteria

- `schema.sql` contains `state TEXT` and `type TEXT` columns.
- The inline `schema` const in `sqlite.go` matches `schema.sql`.
- `Open(":memory:")` succeeds and the resulting DB has a `state` column (verify with `PRAGMA table_info(tasks)`).
- `Open()` on an existing database that already has the columns does not return an error.
- `go build ./...` passes with no errors.
