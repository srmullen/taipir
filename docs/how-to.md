# How-To Guide

## Set Up a Taipir Project

Run `taipir init` in your project root:

```bash
taipir init
```

This writes a commented `taipir.toml`, creates the tasks directory, builds an empty index database, and adds the database's directory to `.gitignore`. It's safe to re-run — an already-initialized project is left untouched unless you pass `--force`. Override the defaults in one shot with `--tasks-dir`/`--db-path`:

```bash
taipir init --tasks-dir my-tasks --db-path data/index.db
```

### Manual setup

`taipir init` covers the common case, but you can also set up a project by hand.

1. Create a `taipir.toml` configuration file in your project root:

```toml
tasks_dir = "tasks"
db_path = ".taipir/index.db"
lanes = [
    "backlog",
    "todo",
    "in-progress",
    "review",
    "done",
    "cancelled",
]
```

All fields are optional. The values above are the defaults.

- **tasks_dir** -- directory containing task markdown files (relative to project root).
- **db_path** -- path to the SQLite index database (relative to project root).
- **lanes** -- ordered list of Kanban-style lanes. Order defines workflow progression.

2. Create the tasks directory:

```bash
mkdir tasks
```

3. Build the index:

```bash
taipir build
```

## Write a Task File

Each task is a Markdown file inside your tasks directory. It must start with YAML frontmatter between `---` delimiters.

### Required fields

| Field  | Description                               |
|--------|-------------------------------------------|
| `name` | Unique identifier, lowercase-kebab-case   |
| `lane` | Which lane the task belongs to            |

### Optional fields

| Field         | Description                                      |
|---------------|--------------------------------------------------|
| `description` | Short summary of the task                        |
| `status`      | Current status (free-form string)                |
| `tags`        | Comma-separated list of tags                     |
| `priority`    | Priority level                                   |
| `assigned-to` | Person or agent responsible                      |
| `created-at`  | Creation timestamp                               |
| `created-by`  | Who created the task                             |
| `due-date`    | Deadline                                         |
| `updated-at`  | Last update timestamp                            |
| `estimate`    | Effort estimate                                  |
| `parent`      | Name of a parent task (for hierarchy)            |
| `depends-on`  | Comma-separated names of tasks this depends on   |
| `related`     | Comma-separated names of related tasks           |

### Example

Create a file `tasks/setup-ci.md`:

```markdown
---
name: setup-ci
description: Configure CI pipeline for the project.
lane: todo
status: open
tags: infra, devops
priority: high
assigned-to: alice
created-at: 2026-02-16
created-by: bob
depends-on: setup-repo
---

# Setup CI

Set up GitHub Actions to run tests on every push.
```

## Build the Task Index

Parse all markdown files in the tasks directory, validate them, and write the SQLite database:

```bash
taipir build
```

Output on success:

```
Parsed 3 tasks from tasks
Built database at .taipir/index.db
```

If any task has validation errors (missing `name` or `lane`, broken links between tasks), the build will fail and the database will not be updated.

### Validate Without Writing the Database

Use the `--check` flag to validate task files without creating or updating the database:

```bash
taipir build --check
```

This is useful in CI or pre-commit hooks to catch errors early.

## Sync a Single Task

After editing a single task file, sync just that file to the database without rebuilding everything:

```bash
taipir sync tasks/setup-ci.md
```

The file is validated before syncing. If validation fails, the database is not modified.

## List Tasks

Show all tasks in the database as a table:

```bash
taipir list
```

Output:

```
NAME        LANE          STATUS  ASSIGNED  PRIORITY
setup-ci    todo          open    alice     high
setup-repo  in-progress   open    bob       medium
write-docs  backlog                         low
```

### Filter by Lane

```bash
taipir list --lane todo
```

### Filter by Status

```bash
taipir list --status open
```

### Filter by Assigned Person

```bash
taipir list --assigned alice
```

### Combine Filters

Filters can be combined:

```bash
taipir list --lane todo --status open --assigned alice
```

## Show Task Details

Display all fields for a single task by name:

```bash
taipir show setup-ci
```

Output:

```
Name:        setup-ci
Lane:        todo
Status:      open
Description: Configure CI pipeline for the project.
Tags:        infra, devops
Priority:    high
Assigned:    alice
Created:     2026-02-16
Created By:  bob
Depends On:  setup-repo
File:        tasks/setup-ci.md
```

