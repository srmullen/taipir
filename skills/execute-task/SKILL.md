---
name: execute-task
description: Instructs the agent in how to execute a taipir task and update its state as work progresses. Use it when a task is ready for development.
argument-hint: "[task-name]"
metadata:
    author: Sean Mullen
    version: 0.3.0
---

# Execute Task

You are about to execute a task tracked in this taipir project. Follow every step below in order. Never skip a step.

The argument to this skill is the task name (the `name` field from its frontmatter), e.g. `/execute-task server-scaffold`. If no argument was given you must pick the task yourself (see Step 1).

---

## Step 0 — Discover project configuration

Determine `$TASKS_DIR`, `$LANES`, `$IN_PROGRESS_LANE`, and `$DONE_LANE` before doing anything else.

**If `taipir config` is available** (run `taipir config --help` to check), run it and read `tasks_dir` and `lanes` from the output.

**Otherwise**, read `.taipir.toml` if it exists:

```bash
cat .taipir.toml 2>/dev/null || echo "(no config file)"
```

Extract `tasks_dir` and `lanes`. If the file is absent or a field is missing, use defaults:
- `$TASKS_DIR` → `tasks`
- `$LANES` → `["backlog", "todo", "in-progress", "review", "done", "cancelled"]`

From `$LANES`, determine:
- **`$IN_PROGRESS_LANE`**: the lane that means "work has started". Look for a lane whose name contains `progress`, `doing`, `active`, or `started`. If none match, use the lane at index 2 (third lane).
- **`$DONE_LANE`**: the lane that means "work is complete". Look for a lane whose name contains `done`, `complete`, `finished`, or `shipped`. If none match, use the last lane.
- **Intake lanes**: the first two lanes in `$LANES` — used in Step 1 to find unstarted work.

---

## Step 1 — Identify the task

**If a task name was provided as the argument**, skip to Step 2 using that name.

**If no task name was provided**, list tasks from the intake lanes. Try the second lane first (typically where ready-to-start tasks live), then the first:

```bash
taipir list --lane <second lane from $LANES>
```

If that returns nothing:

```bash
taipir list --lane <first lane from $LANES>
```

Pick the first task in the list (topmost row). That is the task you will execute. Note its name.

If neither lane has any tasks, tell the user which lanes were checked and stop.

---

## Step 2 — Read the task

Run:

```bash
taipir show <task-name>
```

Then read the full task file:

```
$TASKS_DIR/<task-name>.md
```

Study the **Goals**, acceptance criteria, and any other content in the markdown body. You must understand exactly what needs to be built before touching any code.

Also check if the task lists child tasks or `depends-on` links. If any dependency task is not in `$DONE_LANE`, tell the user which tasks are blocking and stop.

---

## Step 3 — Move the task to in-progress

Edit `$TASKS_DIR/<task-name>.md` and change the `lane` field in the frontmatter to `$IN_PROGRESS_LANE`. Do **not** change any other frontmatter fields.

Then sync the change to the database:

```bash
taipir sync $TASKS_DIR/<task-name>.md
```

Confirm the lane changed by running `taipir show <task-name>`.

---

## Step 4 — Execute the task

Do the work described in the task file. Follow these principles:

- Make only changes that are described in the task. Do not scope-creep.
- Work in small, logical increments.
- Run the project's test suite after each meaningful change and fix any failures before continuing.
- If the task's acceptance criteria specify particular build or test commands, use those. Otherwise use whatever is appropriate for the project's language and toolchain.

If the task references child tasks (listed in a "Child Tasks" table or `depends-on` field), execute them in dependency order, updating each child task's lane as you go.

---

## Step 5 — Verify the work

Run the project's full build and test suite. All checks must pass. If the task's acceptance criteria list specific commands, run those. Fix any failures and re-run until clean before proceeding.

---

## Step 6 — Move the task to done

Edit `$TASKS_DIR/<task-name>.md` and change the `lane` field to `$DONE_LANE`. Also set `status: complete`.

Sync the change:

```bash
taipir sync $TASKS_DIR/<task-name>.md
```

Confirm with `taipir show <task-name>`.

---

## Step 7 — Append the execution report to the task file

Append a report section to the end of `$TASKS_DIR/<task-name>.md`. The report must follow this format exactly:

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
taipir sync $TASKS_DIR/<task-name>.md
```

Then present the same report to the user in chat.

---

## Step 8 — Create follow-up tasks

If the execution report contains a **Follow-up Tasks** section with one or more items, create a taipir task file for each one.

For each follow-up item:

1. Derive a task name: lowercase-kebab-case, concise (e.g. `list-multi-tag-filter`). Prefix with the completed task's name if the follow-up is tightly scoped to it (e.g. `cli-list-by-arbitrary-flag-multi-tag`).
2. Create `$TASKS_DIR/<follow-up-name>.md` with this frontmatter and body:

```markdown
---
name: <follow-up-name>
description: <the follow-up item text, as a one-line summary>
lane: <first lane from $LANES>
tags: <inherit relevant tags from the completed task>
created-at: <today's date YYYY-MM-DD>
created-by: Claude
parent: <completed task name>
---

# Goals

- <restate the follow-up item as a concrete goal>
```

3. Sync each new file to the database:

```bash
taipir sync $TASKS_DIR/<follow-up-name>.md
```

4. After creating all follow-up tasks, tell the user which tasks were created and their names.
