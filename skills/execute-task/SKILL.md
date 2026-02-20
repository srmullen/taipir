---
name: execute-task
description: Instructs the agent in how to execute a taipir task and update its state as work progresses. Use it when a task is ready for development.
argument-hint: "[task-name]"
metadata:
    author: Sean Mullen
    version: 0.1.0
---

# Execute Task

You are about to execute a task tracked in this taipir project. Follow every step below in order. Never skip a step.

The argument to this skill is the task name (the `name` field from its frontmatter), e.g. `/execute-task server-scaffold`. If no argument was given you must pick the task yourself (see Step 1).

---

## Step 1 — Identify the task

**If a task name was provided as the argument**, skip to Step 2 using that name.

**If no task name was provided**, run:

```bash
taipir list --lane todo
```

If that returns nothing, also try:

```bash
taipir list --lane backlog
```

Pick the first task in the list (topmost row). That is the task you will execute. Note its name.

> If neither lane has any tasks, tell the user "No tasks found in 'todo' or 'backlog' lanes." and stop.

---

## Step 2 — Read the task

Run:

```bash
taipir show <task-name>
```

Then read the full task file:

```
tasks/<task-name>.md
```

Study the **Goals**, acceptance criteria, and any other content in the markdown body. You must understand exactly what needs to be built before touching any code.

Also check if the task lists child tasks or `depends-on` links. If any dependency task is not in the `done` lane, tell the user which tasks are blocking and stop.

---

## Step 3 — Move the task to in-progress

Edit `tasks/<task-name>.md` and change the `lane` field in the frontmatter to `in-progress`. Do **not** change any other frontmatter fields.

Then sync the change to the database:

```bash
taipir sync tasks/<task-name>.md
```

Confirm the lane changed by running `taipir show <task-name>`.

---

## Step 4 — Execute the task

Do the work described in the task file. Follow these principles:

- Make only changes that are described in the task. Do not scope-creep.
- Work in small, logical increments.
- Run tests after each meaningful change: `go test ./...`
- Fix any test failures before continuing.
- Run `go vet ./...` before declaring the work done.

If the task references child tasks (listed in a "Child Tasks" table or `depends-on` field), execute them in dependency order, updating each child task's lane as you go.

---

## Step 5 — Verify the work

Run the full test suite:

```bash
go test ./...
go vet ./...
```

All tests must pass. If they do not, fix the failures and re-run until clean.

---

## Step 6 — Move the task to done

Edit `tasks/<task-name>.md` and change the `lane` field to `done`. Also set `status: complete`.

Sync the change:

```bash
taipir sync tasks/<task-name>.md
```

Confirm with `taipir show <task-name>`.

---

## Step 7 — Append the execution report to the task file

Append a report section to the end of `tasks/<task-name>.md`. The report must follow this format exactly:

```markdown
---

## Execution Report

**Date:** <YYYY-MM-DD>

### Changes

- <file or component>: <what was done and why>
- ... (one bullet per meaningful change)

### Decisions & Trade-offs

- <any notable decision made during implementation>
- ... (omit this section if there were no notable decisions)

### Follow-up Tasks

- <task-name or description of suggested follow-up>
- ... (omit this section if there are no follow-ups)
```

After appending the report, sync the file so the database reflects the latest content:

```bash
taipir sync tasks/<task-name>.md
```

Then present the same report to the user in chat.
