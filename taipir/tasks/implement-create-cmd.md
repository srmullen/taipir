---
name: implement-create-cmd
description: Implement the `taipir create` CLI command in cmd/create.go.
board: main
lane: done
status: complete
tags: task-01
created-at: 2026-02-20
created-by: Claude
parent: create-task-command
depends-on: add-task-serializer
---

# Goals

- Create `cmd/create.go` with a Cobra command named `create`
- Support flags for all task attributes
- Prompt interactively for required fields (name, lane) when not provided via flags
- Default `created-at` to today's date; leave `created-by` empty by default
- Validate that the lane is one of the configured lanes
- Check that a file named `<name>.md` does not already exist in the tasks directory
- Write the task to `<tasks-dir>/<name>.md` using the `Format()` function from `add-task-serializer`
- Upsert the task to the SQLite store via `store.Upsert()`
- Register the command in `cmd/root.go`

# Flags

- `--name` / `-n`: Task name (prompted if missing)
- `--description` / `-d`: Short description
- `--lane` / `-l`: Kanban lane (prompted if missing, validated against configured lanes)
- `--tags`: Comma-separated tags
- `--priority`: Priority level
- `--assigned-to`: Assignee
- `--parent`: Parent task name
- `--depends-on`: Comma-separated dependency task names
- `--related`: Comma-separated related task names
- `--estimate`: Time estimate (e.g. "3h")
- `--due-date`: Due date in ISO format

# Implementation Notes

- Use `bufio.NewReader(os.Stdin)` for interactive prompts; show available lanes when prompting for lane
- Validate with `task.ValidateWithLanes()` before writing anything
- Call `store.Upsert()` after writing the file so the database stays in sync
- Add tests in `cmd/create_test.go` covering: flag-only flow, prompt flow, duplicate name error, invalid lane error
