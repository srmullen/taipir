---
name: cli-list-by-arbitrary-flag
description: List taipir tasks by any arbitrary attributes.
lane: backlog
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
