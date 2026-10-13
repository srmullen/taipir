---
name: plan-task
description: >
  Breaks a taipir task down into concrete, implementable subtasks. Use this skill
  whenever you're looking at a high-level task that's too broad for a single
  implementation session and needs to be decomposed. Trigger it when a user says
  things like "plan out this task", "break this task into subtasks", "how should
  we implement X?", or when a task's body describes goals but has no child tasks.
  This skill creates the subtask .md files, links them to the parent, and syncs
  everything to the database — leaving the board ready for execution.
argument-hint: "[task-name]"
metadata:
  author: Sean Mullen
  version: 0.2.0
---

# Plan Task

Given a taipir task, this skill analyzes it and breaks it into concrete subtasks
that a junior engineer or AI agent can pick up and execute independently.

The argument is the task name (the `name` field from its frontmatter), e.g.
`/plan-task my-feature`. If no argument is given, follow Step 1 to identify
the task.

---

## Step 0 — Discover project configuration

Before doing anything else, determine the project's tasks directory, the board
you are planning on and that board's lanes, so nothing is hardcoded. Boards and
lanes are files, not configuration.

Run `taipir config` and read `tasks_dir` and `boards_dir` from the output.

- `$TASKS_DIR` is `tasks_dir`.
- `$BOARD` is the board the work is on. If a task name was given, it is that
  task's board (`taipir show <task-name>` prints `Board:`). Otherwise it is the
  only subdirectory of `boards_dir`; if there are several, ask the user which
  board to plan on.
- `$LANES` is `$BOARD`'s lanes, in order. Each lane is a Lane file in
  `<boards_dir>/$BOARD/` — either `<lane>.md` or `<lane>/lane.md` (`board.md` is
  not a lane). Order them by the `order` value in each file's frontmatter, lowest
  first; lanes without one come last, by name. A running `taipir server` returns
  the same ordered list from `GET /api/boards`.

Keep these values for the rest of the steps. Each lane's own instructions are
its workflow: `taipir lane workflow <lane> --board $BOARD`.

The **first lane** in `$LANES` is the intake lane (where new unplanned work lands).
The **second lane** is typically where ready-to-start work lives — use it as the
`lane` value for new subtasks.

---

## Step 1 — Identify the task

**If a task name was provided**, skip to Step 2 using that name.

**If no task name was provided**, list tasks in the first configured lane:

```bash
taipir list --board $BOARD --lane <first lane from $LANES>
```

Pick the first task that does not already have a "Child Tasks" section in its body.
If that lane is empty or all tasks already have children, try the next lane, then
tell the user what you found and ask which task to plan.

---

## Step 2 — Read and understand the task

Run:

```bash
taipir show <task-name>
```

Then read the full task file at `$TASKS_DIR/<task-name>.md`.

Before planning, understand:
- What is the **end state**? What does "done" look like?
- What are the **technical dependencies** that must exist before other parts can
  be built?
- What pieces can be **built in parallel** vs. what has a strict order?
- What can be **tested in isolation** vs. what needs the whole system?

If the task is already small enough for a single focused session, tell the user it
doesn't need decomposition and stop.

---

## Step 3 — Design the subtasks

Think through the decomposition before writing anything. Good subtasks share these
qualities:

**Scoped**: Each subtask is completable in one focused session. If a subtask
description reads like "build the entire X system", it's too big.

**Self-contained**: An agent or junior engineer should be able to read one subtask
file and know exactly what to build, without needing to read all siblings.

**Orderable**: Dependencies between subtasks are expressed via `depends-on` fields.
A subtask that only reads data can be written without knowing what writes it, but
a subtask that writes to a store needs the store interface to exist first.

**Testable**: Each subtask has clear acceptance criteria — concrete, yes/no checks
that work for the project's tech stack (not hardcoded to any specific language or
toolchain).

**Named consistently**: Use `<parent-name>-<short-descriptor>` in lowercase kebab
case (e.g. parent `auth` → children `auth-model`, `auth-routes`, `auth-tests`).

### Subtask count guideline

| Parent task complexity | Typical subtask count |
|------------------------|----------------------|
| Small feature          | 2–4                  |
| Medium feature         | 4–7                  |
| Large feature / epic   | 6–12                 |

Avoid creating more than ~12 subtasks. If you're trending higher, consider whether
some subtasks should themselves become parent tasks.

---

## Step 4 — Write the subtask files

For each subtask, create `$TASKS_DIR/<subtask-name>.md`.

### Required frontmatter

```yaml
---
name: <subtask-name>
description: <one-line summary of what this subtask builds>
board: $BOARD
lane: <second lane from $LANES>
tags: <inherit relevant tags from parent, plus any new ones>
created-at: <today's date YYYY-MM-DD>
created-by: Claude
parent: <parent-task-name>
depends-on: <comma-separated names of subtasks that must finish first, if any>
---
```

Omit `depends-on` entirely if the subtask has no dependencies.

### Body structure

```markdown
# Goals

- <bullet for each concrete thing to build or change>

# Implementation

<Specific guidance: which files to touch, which functions/types/interfaces to
add or modify, what the expected shape looks like. Include code snippets in the
project's language where useful. Be precise enough that someone can start
immediately without guessing.>

# Acceptance Criteria

- <Each criterion is a concrete, yes/no verifiable check>
- <Use the project's own build and test commands — don't assume any specific
  toolchain>
```

---

## Step 5 — Sync subtasks to the database

After creating each file, sync it:

```bash
taipir sync $TASKS_DIR/<subtask-name>.md
```

Do this for every subtask file.

---

## Step 6 — Update the parent task

Append a "Child Tasks" table to the body of `$TASKS_DIR/<parent-task-name>.md`:

```markdown
# Child Tasks

| Task name              | Description                                        |
|------------------------|----------------------------------------------------|
| `<subtask-name-1>`     | <one-line description>                             |
| `<subtask-name-2>`     | <one-line description>                             |
```

List subtasks in suggested execution order: independent tasks first, then their
dependents.

Sync the parent:

```bash
taipir sync $TASKS_DIR/<parent-task-name>.md
```

---

## Step 7 — Present a summary

Show the user:

1. A list of all created subtasks with their names and one-line descriptions
2. A dependency graph (text format is fine) showing which tasks depend on which
3. A suggested execution order — which task to pick up first

Example format:

```
Created 4 subtasks for `auth`:

  auth-model      User model and password hashing
  auth-routes     Login/logout HTTP routes          (needs: auth-model)
  auth-middleware Request authentication middleware (needs: auth-routes)
  auth-tests      Integration tests for auth flow   (needs: auth-middleware)

Suggested start: auth-model (no dependencies)
```

---

## Principles to keep in mind

- **Markdown is the source of truth.** Write the files well; the database is just
  an index.
- **Don't over-specify.** Leave room for the implementer to make sensible local
  decisions. Specify the interface and the contract, not every line of code.
- **Don't under-specify.** Vague acceptance criteria ("it works") are useless.
  Concrete criteria ("returns 404 when not found", "all existing tests still pass")
  make handoff clean.
- **Err toward smaller subtasks.** It's better to have one extra task than to have
  an agent get halfway through a huge task and produce something broken.
- **Stay config-aware.** Always derive paths and lane names from the discovered
  config — never hardcode `tasks/`, `backlog`, or `todo`.
