# How-To Guide

## Set Up a Taipir Project

Run `taipir init` in your project root:

```bash
taipir init
```

This creates:

```
taipir.toml               # where each kind of entity lives
tasks/main-1.md           # a seed task: "Define this project's lanes and write their workflows"
boards/main/todo.md       # one board, "main", with one lane, "todo"
users/                    # empty
.taipir/skill/SKILL.md    # the Execution skill, for agents
.taipir/index.db          # the SQLite index (added to .gitignore)
```

The `todo` lane's workflow explains how lanes are defined and how to add the ones your project needs. Read it with:

```bash
taipir lane workflow todo --board main
```

`init` is safe to re-run — an already-initialized project is left untouched unless you pass `--force`. Name the board with `--board`, and override the locations with `--tasks-dir`/`--boards-dir`/`--users-dir`/`--db-path`:

```bash
taipir init --board web --tasks-dir my-tasks --boards-dir my-boards --db-path data/index.db
```

`--force` rewrites `taipir.toml` but never moves or deletes anything. If the new layout stops referring to a tasks, boards or users directory that the old one used, `init` prints a warning naming it; move its files yourself if you still want them in the project.

To keep the three entity directories together, nest them under one directory with `--base-dir`:

```bash
taipir init --base-dir taipir    # taipir/tasks, taipir/boards, taipir/users
```

This only changes the defaults written to `tasks_dir`, `boards_dir` and `users_dir`; there is no base directory setting in `taipir.toml`. An explicit `--tasks-dir`, `--boards-dir` or `--users-dir` is used exactly as given, not nested. `taipir.toml`, `.gitignore` and `.taipir/` stay at the project root.

To create the project somewhere other than the current directory, pass `--root`:

```bash
taipir init --root path/to/project
```

For `init`, `--root` is the exact project root: the directory is created if it does not exist, and a `taipir.toml` in a parent directory is ignored. Relative paths in the other flags are relative to it, not to the current directory.

### Manual setup

`taipir init` covers the common case, but a project is only files, so you can also set one up by hand.

1. Create a `taipir.toml` configuration file in your project root:

```toml
tasks_dir = "tasks"
boards_dir = "boards"
users_dir = "users"
db_path = ".taipir/index.db"
```

All fields are optional. The values above are the defaults.

