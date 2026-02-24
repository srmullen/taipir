---
name: cli-execute-command
description: Add --tags, --priority, and --parent flags to taipir list.
lane: todo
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