## Override the Tasks Directory

All commands accept the `--tasks-dir` flag to override the configured tasks directory:

```bash
taipir build --tasks-dir path/to/other/tasks
taipir list --tasks-dir path/to/other/tasks
```

## Link Tasks Together

Tasks can reference each other by name using three relationship types in the frontmatter:

- **parent** -- the parent task in a hierarchy (single value).
- **depends-on** -- tasks that must be completed before this one (comma-separated).
- **related** -- tasks that are related but not dependent (comma-separated).

```yaml
---
name: implement-auth
lane: todo
parent: security-epic
depends-on: setup-db, design-schema
related: write-docs
---
```

Links are validated during `taipir build`. If a referenced task name doesn't exist in the tasks directory, the build will report an error.

## Boards

A project with no `[boards]` table behaves exactly as described above -- the top-level `tasks_dir`/`lanes` act as a single implicit **default board**. Boards let a shared tasks repo hold multiple projects, each with its own subdirectory and its own lane list, while task names, links (`parent`/`depends-on`/`related`), and `taipir build`/`list`/`show` continue to work across all of them.

### Declare a board

Add a `[boards.<name>]` table to `taipir.toml`:

```toml
tasks_dir = "tasks"
lanes = ["backlog", "todo", "in-progress", "review", "done", "cancelled"]

[boards.proja]
dir = "proja"
lanes = ["triage", "in-progress", "shipped"]
prefix = "PROJA"

[boards.projb]
lanes = ["backlog", "doing", "done"]
```

Each board table supports:

| Field    | Required | Default                          | Description                                                                 |
|----------|----------|-----------------------------------|-------------------------------------------------------------------------------|
| `dir`    | no       | the board's name (`proja`, `projb`) | Directory holding this board's task files. Relative paths resolve against `tasks_dir`; an absolute path lets a board's tasks live outside the tasks repo entirely. |
| `lanes`  | **yes**  | none -- no fallback to the top-level `lanes` | Ordered lane list for this board. Independent of the top-level list and every other board's list. |
| `prefix` | no       | the board's directory name       | Short code used only to suggest new task names (`<prefix>-<n>`); never enforced. |

`lanes` has no default -- omitting it is a config error caught at load time. Everything else is optional.

For the config above, `proja`'s tasks live in `tasks/proja/` (explicit `dir`) and `projb`'s live in `tasks/projb/` (defaulted from the board name). A task file placed directly in `tasks/` (not inside any board's `dir`) stays part of the default board -- introducing a named board never stranded existing top-level tasks.

### Create a task in a board

There's no `taipir board add` scaffolding command -- a board is just the `[boards.<name>]` entry in `taipir.toml` plus its directory. You don't need to create that directory by hand first: `taipir create --board` creates it automatically if it doesn't exist yet.

```bash
taipir create --board proja --lane triage --description "First proja task"
```

Because `proja` has a `prefix`, the name is suggested automatically (`PROJA-1`, `PROJA-2`, ...) by scanning the board's existing task files for the highest `<prefix>-<n>` and incrementing -- no separate counter file to drift out of sync. Pass `--name` to override the suggestion:

```bash
taipir create --board proja --name my-custom-name --lane triage
```

`--board` also selects which lane list is validated against, so `--lane triage` above is checked against `proja`'s lanes, not the top-level ones. Creating a task in the default board (no `--board` flag) is unchanged -- no name is suggested.

### List and show across boards

`taipir build` discovers every configured board's directory alongside the default board, tags each task with its board, and enforces that task names stay globally unique (a name collision across two boards is a hard build error naming both files).

```bash
taipir list                  # every board, combined, with a BOARD column
taipir list --board proja    # only proja's tasks
taipir show proja-1 --board proja   # errors if proja-1 isn't in board proja
```

The HTTP API mirrors this: `GET /api/tasks?board=proja` filters the same way, and each task in an API response carries a `"board"` field naming its board (omitted for tasks in the default board).

### Cross-board links

Task names are unique across the whole tasks repo, not just within a board, so `parent`/`depends-on`/`related` reference other tasks by their plain name regardless of which board they live in -- no `board/name` qualifier needed:

```yaml
---
name: proja-2
lane: in-progress
depends-on: projb-1
---
```

`taipir build` validates cross-board links exactly like same-board ones (missing-reference warnings, circular-dependency errors).
