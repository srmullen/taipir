---
name: cli-execute-command-cmd
description: Add taipir execute <task-name> CLI command that checks blockers, picks executor, and runs the task.
board: main
lane: done
tags: epic, cli, planning
created-at: "2026-02-24"
created-by: Claude
parent: cli-execute-command
depends-on: cli-execute-command-local, cli-execute-command-schema
---

# Goals

- Add a `taipir execute <task-name>` subcommand in `cmd/execute.go`.
- Before executing, verify all blocking dependencies are in a completed lane; error if any are not.
- Move the task to `in-progress` before running, then update the lane based on the executor result.
- Resolve which executor to use from the task's `executor` field (default `"local"`).
- Look up executor configuration from `cfg.Executors` to populate `ScriptDir` etc.

# Implementation

## `cmd/execute.go`

```go
package cmd

import (
    "context"
    "fmt"
    "os"

    "srmullen/taipir/pkg/executor"
    "srmullen/taipir/pkg/task"

    "github.com/spf13/cobra"
)

func newExecuteCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "execute <task-name>",
        Short: "Execute a task using its configured executor",
        Args:  cobra.ExactArgs(1),
        RunE: func(cmd *cobra.Command, args []string) error {
            cfg, err := loadConfig(cmd)
            if err != nil {
                return err
            }
            if err := requireDB(cfg); err != nil {
                return err
            }

            st, err := openStore(cfg)
            if err != nil {
                return err
            }
            defer st.Close()

            name := args[0]
            t, err := st.QueryByName(name)
            if err != nil {
                return err
            }

            // Check blockers
            blockers, err := st.Blockers(name)
            if err != nil {
                return err
            }
            completedLanes := completedLaneSet(cfg.Lanes)
            for _, b := range blockers {
                if !completedLanes[b.Lane] {
                    return fmt.Errorf("task %q is blocked by %q (lane: %s)", name, b.Name, b.Lane)
                }
            }

            // Move to in-progress
            inProgressLane := cfg.Lanes[2] // third lane by convention
            t.Lane = inProgressLane
            if err := writeAndSync(t, st); err != nil {
                return fmt.Errorf("moving task to in-progress: %w", err)
            }

            // Resolve executor type
            execType := t.Executor
            if execType == "" {
                execType = "local"
            }

            // Build the executor
            ex, err := buildExecutor(execType, cfg, st)
            if err != nil {
                return err
            }

            fmt.Fprintf(cmd.OutOrStdout(), "Executing task %q with executor %q\n", name, execType)

            result, err := ex.Execute(context.Background(), t)

            fmt.Fprintf(cmd.OutOrStdout(), "Result: %s\n", result)
            if err != nil {
                fmt.Fprintf(cmd.OutOrStdout(), "Error: %v\n", err)
            }
            return err
        },
    }
    return cmd
}

// buildExecutor constructs the right Executor from config.
func buildExecutor(execType string, cfg *config.Config, st store.Store) (executor.Executor, error) {
    switch execType {
    case "local":
        ec := cfg.Executors[execType] // zero value if absent
        doneLane := doneLane(cfg.Lanes)
        blockedLane := cfg.Lanes[1] // second lane = todo / ready
        return &executor.LocalExecutor{
            ScriptDir:   ec.ScriptDir,
            DoneLane:    doneLane,
            BlockedLane: blockedLane,
            WriteTask: func(t *task.Task) error {
                return writeAndSync(t, st)
            },
        }, nil
    default:
        return nil, fmt.Errorf("unknown executor type %q", execType)
    }
}

// writeAndSync writes the task's .md file and syncs it to the DB.
func writeAndSync(t *task.Task, st store.Store) error {
    content := task.Format(*t)
    if err := os.WriteFile(t.FilePath, []byte(content), 0644); err != nil {
        return fmt.Errorf("writing task file: %w", err)
    }
    return st.Upsert(t)
}

// completedLaneSet returns a set of lane names that are considered "done".
// By convention, the last non-cancelled lane is "done".
func completedLaneSet(lanes []string) map[string]bool {
    set := make(map[string]bool)
    for _, l := range lanes {
        if l == "done" || l == "complete" || l == "finished" || l == "shipped" {
            set[l] = true
        }
    }
    // Fallback: treat the second-to-last lane as done if no match
    if len(set) == 0 && len(lanes) >= 2 {
        set[lanes[len(lanes)-2]] = true
    }
    return set
}

// doneLane returns the first lane whose name looks like "done".
func doneLane(lanes []string) string {
    for _, l := range lanes {
        if l == "done" || l == "complete" || l == "finished" || l == "shipped" {
            return l
        }
    }
    if len(lanes) >= 2 {
        return lanes[len(lanes)-2]
    }
    return lanes[len(lanes)-1]
}
```

Register the command in `cmd/root.go` inside `NewRootCommand()`:

```go
rootCmd.AddCommand(newExecuteCmd())
```

## Missing imports

`buildExecutor` references `config` and `store` packages — add the imports:

```go
import (
    "srmullen/taipir/pkg/config"
    "srmullen/taipir/pkg/store"
    ...
)
```

## Tests — `cmd/execute_test.go`

Test that the command errors when there is no DB, when the task is not found, and when a blocker
is unresolved. Use `executeCommand` from `cmd_test.go` and `initDB` / `seedTasks` helpers.

At minimum:

```go
func TestExecuteCmd_UnknownTask(t *testing.T) {
    dir := t.TempDir()
    dbPath := filepath.Join(dir, "index.db")
    initDB(t, dir, dbPath)

    _, stderr, err := executeCommand([]string{
        "execute", "nonexistent-task",
        "--tasks-dir", dir, "--db-path", dbPath,
    })
    if err == nil {
        t.Fatal("expected error for unknown task")
    }
    _ = stderr
}
```

# Acceptance Criteria

- `taipir execute <task-name>` moves the task to `in-progress` before running, then updates the
  lane to `done` (or `todo` if blocked) after the executor returns.
- If any blocker task is not in a completed lane, the command exits with a non-zero status and
  prints a descriptive error.
- `taipir execute nonexistent` exits non-zero with an error message.
- Unknown executor type (e.g. `executor: kubernetes` with no implementation) exits non-zero with
  a descriptive error.
- `go test ./cmd/...` passes including the new execute tests.
- `go build ./...` and `go vet ./...` pass.
- `go test ./...` passes (no regressions in other packages).
