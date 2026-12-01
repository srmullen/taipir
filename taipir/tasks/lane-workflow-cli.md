---
name: lane-workflow-cli
description: taipir lane workflow CLI command reading via pkg/laneworkflow
board: main
lane: done
status: complete
tags: ready-for-agent
created-at: "2026-08-14"
created-by: Claude (grilling session)
parent: lane-workflow-docs
depends-on: lane-workflow-read-path
---

## Parent

lane-workflow-docs

## What to build

Add a new `taipir lane` CLI command group with a first subcommand, `taipir lane workflow <lane-name> [--board <board>]`. It resolves the board the same way other CLI commands already do (project config plus the standard `--board`/global flags) and reads the workflow content directly via `pkg/laneworkflow.Read` — no HTTP round-trip, consistent with how `taipir show` already operates directly against the filesystem/store rather than through `taipir server`. On success it prints the raw markdown content to stdout; when no workflow file exists for that board+lane it exits non-zero with a clear error message.

## Acceptance criteria

- [x] `taipir lane workflow <lane-name>` prints the workflow content for the default board when it exists
- [x] `taipir lane workflow <lane-name> --board <board>` does the same for a named board
- [x] Running it against a lane with no workflow file exits non-zero with a clear, actionable error message (not a stack trace or raw filesystem error)
- [x] Tests in `cmd/lane_test.go` cover success, missing-workflow, and `--board` targeting a named vs. default board, following the pattern of `cmd/show_test.go`/`cmd/user_test.go` (temp project directory, run via `Execute()`, assert on output)

## Blocked by

- lane-workflow-read-path — needs `pkg/laneworkflow.Read`
