---
name: cli-list-by-arbitrary-flag
description: List taipir tasks by any arbitrary attributes.
board: main
lane: done
status: complete
tags: enhancement, planning
created-at: "2026-02-23"
created-by: srmullen
---

# Goals

- A user should be able to query tasks by any of the tags.
- Should be able to query attributes that have more than one comma separated value. example `taipir list --tags planning` should list this task.

# Things to consider

- Are there any downsides to doing this. How does it affect the complexity of the application?
- How does it affect the data model?

# Child Tasks

| Task name                                      | Description                                                    |
|------------------------------------------------|----------------------------------------------------------------|
| `cli-list-by-arbitrary-flag-filter-helper`     | Add ContainsValue helper to pkg/task for CSV-aware matching    |
| `cli-list-by-arbitrary-flag-cli`               | Add --tags, --priority, --parent flags to taipir list          |
| `cli-list-by-arbitrary-flag-http`              | Add ?tags, ?priority, ?parent query params to GET /api/tasks   |

---

## Execution Report

**Date:** 2026-02-23

### Changes

- `pkg/task/task.go`: Added exported `ContainsValue(csv, target string) bool` that checks whether a target string appears in a comma-separated field. Case-insensitive, reuses the existing `splitCSV` helper.
- `pkg/task/task_test.go`: Added `TestContainsValue` with 9 cases covering matches, case-insensitivity, empty inputs, and non-matches.
- `cmd/list.go`: Added `--tags` (CSV-aware via `ContainsValue`), `--priority`, and `--parent` flags to `taipir list`. Extended the in-memory filter block consistently with the existing `--status`/`--assigned` pattern.
- `cmd/list_test.go`: New test file with 7 tests covering tag filtering, case-insensitivity, no-match, priority filter, parent filter, lane+tags combined, and help text.
- `pkg/server/handlers.go`: Added `?tags`, `?priority`, and `?parent` query parameters to `GET /api/tasks`, mirroring the CLI filter logic.
- `pkg/server/server_test.go`: Added 6 new tests for the HTTP query params: tags filter, case-insensitive tags, no-match tags, priority filter, parent filter, and lane+tags combined.

### Decisions & Trade-offs

- All new filters are in-memory post-fetch, consistent with how `--status` and `--assigned` already work. No schema changes or new store methods were needed.
- Tags use `ContainsValue` for CSV-aware matching; `--priority` and `--parent` use exact string matching since those fields are single-valued.
- `--tags` accepts one value at a time (e.g. `--tags planning`). Filtering by multiple tags simultaneously is a potential follow-up.

### Follow-up Tasks

- Support multiple `--tags` values (AND or OR semantics) for more expressive filtering.
- Consider adding `--created-by` and `--assigned` as named flags alongside the existing positional filters.
