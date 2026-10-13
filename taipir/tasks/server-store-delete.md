---
name: server-store-delete
description: Add a Delete method to the store.Store interface and implement it in the SQLite store.
board: main
lane: done
tags: server
created-at: 2026-02-20
created-by: Claude
parent: server
---

# Goals

- Add `Delete(name string) error` to the `Store` interface in `pkg/store/store.go`
- Implement it in `pkg/store/sqlite/sqlite.go` using a raw SQL call (do NOT modify any file under `pkg/store/sqlite/db/`)
- Add a contract test case to `pkg/store/storetest/contract.go` so all future store implementations are covered

# Implementation

## pkg/store/store.go

Add to the `Store` interface:

```go
// Delete removes a task by name. Returns nil if the task did not exist.
Delete(name string) error
```

## pkg/store/sqlite/sqlite.go

Add the method to `SQLiteStore`:

```go
func (s *SQLiteStore) Delete(name string) error {
    _, err := s.conn.ExecContext(context.Background(),
        "DELETE FROM tasks WHERE name = ?", name)
    return err
}
```

Do not touch any file under `pkg/store/sqlite/db/` — those are sqlc-generated.

## pkg/store/storetest/contract.go

Read the existing contract test file first. Add a test case that:
1. Upserts a task
2. Calls `Delete(name)`
3. Verifies `QueryByName(name)` now returns an error (task not found)
4. Verifies a second `Delete(name)` returns nil (idempotent)

# Acceptance Criteria

- `go build ./...` succeeds
- `go test ./...` passes
- `go vet ./...` is clean
