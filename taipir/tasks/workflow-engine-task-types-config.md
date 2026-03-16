---
name: workflow-engine-task-types-config
description: Add task type declarations to .taipir.toml config — each type references a statechart YAML file.
lane: done
status: complete
tags: config, statecharts, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
depends-on: workflow-engine-statechart-schema
---

# Goals

- Add a `[task_types]` section to `.taipir.toml` config format
- Each task type maps a name to a statechart file path
- Update `pkg/config` to parse and expose task type declarations
- Provide a default task type (`default`) pointing to a bundled statechart if none is configured

# Implementation

### `.taipir.toml` additions

```toml
[task_types]
story   = "statecharts/story.yaml"
bug     = "statecharts/bug.yaml"
default = "statecharts/default.yaml"
```

### `pkg/config/config.go`

Add to the `Config` struct:

```go
type Config struct {
    TasksDir  string            `toml:"tasks_dir"`
    DBPath    string            `toml:"db_path"`
    Lanes     []string          `toml:"lanes"`          // kept for migration/display
    TaskTypes map[string]string `toml:"task_types"`     // name -> statechart file path
}
```

In the `defaults()` function, set:

```go
TaskTypes: map[string]string{
    "default": "statecharts/default.yaml",
},
```

Add a helper method:

```go
// StatechartPath returns the statechart file path for a given task type.
// Falls back to the "default" type if the named type is not configured.
func (c *Config) StatechartPath(taskType string) (string, bool) {
    if path, ok := c.TaskTypes[taskType]; ok {
        return path, true
    }
    if path, ok := c.TaskTypes["default"]; ok {
        return path, true
    }
    return "", false
}
```

### Statechart file resolution

Statechart paths in config are relative to the directory containing `.taipir.toml` (i.e., the project root). The config loader should expose the base directory so callers can resolve absolute paths.

# Acceptance Criteria

- `Config.TaskTypes` is populated from `[task_types]` in `.taipir.toml`
- `Config.StatechartPath("story")` returns the configured path when present
- `Config.StatechartPath("unknown")` falls back to the `default` entry
- Missing `[task_types]` section uses the default value without error
- `go test ./pkg/config/...` passes
