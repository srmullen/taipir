---
name: plan-01a-frontmatter
description: Define the task markdown format and frontmatter schema
status: backlog
tags: plan, task-01
created-at: 2026-02-16
created-by: Claude
parent: task-01
---

# Phase 1: Task Markdown Format & Frontmatter Schema

## Goal

Settle on the exact YAML frontmatter fields, which are required vs optional, and what conventions govern the markdown body.

## Proposed Frontmatter Schema

```yaml
---
# === Required fields ===
name: unique-task-id          # string, must be unique across all tasks
                              # convention: lowercase-kebab-case
                              # doubles as the "slug" / primary key
status: backlog               # string, must match a value defined in .taipir.toml

# === Recommended fields ===
description: Short summary     # string, one-liner shown in listings
tags: backend, database        # comma-separated list
created-at: 2026-02-16         # date (YYYY-MM-DD) or datetime
created-by: Sean Mullen        # free text
assigned-to: agent-1           # free text, empty if unassigned
priority: medium               # enum: critical, high, medium, low, none

# === Linking fields (see plan-01e) ===
parent: task-00                # name of parent task (at most one)
depends-on: task-02, task-03   # comma-separated names this task is blocked by
related: task-05               # comma-separated names of related tasks

# === Optional metadata ===
due-date: 2026-03-01           # date
updated-at: 2026-02-17         # date/datetime, updated on sync
column: in-progress            # Kanban column / swim-lane (defaults to status)
estimate: 3h                   # free text time estimate
---
```

### Status Values

Status values are **not hardcoded**. They are defined in `.taipir.toml` as an ordered list:

```toml
# .taipir.toml
statuses = [
    "backlog",
    "todo",
    "in-progress",
    "review",
    "done",
    "cancelled",
]
```

**Key rules:**

- The list order defines the workflow progression (leftmost = earliest, rightmost = most complete). This ordering is used by `taipir list` for default sort order and could drive future Kanban board rendering.
- Projects can add, remove, or rename statuses freely to match their workflow (e.g. `["idea", "planned", "doing", "testing", "shipped"]`).
- If `.taipir.toml` is missing or has no `statuses` key, a sensible default list is used: `["backlog", "todo", "in-progress", "review", "done", "cancelled"]`.
- Validation during `taipir build` warns if a task's `status` value does not appear in the configured list.

### Required vs Optional

Only **`name`** and **`status`** are required. Everything else is optional. The parser should emit a clear error if a file is missing a required field.

## Markdown Body Conventions

- The body after the frontmatter closing `---` is free-form markdown.
- It is **not** indexed into the database (the database stores frontmatter fields only).
- Agents and humans use the body for detailed descriptions, acceptance criteria, notes, etc.
- The body is never modified by Taipir commands; only frontmatter is programmatically updated.

## File Naming Convention

- File name should match the `name` field: `<name>.md` (e.g. `task-01.md` for `name: task-01`).
- The parser uses the frontmatter `name` field as the canonical identifier, not the filename. A warning is emitted if they disagree.

## Implementation Steps

1. **No code yet.** This phase is purely a design document.
2. Create a Go struct `TaskFrontmatter` in `pkg/task/task.go` that mirrors the schema above.
3. Write unit tests that validate sample frontmatter against the struct (done in Phase 2).
