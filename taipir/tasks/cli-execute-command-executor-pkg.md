---
name: cli-execute-command-executor-pkg
description: Create pkg/executor/ with the Executor interface, Result type, and task-to-env helpers.
board: main
lane: done
tags: epic, cli, planning
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
---

# Goals

- Define the `Executor` interface that all executor backends implement.
- Define a `Result` type so callers can distinguish done / blocked / failed outcomes.
- Provide a `TaskEnv` helper that converts a `task.Task` into a `[]string` of `KEY=VALUE`
  environment variables for injection into subprocesses.

# Implementation

Create `pkg/executor/executor.go`:

```go
package executor

import (
    "context"
    "srmullen/taipir/pkg/task"
)

// Result describes the outcome of an executor run.
type Result int

const (
    ResultDone    Result = iota // task completed successfully
    ResultBlocked               // task is blocked and cannot proceed
    ResultFailed                // task failed (non-recoverable)
)

func (r Result) String() string {
    switch r {
    case ResultDone:
        return "done"
    case ResultBlocked:
        return "blocked"
    default:
        return "failed"
    }
}

// Executor runs a task in some execution environment.
type Executor interface {
    Execute(ctx context.Context, t *task.Task) (Result, error)
}
```

Create `pkg/executor/env.go`:

```go
package executor

import (
    "fmt"
    "srmullen/taipir/pkg/task"
)

// TaskEnv converts a task's fields into a slice of KEY=VALUE strings
// suitable for passing to exec.Cmd.Env. All fields use a TAIPIR_ prefix.
// Empty fields are omitted.
func TaskEnv(t *task.Task) []string {
    pairs := []struct{ key, val string }{
        {"TAIPIR_TASK_NAME", t.Name},
        {"TAIPIR_TASK_LANE", t.Lane},
        {"TAIPIR_TASK_DESCRIPTION", t.Description},
        {"TAIPIR_TASK_STATUS", t.Status},
        {"TAIPIR_TASK_TAGS", t.Tags},
        {"TAIPIR_TASK_CREATED_AT", t.CreatedAt},
        {"TAIPIR_TASK_CREATED_BY", t.CreatedBy},
        {"TAIPIR_TASK_ASSIGNED_TO", t.AssignedTo},
        {"TAIPIR_TASK_PRIORITY", t.Priority},
        {"TAIPIR_TASK_PARENT", t.Parent},
        {"TAIPIR_TASK_DEPENDS_ON", t.DependsOn},
        {"TAIPIR_TASK_RELATED", t.Related},
        {"TAIPIR_TASK_DUE_DATE", t.DueDate},
        {"TAIPIR_TASK_ESTIMATE", t.Estimate},
        {"TAIPIR_TASK_EXECUTOR", t.Executor},
        {"TAIPIR_TASK_FILE_PATH", t.FilePath},
    }
    var env []string
    for _, p := range pairs {
        if p.val != "" {
            env = append(env, fmt.Sprintf("%s=%s", p.key, p.val))
        }
    }
    return env
}
```

Note: `t.Executor` references the field added in `cli-execute-command-schema`. If that subtask
has not been merged yet, temporarily omit the `TAIPIR_TASK_EXECUTOR` entry and add it when the
schema subtask lands.

Create `pkg/executor/env_test.go`:

```go
package executor

import (
    "slices"
    "testing"

    "srmullen/taipir/pkg/task"
)

func TestTaskEnv(t *testing.T) {
    tk := &task.Task{
        Name:        "my-task",
        Lane:        "todo",
        Description: "A test task",
        Tags:        "go, cli",
    }
    env := TaskEnv(tk)

    must := []string{
        "TAIPIR_TASK_NAME=my-task",
        "TAIPIR_TASK_LANE=todo",
        "TAIPIR_TASK_DESCRIPTION=A test task",
        "TAIPIR_TASK_TAGS=go, cli",
    }
    for _, want := range must {
        if !slices.Contains(env, want) {
            t.Errorf("expected env to contain %q", want)
        }
    }

    // Empty fields must not appear
    for _, e := range env {
        if e == "TAIPIR_TASK_PRIORITY=" {
            t.Errorf("expected empty PRIORITY to be omitted")
        }
    }
}
```

# Acceptance Criteria

- `pkg/executor/executor.go` exists and exports `Executor`, `Result`, `ResultDone`,
  `ResultBlocked`, `ResultFailed`.
- `Result.String()` returns `"done"`, `"blocked"`, or `"failed"` for the respective constants.
- `pkg/executor/env.go` exports `TaskEnv(*task.Task) []string`.
- `go test ./pkg/executor/...` passes including `TestTaskEnv`.
- `go build ./...` and `go vet ./...` pass.
