---
name: taipir-execution
description: Fetches and follows a taipir task's current lane workflow before acting on it. Use this before starting or continuing work on any task tracked in a taipir project.
---

# Taipir Execution Skill

This project tracks work as taipir tasks, organized into lanes. A lane can
carry a workflow doc describing how it's meant to be used. Before acting on
any taipir task, follow the steps below.

## Step 1 — Determine the task's board and lane

Find the task's current lane, and its board if the project uses named
boards (most don't). Use whichever access you have:

- CLI: `taipir show <task-name>` — prints `Lane:` and, if set, `Board:`.
- HTTP: `GET /api/tasks/{name}` on a running `taipir server` — the response
  includes `lane` and `board` fields.

## Step 2 — Fetch that lane's workflow

Ask taipir whether the task's lane has an attached workflow doc, using
whichever access you have:

- CLI: `taipir lane workflow <lane-name>`, adding `--board <board>` if the
  task belongs to a named board.
- HTTP: `GET /api/lanes/{name}/workflow?board=<board>`, omitting the
  `board` query param for the default board.

## Step 3 — Follow it, or proceed normally

- If a workflow doc exists (the CLI prints content, or the HTTP request
  returns 200), read it in full and follow it as part of how you act on the
  task. It may describe entry/exit conditions for the lane, what particular
  tags mean while a task sits there, or hand-off rules for moving the task
  onward.
- If no workflow doc exists (the CLI reports none found, or the HTTP
  request returns 404), there is no lane-specific process to follow.
  Proceed with the task normally.

Repeat this check whenever a task you're acting on moves into a new lane
during your session — a workflow doc is scoped to a specific lane, not to
the task as a whole.
