---
name: workflow-engine-task-model
description: Update task frontmatter and markdown structure — replace `lane` with `state`, add `type` and `verify` fields, add structured Agent Log section.
lane: done
status: complete
tags: task-model, statecharts, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-statechart-schema
---

# Goals

- Replace the `lane` frontmatter field with `state` (which may be a compound path like `review.code-review`)
- Add `type` field referencing a task type (which maps to a statechart definition)
- Add optional `verify` field for a shell command used as a completion guard
- Add a structured `## Agent Log` section to the markdown body convention
- Update `pkg/task` (Task struct, Parse, Format, Validate) to reflect these changes
- Keep `lane` parseable as a fallback during migration (don't break existing task files)

# Implementation

### `pkg/task/task.go`

Update the `Task` struct:

```go
type Task struct {
    Name        string   `yaml:"name"`
    Description string   `yaml:"description"`
    Type        string   `yaml:"type,omitempty"`       // references a task type in config
    State       string   `yaml:"state,omitempty"`      // current statechart state
    Lane        string   `yaml:"lane,omitempty"`        // deprecated, kept for migration
    Verify      string   `yaml:"verify,omitempty"`      // shell command for completion guard
    Tags        []string `yaml:"tags,omitempty"`
    // ... existing fields unchanged
}
```

In `Parse()`, if `state` is absent but `lane` is present, copy `lane` into `state` so callers always see `state`. Log a deprecation notice.

In `Validate()`, add:
- `state` (or `lane`) must be non-empty
- `type` is optional but if present must be a non-empty string

### Agent Log convention

Document (in code comments and a test fixture) that task markdown bodies should use this section for agent entries:

```markdown
## Agent Log

### <agent-id> (<RFC3339 timestamp>)
<free-form notes about what was done>
Files changed: <list>
```

The parser does not need to parse the Agent Log — it is append-only prose. The convention is enforced by documentation and agent instructions, not code.

### Update example tasks

Update `examples/tasks/task1.md` to use `state` instead of `lane` and add a `type` field so the examples stay current.

# Acceptance Criteria

- `Task` struct has `State`, `Type`, and `Verify` fields
- `Parse()` populates `State` from either `state` or `lane` frontmatter (with `lane` as fallback)
- `Format()` writes `state:` not `lane:` for new/updated tasks
- `Validate()` accepts tasks with either `state` or `lane` set
- Existing task files in `taipir/tasks/` continue to parse without error
- `go test ./pkg/task/...` passes
