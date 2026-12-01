---
name: cli-execute-command-local
description: Implement LocalExecutor that runs a configured shell script with task fields as env vars.
board: main
lane: done
tags: epic, cli, planning
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
depends-on: cli-execute-command-executor-pkg
---

# Goals

- Implement `LocalExecutor` in `pkg/executor/local.go`.
- The executor finds and runs a script from a configured directory.
- Task fields are passed as environment variables (`TAIPIR_TASK_*`).
- Exit codes are mapped to `Result` values; the executor updates the task's lane after running.

# Implementation

## Exit code convention

Scripts signal their outcome via exit code:

| Exit code | Meaning                       | Executor action                    |
|-----------|-------------------------------|------------------------------------|
| `0`       | Task completed successfully   | Move task lane to done-lane        |
| `2`       | Task is blocked               | Move task lane to blocked/todo     |
| any other | Task failed                   | Leave lane unchanged, return error |

The blocked exit code (`2`) is deliberately not `1` to avoid confusion with general shell errors.

## Script discovery

`LocalExecutor` looks for a run script in the configured `ScriptDir`. It checks:

1. `<ScriptDir>/run.sh` (Linux/macOS)
2. `<ScriptDir>/run.bat` (Windows, checked when `runtime.GOOS == "windows"`)

If neither is found, it returns an error describing where it looked.

## `pkg/executor/local.go`

```go
package executor

import (
    "context"
    "fmt"
    "os"
    "os/exec"
    "path/filepath"
    "runtime"

    "srmullen/taipir/pkg/task"
)

// LocalExecutor runs a task by invoking a shell script on the local machine.
type LocalExecutor struct {
    // ScriptDir is the directory containing the run script.
    // Defaults to ".taipir/executors/local" relative to the working directory.
    ScriptDir string

    // DoneLane is the lane to move the task to on success.
    DoneLane string

    // BlockedLane is the lane to move the task to on exit code 2.
    BlockedLane string

    // WriteTask persists an updated task file and syncs the DB.
    // Callers inject this to avoid circular imports.
    WriteTask func(t *task.Task) error
}

func (e *LocalExecutor) Execute(ctx context.Context, t *task.Task) (Result, error) {
    script, err := e.findScript()
    if err != nil {
        return ResultFailed, err
    }

    cmd := exec.CommandContext(ctx, script)
    cmd.Env = append(os.Environ(), TaskEnv(t)...)
    cmd.Stdout = os.Stdout
    cmd.Stderr = os.Stderr

    runErr := cmd.Run()

    if runErr == nil {
        // exit 0 — done
        if e.WriteTask != nil && e.DoneLane != "" {
            t.Lane = e.DoneLane
            _ = e.WriteTask(t)
        }
        return ResultDone, nil
    }

    if exitErr, ok := runErr.(*exec.ExitError); ok {
        if exitErr.ExitCode() == 2 {
            // exit 2 — blocked
            if e.WriteTask != nil && e.BlockedLane != "" {
                t.Lane = e.BlockedLane
                _ = e.WriteTask(t)
            }
            return ResultBlocked, nil
        }
    }

    return ResultFailed, fmt.Errorf("script exited with error: %w", runErr)
}

func (e *LocalExecutor) findScript() (string, error) {
    dir := e.ScriptDir
    if dir == "" {
        dir = filepath.Join(".taipir", "executors", "local")
    }

    candidates := []string{filepath.Join(dir, "run.sh")}
    if runtime.GOOS == "windows" {
        candidates = append(candidates, filepath.Join(dir, "run.bat"))
    }

    for _, p := range candidates {
        if _, err := os.Stat(p); err == nil {
            return p, nil
        }
    }
    return "", fmt.Errorf("no run script found in %s (looked for run.sh / run.bat)", dir)
}
```

## Tests — `pkg/executor/local_test.go`

Use a temporary directory with a small shell script to exercise the exit code paths.
Skip on Windows (shell scripts are platform-specific) by checking `runtime.GOOS`.

```go
package executor

import (
    "context"
    "os"
    "path/filepath"
    "runtime"
    "testing"

    "srmullen/taipir/pkg/task"
)

func writeScript(t *testing.T, dir, content string) {
    t.Helper()
    if err := os.MkdirAll(dir, 0755); err != nil {
        t.Fatal(err)
    }
    p := filepath.Join(dir, "run.sh")
    if err := os.WriteFile(p, []byte(content), 0755); err != nil {
        t.Fatal(err)
    }
}

func TestLocalExecutor_Done(t *testing.T) {
    if runtime.GOOS == "windows" {
        t.Skip("shell scripts not supported on windows")
    }
    dir := t.TempDir()
    writeScript(t, dir, "#!/bin/sh\nexit 0\n")

    ex := &LocalExecutor{ScriptDir: dir, DoneLane: "done"}
    tk := &task.Task{Name: "test-task", Lane: "in-progress"}

    var written *task.Task
    ex.WriteTask = func(t *task.Task) error { written = t; return nil }

    res, err := ex.Execute(context.Background(), tk)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if res != ResultDone {
        t.Errorf("expected ResultDone, got %v", res)
    }
    if written == nil || written.Lane != "done" {
        t.Errorf("expected task lane updated to 'done'")
    }
}

func TestLocalExecutor_Blocked(t *testing.T) {
    if runtime.GOOS == "windows" {
        t.Skip("shell scripts not supported on windows")
    }
    dir := t.TempDir()
    writeScript(t, dir, "#!/bin/sh\nexit 2\n")

    ex := &LocalExecutor{ScriptDir: dir, BlockedLane: "todo"}
    tk := &task.Task{Name: "test-task", Lane: "in-progress"}

    var written *task.Task
    ex.WriteTask = func(t *task.Task) error { written = t; return nil }

    res, err := ex.Execute(context.Background(), tk)
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if res != ResultBlocked {
        t.Errorf("expected ResultBlocked, got %v", res)
    }
    if written == nil || written.Lane != "todo" {
        t.Errorf("expected task lane updated to 'todo'")
    }
}

func TestLocalExecutor_Failed(t *testing.T) {
    if runtime.GOOS == "windows" {
        t.Skip("shell scripts not supported on windows")
    }
    dir := t.TempDir()
    writeScript(t, dir, "#!/bin/sh\nexit 1\n")

    ex := &LocalExecutor{ScriptDir: dir}
    tk := &task.Task{Name: "test-task", Lane: "in-progress"}
    ex.WriteTask = func(t *task.Task) error { return nil }

    res, err := ex.Execute(context.Background(), tk)
    if err == nil {
        t.Fatal("expected error for exit code 1")
    }
    if res != ResultFailed {
        t.Errorf("expected ResultFailed, got %v", res)
    }
}

func TestLocalExecutor_NoScript(t *testing.T) {
    ex := &LocalExecutor{ScriptDir: t.TempDir()}
    tk := &task.Task{Name: "test-task", Lane: "in-progress"}

    _, err := ex.Execute(context.Background(), tk)
    if err == nil {
        t.Fatal("expected error when no script exists")
    }
}
```

# Acceptance Criteria

- `pkg/executor/local.go` exports `LocalExecutor` implementing `Executor`.
- Exit code 0 → `ResultDone`, task lane updated to `DoneLane` via `WriteTask`.
- Exit code 2 → `ResultBlocked`, task lane updated to `BlockedLane` via `WriteTask`.
- Any other non-zero exit → `ResultFailed`, error returned, `WriteTask` not called for lane update.
- Missing script → returns a descriptive error.
- `go test ./pkg/executor/...` passes (all four test cases pass on Linux/macOS).
- `go build ./...` and `go vet ./...` pass.
