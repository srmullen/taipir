---
name: add-task-serializer
description: Add a Format function to pkg/task that serializes a Task struct back to markdown with YAML frontmatter.
board: main
lane: done
status: complete
tags: task-01
created-at: 2026-02-20
created-by: Claude
parent: create-task-command
---

# Goals

- Add a `Format(task Task) string` function to `pkg/task/task.go`
- Output should be valid taipir markdown: YAML frontmatter delimited by `---`, followed by the task body
- Only include non-empty optional fields in the frontmatter
- Add tests in `pkg/task/task_test.go` verifying that output round-trips through `Parse()` without loss

# Implementation Notes

- Use `gopkg.in/yaml.v3` to marshal the frontmatter fields
- Frontmatter field order convention: name, description, lane, status, tags, created-at, created-by, assigned-to, priority, estimate, due-date, updated-at, parent, depends-on, related
- If `Body` is non-empty, append it after the closing `---` separator
- The serialized output must be parseable by the existing `Parse()` function