- **title** -- optional project name, shown in the web UI's browser tab.
- **tasks_dir** -- directory containing task markdown files (relative to project root).
- **boards_dir** -- directory containing boards (relative to project root). See [Boards and Lanes](#boards-and-lanes).
- **users_dir** -- directory containing users (relative to project root).
- **db_path** -- path to the SQLite index database (relative to project root).

Boards and lanes are never listed in `taipir.toml`.

2. Create the tasks directory, and a board with at least one lane:

```bash
mkdir tasks
mkdir -p boards/main
touch boards/main/todo.md
```

A project with no boards at all is also valid: taipir then works as a plain task list.

3. Build the index:

```bash
taipir build
```

## Boards and Lanes

Boards and lanes are defined by the filesystem, not by configuration.

```
boards/                       # boards_dir
  main/                       # a board named "main"
    board.md                  # optional: the board's prefix and description
    backlog.md                # a lane named "backlog"
    todo.md
    review/
      lane.md                 # a lane named "review", in its directory form
      checklist.md            # anything else in a lane directory is ignored by taipir
    done.md
  support/                    # a second board, with its own lanes
    inbox.md
    done.md
```

### Add a board

Make a directory in `boards_dir`. The directory's name is the board's name, and every subdirectory of `boards_dir` is a board.

```bash
mkdir boards/support
```

A board may have a `board.md`:

```markdown
---
prefix: SUP
description: Customer support requests.
---

Free text about the board.
```

- **prefix** -- the short string used to suggest names for new tasks on this board (`SUP-1`, `SUP-2`, ...). Defaults to the directory name. It is a suggestion only; task names are never checked against it.
- **description** -- shown wherever boards are listed.

The file is optional, and it is never read as a lane.

### Add a lane

Add a **Lane file** to the board's directory. A lane exists if and only if its Lane file exists, in one of two forms:

- `boards/<board>/<lane>.md` -- a single file, enough for most lanes.
- `boards/<board>/<lane>/lane.md` -- a directory of its own, for a lane that keeps scripts or other files beside its definition. A subdirectory with no `lane.md` is not a lane. If both forms exist for one lane name, the directory form is used.

An empty file is enough:

```bash
touch boards/support/inbox.md
```

`board` is the one name a lane cannot have, because `board.md` is the board's own file. Each board's lanes are its own: two boards can both have a `review` lane with different settings and workflows.

### Lane settings and the Lane workflow

A Lane file's optional YAML frontmatter configures the lane, and everything after it is the **Lane workflow** -- prose describing how the lane is meant to be used:

```markdown
---
order: 4
completed: true
---

Finished work. Nothing more to do here.
```

- **order** -- the column's position on the board, lowest first. Lanes without an `order` come after those with one, sorted by name; lanes with equal `order` are sorted by name. It only positions the column.
- **completed** -- `true` on a lane that means "finished". This is how taipir knows a task in that lane is complete (see `taipir execute` in [how-to-local-executor.md](how-to-local-executor.md)). Defaults to `false`.

A file with no frontmatter is valid; the whole file is then the workflow.

Print a lane's workflow -- without its frontmatter -- with:

```bash
taipir lane workflow done --board support
```

`--board` is required. A lane that exists but has an empty workflow prints nothing; a lane that does not exist is an error (`no lane "nope" on board "support"`).

### Changes take effect immediately

Boards and lanes are read from disk whenever they are needed. Adding a board directory, adding or deleting a Lane file, or editing a lane's `order`, `completed` or workflow shows up on the next command or the next request to a running `taipir server` -- no restart and no `taipir build`.

Taipir never edits these files. Boards, lanes and workflows are created and changed by hand (or by your own scripts), not through the CLI, API or web UI.

## Write a Task File

Each task is a Markdown file directly inside your tasks directory (subdirectories are not scanned). It must start with YAML frontmatter between `---` delimiters.

### Required fields

| Field  | Description                                               |
|--------|-----------------------------------------------------------|
| `name` | Unique identifier across the project, lowercase-kebab-case |

### Optional fields

| Field         | Description                                      |
|---------------|--------------------------------------------------|
| `board`       | The board the task is on                         |
| `lane`        | The lane (column) the task is in                 |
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

### Board and lane are optional and never validated

A task appears in a board's column when its `board` and `lane` name a board and a Lane file that exist. Every other combination is still a valid task:

- **No board and no lane** -- a task on no column. This is a normal way to hold backlog or finished work without making lanes for it.
- **A board but no lane**, or **a lane but no board** -- accepted as written.
- **A board or lane that does not exist** -- accepted as written, with no error or warning from `build`, `sync`, `create` or the HTTP API. If a Lane file is deleted, tasks keep their `lane` value, and restoring the file restores their place.

Because nothing is validated, a misspelt `lane: tood` is not reported. Find such tasks with the [unassigned filter](#find-tasks-that-are-on-no-column).

Changing a task's board is an edit to `board:` -- the file does not move, and `lane:` is left as it is.

### Example

Create a file `tasks/setup-ci.md`:

```markdown
---
name: setup-ci
description: Configure CI pipeline for the project.
board: main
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

### Create a task from the command line

```bash
taipir create --board main --lane todo --description "First task"
```

With `--board`, a name is suggested from the board's prefix (`main-1`, `main-2`, ...) by scanning the tasks directory for the highest `<prefix>-<n>`. Pass `--name` to choose your own:

```bash
taipir create --name setup-ci --board main --lane todo
```

Without `--board` there is no prefix to suggest from, so `--name` is required:

```bash
taipir create --name loose-idea --description "Not on any board yet"
```

`--board` and `--lane` are recorded exactly as given and not checked. `--interactive` / `-i` prompts for the fields not given as flags; board and lane can be skipped there too.

## Build the Task Index

Parse all markdown files in the tasks directory, validate them, and write the SQLite database:

```bash
taipir build
```

Output on success:

```
Parsed 3 tasks from /path/to/project/tasks
Parsed 0 users from /path/to/project/users
Built database at /path/to/project/.taipir/index.db
```

The build fails, and the database is not updated, if a task has no `name`, two tasks share a name, or `depends-on` links form a cycle. A link to a task that does not exist, or an `assigned-to` that matches no user, is a warning. Board and lane values are never checked.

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

Show every task in the database as a table, whether or not it is on a board:

```bash
taipir list
```

Output:

```
NAME        LANE         BOARD  STATUS  ASSIGNED  PRIORITY
loose-idea
setup-ci    todo         main   open    alice     high
setup-repo  in-progress  main   open    bob       medium
```

### Filter by Board or Lane

```bash
taipir list --board main
taipir list --lane todo
```

### Find Tasks That Are on No Column

```bash
taipir list --unassigned
```

This lists every task with no board, no lane, or a board or lane that does not exist -- so it finds deliberate board-less tasks, orphans left behind by a deleted Lane file, and typos alike.

### Filter by Status, Assignee, Tag, Priority or Parent

```bash
taipir list --status open
taipir list --assigned alice
taipir list --tags infra
taipir list --priority high
taipir list --parent security-epic
```

### Combine Filters

Filters can be combined:

```bash
taipir list --board main --lane todo --status open --assigned alice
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
Board:       main
Status:      open
Description: Configure CI pipeline for the project.
Tags:        infra, devops
Priority:    high
Assigned:    alice
Created:     2026-02-16
Created By:  bob
Depends On:  setup-repo
File:        /path/to/project/tasks/setup-ci.md
```

`Board:` is printed only when the task names one. `taipir show setup-ci --board main` additionally fails if the task is not on that board.

## Override the Directories

All commands accept `--tasks-dir`, `--boards-dir`, `--users-dir` and `--db-path` to override the configured locations, and `--root` to say where to start looking for `taipir.toml` (for `init`, it is [the directory to create the project in](#set-up-a-taipir-project)):

```bash
taipir build --tasks-dir path/to/other/tasks
taipir list --boards-dir path/to/other/boards --unassigned
```

## Link Tasks Together

Tasks can reference each other by name using three relationship types in the frontmatter:

- **parent** -- the parent task in a hierarchy (single value).
- **depends-on** -- tasks that must be completed before this one (comma-separated).
- **related** -- tasks that are related but not dependent (comma-separated).

```yaml
---
name: implement-auth
board: main
lane: todo
parent: security-epic
depends-on: setup-db, design-schema
related: write-docs
---
```

Links are validated during `taipir build`. A referenced task name that doesn't exist is reported as a warning; a `depends-on` cycle is an error.

Task names are unique across the whole project, so a link names a task the same way whichever board it is on -- there is no `board/name` qualifier.

## Use the HTTP API and Web UI

```bash
taipir server            # http://localhost:8080, --port to change
```

The server rebuilds the index from the task and user files when it starts, the same as `taipir build`, so task files changed by a `git pull` or in another worktree are picked up by restarting it. If `taipir build` would fail on the project, the server reports the same errors and doesn't start.

- `GET /api/boards` -- every board with its `name`, `prefix`, `description` and its lanes in display order, each with `name`, `order` and `completed`.
- `GET /api/tasks` -- every task. Narrow with `?board=`, `?lane=`, `?status=`, `?assigned=`, `?tags=`, `?priority=`, `?parent=`, or `?unassigned=true` for tasks on no column.
- `POST /api/tasks`, `PUT /api/tasks/{name}`, `PATCH /api/tasks/{name}` -- `board` and `lane` are ordinary optional fields, stored as given. `PATCH` with `"board": ""` or `"lane": ""` clears one.
- `GET /api/lanes/{lane}/workflow?board=<board>` -- the Lane workflow as `content`. `board` is required. A lane that does not exist is a 404; one with an empty workflow is a 200 with empty `content`.

In the web UI, `/b/<board>` is a board with one column per lane, in lane order, and `/b/<board>/list` is that board's tasks as a table. `/list` is the **All tasks** list -- every task, on a board or not -- and has an unassigned filter. The task page lets you change or clear a task's board and lane.

## Migrate a Project That Declares Lanes in `taipir.toml`

Earlier versions of taipir declared lanes (`lanes = [...]`) and boards (`[boards.<name>]`) in `taipir.toml`, kept each board's tasks in its own directory, and kept lane workflows in `workflows/<lane>.md`. Taipir no longer reads that layout. Every command on such a project stops with:

```
taipir.toml defines "lanes", but boards and lanes are now defined by the files in boards_dir; run 'taipir migrate' to convert this project
```

Commit or back up the project, then run:

```bash
taipir migrate --default-board main
```

`--default-board` names the board that receives the old unnamed board -- the top-level `lanes` and the tasks that sat directly in `tasks_dir`. It is required whenever that board had lanes or tasks; taipir does not pick a name for you. `migrate` then:

- creates a directory under `boards_dir` for that board and for each `[boards.<name>]`;
- writes one Lane file per old lane, with `order` preserving the old list order, and the lane's `workflows/<lane>.md` (if it had one) as the body. Lanes with no workflow doc get a Lane file with no body. Lanes that were `hidden` become ordinary lanes;
- writes `completed: true` into every lane the old `taipir execute` treated as done: lanes named `done`, `complete`, `finished` or `shipped` in the top-level `lanes` list or, if it had none of those, its second-to-last lane;
- moves every task into the flat `tasks_dir` and sets its `board:`. No task's `lane` changes;
- writes a board's old prefix into its `board.md` when it differs from the board's name;
- removes `lanes` and `[boards]` from `taipir.toml`, adds `boards_dir` (a `boards` directory beside `tasks_dir`, unless you pass `--boards-dir` or the file already sets it), and rebuilds the index.

Everything is checked before anything is written. `.md` files in a subdirectory of `tasks_dir` that was not a declared board are left where they are, are not indexed, and are listed in a note. Running `migrate` on a project that is already in the new layout does nothing and reports `nothing to migrate`.
