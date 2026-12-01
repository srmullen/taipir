---
name: cli-list-by-arbitrary-flag-filter-helper
description: Add a ContainsValue helper to pkg/task for CSV-aware field matching.
board: main
lane: done
status: complete
tags: enhancement, task
created-at: "2026-02-23"
created-by: Claude
parent: cli-list-by-arbitrary-flag
---

# Goals

- Add an exported `ContainsValue(csv, target string) bool` function to `pkg/task`
  that returns true when `target` is one of the values in a comma-separated string.
- Add unit tests for the new function in `pkg/task/task_test.go`.

# Implementation

`ContainsValue` is the building block for all CSV-field filters. It should re-use
the existing unexported `splitCSV` helper already in `pkg/task/task.go`.

Add to `pkg/task/task.go` (after the existing `splitCSV` function):

```go
// ContainsValue reports whether target appears in the comma-separated string csv.
// Matching is case-insensitive and leading/trailing whitespace is ignored.
// Returns false if target is empty.
func ContainsValue(csv, target string) bool {
	target = strings.TrimSpace(target)
	if target == "" {
		return false
	}
	for _, v := range splitCSV(csv) {
		if strings.EqualFold(v, target) {
			return true
		}
	}
	return false
}
```

Add test cases to `pkg/task/task_test.go` in a new `TestContainsValue` test:

- `ContainsValue("enhancement, planning", "planning")` → true
- `ContainsValue("enhancement, planning", "Planning")` → true (case-insensitive)
- `ContainsValue("enhancement, planning", "bug")` → false
- `ContainsValue("", "anything")` → false
- `ContainsValue("solo", "solo")` → true
- `ContainsValue("a, b, c", "")` → false (empty target)

# Acceptance Criteria

- `go build ./...` succeeds with no errors.
- `go test ./pkg/task/...` passes, including the new `TestContainsValue` cases.
- `ContainsValue` is exported and callable from `cmd/` and `pkg/server/`.
- The existing `splitCSV` function is not modified or duplicated.
