---
name: cli-execute-command
description: Add --tags, --priority, and --parent flags to taipir list.
board: main
lane: done
status: complete
tags: epic, cli, planning
created-at: "2026-02-24"
created-by: srmullen
---

# CLI Execute Command

This is probably more of an epic than just a small set of tasks. The ultimate goal is to be able to configure how much the process of moving tasks through the board is autonomous. When a task is executed the correct environment should be created for it (ex. a docker container with the needed dev tools and an authenticated claude code), it should checkout a branch with the same name as the task, implement what is described in the task, and then push the branch to the correct repository. That's just an example of a development task, there can be other types of tasks, such as qa, code review, architechture, etc. Need to figure out the correct boundaries for configuring this behavior. Is it in taipir.toml config? Or is it in the execution environment and scripts?

# Goals

- Taipir should have a command that is able to execute a task in a consistent manner.
- There needs to be a way to define the context of task execution. Should be able to execute tasks locally, in docker containers, on kubernetes cluster, etc.
- Tasks need a way to report when they complete or if they are blocked.
- The repeatable task work should be offloaded to scripts rather than an llm.
- There should be a way to indicate the task execution environment in the task attributes.

# Child Tasks

| Task name                            | Description                                                                        |
|--------------------------------------|------------------------------------------------------------------------------------|
| `cli-execute-command-schema`         | Add executor field to task struct, DB schema, sqlc codegen, and config             |
| `cli-execute-command-executor-pkg`   | Create pkg/executor/ with Executor interface, Result type, and TaskEnv helper      |
| `cli-execute-command-local`          | Implement LocalExecutor with script discovery, env injection, and exit code mapping |
| `cli-execute-command-cmd`            | Add taipir execute command: check blockers, pick executor, run, update lane        |

---

## Execution Report

**Date:** 2026-02-24

### Changes

- `pkg/task/task.go`: Added `Executor string` field to `Task` struct and `writeFMField` call in `Format()` so tasks can declare which executor to use, with full round-trip through `Parse`/`Format`.
- `pkg/store/sqlite/schema.sql`: Added `executor TEXT` column to the tasks table schema.
- `pkg/store/sqlite/sqlite.go`: Added `executor TEXT` to embedded schema const; updated `toUpsertParams` and `fromRow` to include the `Executor` field.
- `pkg/store/sqlite/queries.sql`: Added `executor` to `UpsertTask` INSERT, VALUES, and ON CONFLICT UPDATE clauses.
- `pkg/store/sqlite/db/models.go`: Manually added `Executor sql.NullString` to the `Task` struct (sqlc not available in environment).
- `pkg/store/sqlite/db/queries.sql.go`: Manually updated all SELECT query constants and scan calls to include `executor`; updated `UpsertTaskParams` and `UpsertTask` function.
- `pkg/config/config.go`: Added `ExecutorConfig` struct with `ScriptDir` field and `Executors map[string]ExecutorConfig` to `Config` so `.taipir.toml` can configure per-executor settings.
- `pkg/executor/executor.go`: Created new package defining `Executor` interface, `Result` type (`ResultDone`, `ResultBlocked`, `ResultFailed`), and `Result.String()`.
- `pkg/executor/env.go`: Created `TaskEnv(*task.Task) []string` helper that maps task fields to `TAIPIR_TASK_*` environment variables for subprocess injection.
- `pkg/executor/env_test.go`: Tests for `TaskEnv` verifying required variables are present and empty fields are omitted.
- `pkg/executor/local.go`: Implemented `LocalExecutor` that discovers a run script (`run.sh` / `run.bat`), injects task env vars, and maps exit codes: 0→done, 2→blocked, other→failed.
- `pkg/executor/local_test.go`: Tests covering done, blocked, failed, and missing-script scenarios.
- `cmd/execute.go`: Added `taipir execute <task-name>` command that checks blockers, moves task to in-progress, picks executor from task's `executor` field (defaults to `local`), runs it, and reports the result.
- `cmd/root.go`: Registered `newExecuteCmd()` in `NewRootCommand()`.
- `cmd/execute_test.go`: Tests for no-DB, unknown task, blocked dependency, and unknown executor type error cases.

### Decisions & Trade-offs

- **Manual sqlc regeneration**: Since `sqlc` is not installed in the environment, all generated files (`db/models.go`, `db/queries.sql.go`) were updated manually to match the new schema. The queries.sql source and schema.sql remain the source of truth; running `sqlc generate` in future would produce equivalent output.
- **Exit code 2 for "blocked"**: Following the task spec's convention where exit 2 signals "blocked" (distinct from exit 1, which is a general shell error).
- **Dependency injection for WriteTask**: `LocalExecutor.WriteTask` is a function field rather than interface to avoid circular imports between `cmd` and `executor` packages.
- **`doneLane` renamed to `resolveDoneLane`**: The task spec used `doneLane` as both a variable and function name in the same scope; renamed the helper to `resolveDoneLane` to avoid the conflict.

### Follow-up Tasks

- Add `taipir execute` integration with Docker containers (DockerExecutor backend)
- Add `taipir execute` integration with Kubernetes (KubernetesExecutor backend)
- Add git branch checkout as part of executor pre-run step (branch name = task name)
- Add `executor` field display to `taipir show` and `taipir list` output
