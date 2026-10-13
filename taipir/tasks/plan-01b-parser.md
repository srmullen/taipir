---
name: plan-01b-parser
description: Build the Go package that parses task markdown files
board: main
lane: done
status: complete
tags: plan, task-01
created-at: 2026-02-16
created-by: Claude
parent: task-01
depends-on: plan-01a-frontmatter
---

# Phase 2: Task Parser Package

## Goal

Create a `pkg/task` package that can read a `.md` file (or a directory of them), parse the YAML frontmatter, and return structured Go values.

## New Dependency

- `github.com/adrg/frontmatter` - lightweight YAML/TOML/JSON frontmatter parser (uses `gopkg.in/yaml.v2` under the hood). Alternatively, a manual split on `---` delimiters + `gopkg.in/yaml.v3` would also work and avoids the extra dependency.

**Recommendation:** Use `gopkg.in/yaml.v3` directly with a small helper that splits on `---`. This keeps dependencies minimal and gives full control over error messages.

## Package Layout

```
pkg/
  task/
    task.go          # Task struct, frontmatter parsing
    task_test.go     # Unit tests
    loader.go        # LoadFile, LoadDir functions
    loader_test.go   # Loader tests
    testdata/
      valid-task.md
      missing-name.md
      missing-lane.md
      bad-yaml.md
      with-links.md
```

## Key Types

```go
// pkg/task/task.go

package task

import "time"

type Task struct {
    // Required
    Name string `yaml:"name"`
    Lane string `yaml:"lane"` // board column (must match a configured lane)

    // Recommended
    Description string   `yaml:"description"`
    Status      string   `yaml:"status"` // arbitrary free-text (e.g. "blocked", "in progress")
    Tags        []string // parsed from comma-separated string
    CreatedAt   time.Time `yaml:"created-at"`
    CreatedBy   string    `yaml:"created-by"`
    AssignedTo  string    `yaml:"assigned-to"`
    Priority    string    `yaml:"priority"`

    // Linking
    Parent    string   `yaml:"parent"`
    DependsOn []string // parsed from comma-separated string
    Related   []string // parsed from comma-separated string

    // Optional
    DueDate   *time.Time `yaml:"due-date"`
    UpdatedAt *time.Time `yaml:"updated-at"`
    Estimate  string     `yaml:"estimate"`

    // Not from frontmatter
    FilePath string // absolute path to the source .md file
    BodyMD   string // raw markdown body (not indexed)
}
```

Note: YAML tags like `created-at` contain hyphens. `gopkg.in/yaml.v3` handles this fine. For comma-separated fields (`tags`, `depends-on`, `related`), implement a custom `UnmarshalYAML` or post-process after initial parsing.

## Key Functions

```go
// ParseFile reads a single .md file and returns a Task.
func ParseFile(path string) (*Task, error)

// ParseDir reads all .md files in a directory and returns a slice of Tasks.
// It does NOT recurse into subdirectories (flat task folder).
func ParseDir(dir string) ([]*Task, error)

// Validate checks required fields and returns a list of validation errors.
func (t *Task) Validate() []error
```

## Validation Rules

| Rule | Error message |
|------|--------------|
| `name` is empty | `"name" is required` |
| `lane` is empty | `"lane" is required` |
| `lane` not in configured lanes | `"lane" must be one of: ...` (warning, values from .taipir.toml) |
| `name` contains spaces or uppercase | warning (not an error), suggest kebab-case |
| `parent` references a name not found in the directory | warning at LoadDir level |

## Implementation Steps

1. `go get gopkg.in/yaml.v3`
2. Create `pkg/task/task.go` with the `Task` struct and `ParseFile` function.
3. Write `pkg/task/task_test.go` with table-driven tests covering valid files, missing required fields, bad YAML, and comma-separated list parsing.
4. Create `pkg/task/loader.go` with `ParseDir`.
5. Write `pkg/task/loader_test.go` testing directory loading and cross-file validation warnings.
6. Add test fixtures under `pkg/task/testdata/`.
