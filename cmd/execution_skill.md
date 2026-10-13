---
name: taipir-execution
description: Fetches and follows a taipir task's current lane workflow before acting on it. Use this before starting or continuing work on any task tracked in a taipir project.
---

# Taipir Execution Skill

This project tracks work as taipir tasks. A task can sit in a lane of a
board, and every lane has a workflow: the instructions for how that lane is
meant to be used. Before acting on any taipir task, follow the steps below.

## Step 1 — Determine the task's board and lane

A lane belongs to a board, so you need both. Use whichever access you have:

- CLI: `taipir show <task-name>` — prints `Lane:` and, if set, `Board:`.
- HTTP: `GET /api/tasks/{name}` on a running `taipir server` — the response
  includes `lane` and `board` fields.

Both are optional on a task. If either is empty, the task is not on a lane
and there is no workflow to fetch: skip to "proceed normally" in Step 3.

## Step 2 — Fetch that lane's workflow

Ask taipir for the workflow of the task's lane on the task's board, using
whichever access you have. The board is required:

- CLI: `taipir lane workflow <lane> --board <board>` — prints the workflow.
- HTTP: `GET /api/lanes/{lane}/workflow?board=<board>` — the workflow is the
  response's `content` field.

## Step 3 — Follow it, or proceed normally

- If the workflow has content, read it in full and follow it as part of how
  you act on the task. It may describe entry/exit conditions for the lane,
  what particular tags mean while a task sits there, or hand-off rules for
  moving the task onward.
- If the workflow is empty (the CLI prints nothing, or the HTTP request
  returns 200 with empty `content`), the lane exists but nobody has written
  its instructions. Proceed with the task normally.
- If the lane does not exist on that board (the CLI reports `no lane`, or
  the HTTP request returns 404), the task's `board` or `lane` matches
  nothing — taipir never validates either. There is no lane-specific
  process to follow. Proceed with the task normally.

Repeat this check whenever a task you're acting on moves into a new lane or
onto a new board during your session — a workflow belongs to one lane of
one board, not to the task as a whole.
