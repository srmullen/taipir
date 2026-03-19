---
name: workflow-engine-db-migration-tests
description: Add contract tests verifying State and Type roundtrip, and that lane stays in sync, then confirm the full test suite passes.
lane: done
status: complete
tags: database, workflow, testing
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-db-migration
depends-on: workflow-engine-db-migration-converters
---

# Goals

- Add tests to `pkg/store/storetest/contract.go` that verify `State` and `Type` survive a roundtrip through Upsert/QueryByName.
- Add a test that confirms `lane` is kept in sync with `state` after an upsert (backward-compat guarantee).
- Confirm all existing tests still pass by running the full suite.

# Implementation

Add these test cases to the `ContractTests` function in `pkg/store/storetest/contract.go`:

```go
t.Run("State roundtrips", func(t *testing.T) {
    s := newStore(t)
    defer s.Close()

    if err := s.Build(nil); err != nil {
        t.Fatalf("Build: %v", err)
    }

    tk := &task.Task{
        Name:     "state-task",
        Lane:     "in-progress",
        State:    "in-progress",
        FilePath: "st.md",
    }
    if err := s.Upsert(tk); err != nil {
        t.Fatalf("Upsert: %v", err)
    }

    got, err := s.QueryByName("state-task")
    if err != nil {
        t.Fatalf("QueryByName: %v", err)
    }
    if got.State != "in-progress" {
        t.Errorf("State = %q, want %q", got.State, "in-progress")
    }
})

t.Run("Type roundtrips", func(t *testing.T) {
    s := newStore(t)
    defer s.Close()

    if err := s.Build(nil); err != nil {
        t.Fatalf("Build: %v", err)
    }

    tk := &task.Task{
        Name:     "typed-task",
        Lane:     "todo",
        State:    "todo",
        Type:     "story",
        FilePath: "tt.md",
    }
    if err := s.Upsert(tk); err != nil {
        t.Fatalf("Upsert: %v", err)
    }

    got, err := s.QueryByName("typed-task")
    if err != nil {
        t.Fatalf("QueryByName: %v", err)
    }
    if got.Type != "story" {
        t.Errorf("Type = %q, want %q", got.Type, "story")
    }
})

t.Run("Unblocked uses State", func(t *testing.T) {
    s := newStore(t)
    defer s.Close()

    tasks := []*task.Task{
        {Name: "dep-done", Lane: "done", State: "done", FilePath: "dd.md"},
        {Name: "blocked-by-done", Lane: "todo", State: "todo", DependsOn: "dep-done", FilePath: "bd.md"},
        {Name: "still-blocked", Lane: "todo", State: "todo", DependsOn: "other-task", FilePath: "sb.md"},
    }
    if err := s.Build(tasks); err != nil {
        t.Fatalf("Build: %v", err)
    }

    unblocked, err := s.Unblocked([]string{"done"})
    if err != nil {
        t.Fatalf("Unblocked: %v", err)
    }

    names := make(map[string]bool)
    for _, tk := range unblocked {
        names[tk.Name] = true
    }
    if !names["dep-done"] {
        t.Error("dep-done should be unblocked (no deps)")
    }
    if !names["blocked-by-done"] {
        t.Error("blocked-by-done should be unblocked (dep is done)")
    }
    if names["still-blocked"] {
        t.Error("still-blocked should not be unblocked")
    }
})
```

After adding the tests, run:

```bash
go test ./...
```

Fix any compilation errors before considering the subtask done.

# Acceptance Criteria

- `go test ./pkg/store/...` passes all tests including the three new ones.
- `go test ./...` passes with no failures.
- `go vet ./...` produces no warnings.
