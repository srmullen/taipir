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
