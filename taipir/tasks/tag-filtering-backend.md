---
name: tag-filtering-backend
description: Extend Go tag filter matching from single-value exact match to OR-match across multiple tags
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-07-28"
created-by: Claude
parent: tag-filtering
---

## Parent

tag-filtering

## What to build

Change `pkg/task/filter.go`'s tag matching from a single exact-match check (`ContainsValue(t.Tags, f.Tags)`) to an OR-match: split `f.Tags` on commas into a list of selected tags, and match a task if it has *any* one of them (case-insensitive, reusing the existing `ContainsValue`/`splitCSV` helpers per-value). The wire format is unchanged — `?tags=a,b` already looks like a plausible query string — so no API type or query-param shape changes are needed, only the Go-side matching logic.

Update/extend the existing tag-filter test coverage (`pkg/task/filter_test.go` and `pkg/server/server_test.go`'s `TestHandleListTasks_filterByTags`) to cover multi-tag OR-match cases (task matches when it has one of several requested tags; task excluded when it has none of them).

See docs/adr/0017-tag-filtering.md for full rationale.

## Acceptance criteria

- [ ] `?tags=a,b` matches tasks having tag `a` OR tag `b` (not requiring both)
- [ ] Single-tag filtering (`?tags=a`) continues to work exactly as before
- [ ] Case-insensitive matching is preserved
- [ ] Go unit tests cover multi-tag OR-match in pkg/task/filter_test.go
- [ ] Server-level test coverage extended in pkg/server/server_test.go for multi-tag filtering

## Blocked by

None - can start immediately
