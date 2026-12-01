---
name: cli-list-by-arbitrary-flag-cli
description: Add --tags, --priority, and --parent flags to taipir list.
board: main
lane: done
status: complete
tags: enhancement, task
created-at: "2026-02-23"
created-by: Claude
parent: cli-list-by-arbitrary-flag
depends-on: cli-list-by-arbitrary-flag-filter-helper
---

# Goals

- Add `--tags`, `--priority`, and `--parent` string flags to `taipir list`.
- `--tags` does CSV-aware matching: `--tags planning` matches tasks whose `tags`
  field contains "planning" as one of its comma-separated values.
- `--priority` and `--parent` do exact string matching, consistent with the
  existing `--status` and `--assigned` flags.

# Implementation

**File to change: `cmd/list.go`**

Extend the in-memory filter block (lines 41-55) to also check the three new flags.
Keep the pattern consistent with `--status` and `--assigned`.

```go
// Inside RunE, after fetching tasks from the store:

tagsFilter, _     := cmd.Flags().GetString("tags")
priorityFilter, _ := cmd.Flags().GetString("priority")
parentFilter, _   := cmd.Flags().GetString("parent")

if statusFilter != "" || assignedFilter != "" ||
    tagsFilter != "" || priorityFilter != "" || parentFilter != "" {
    var filtered []*task.Task
    for _, t := range tasks {
        if statusFilter != "" && t.Status != statusFilter {
            continue
        }
        if assignedFilter != "" && t.AssignedTo != assignedFilter {
            continue
        }
        if tagsFilter != "" && !task.ContainsValue(t.Tags, tagsFilter) {
            continue
        }
        if priorityFilter != "" && t.Priority != priorityFilter {
            continue
        }
        if parentFilter != "" && t.Parent != parentFilter {
            continue
        }
        filtered = append(filtered, t)
    }
    tasks = filtered
}
```

Register the three new flags at the bottom of `newListCmd()`:

```go
cmd.Flags().String("tags",     "", "filter by tag (CSV-aware, e.g. --tags planning)")
cmd.Flags().String("priority", "", "filter by priority (exact match)")
cmd.Flags().String("parent",   "", "filter by parent task name (exact match)")
```

**Tests**

Add or extend tests in `cmd/cmd_test.go` (or create `cmd/list_test.go`) using the
existing helpers in `cmd/root_test.go` (e.g. `newTestCmd` / `executeCommand`).

Test cases to cover:
- `taipir list --tags planning` returns only tasks whose tags contain "planning".
- `taipir list --tags PLANNING` returns the same tasks (case-insensitive).
- `taipir list --tags nonexistent` returns an empty table.
- `taipir list --priority high` returns only tasks with priority "high".
- `taipir list --parent some-parent` returns only tasks with that parent.
- `taipir list --lane backlog --tags planning` combines lane + tag filters correctly.

# Acceptance Criteria

- `go build ./...` succeeds.
- `go test ./cmd/...` passes, including new filter tests.
- `taipir list --help` shows `--tags`, `--priority`, and `--parent` in the flags list.
- `taipir list --tags planning` (with a seeded DB) lists only tasks that have
  "planning" in their tags field, regardless of other tags present.
- Existing `--lane`, `--status`, and `--assigned` flags still work correctly.
