taipir
======

Taipir is a task manager for agents and humans.

Tasks are markdown files. A sqlite database can be built from the md files so the status can be queried without needing to read through md files.

Markdown tasks can be commited to git.

Tasks can be linked together.
Tasks can sit in the lanes (columns) of a board. Boards and lanes are files too.

## How a project is laid out

Every entity is a file or a directory. `taipir.toml` only says where they live:

```toml
title      = "My Project"        # optional
tasks_dir  = "tasks"
boards_dir = "boards"
users_dir  = "users"
db_path    = ".taipir/index.db"
```

```
tasks/<task>.md                 # a task; optional board: and lane: in its frontmatter
boards/<board>/                 # a board: every subdirectory of boards_dir is one
boards/<board>/board.md         # optional: the board's prefix and description
boards/<board>/<lane>.md        # a Lane file: the lane exists because this file does
boards/<board>/<lane>/lane.md   # the same, as a directory with room for scripts and other files
users/<name>/user.md            # a user (human or agent)
```

- **Add a board** by making a directory in `boards_dir`. **Add a lane** by adding a Lane file to a board's directory. There is no list of boards or lanes anywhere else, and a running `taipir server` picks the change up on the next request.
- A **Lane file**'s optional frontmatter sets `order` (the column's position; lanes without it come last, by name) and `completed` (`true` on a lane that means "finished"; default `false`). Its body is the **Lane workflow**: how the lane is meant to be used. An empty file is still a lane. Read a workflow with `taipir lane workflow <lane> --board <board>`.
- A task's `board:` and `lane:` are both **optional and never validated**. A task with neither is fine — a way to keep backlog or finished work off the board — and a value that matches nothing is accepted as written. `taipir list` shows every task; `taipir list --unassigned` shows the ones on no column: no board, no lane, or a board or lane that does not exist. The web UI's list view has the same "All tasks" scope and unassigned filter.

`taipir init` scaffolds all of this: the config, the three directories, one board (`--board`, default `main`) with a starter `todo` lane whose workflow explains how to add your own, and a first task asking you to do that. `--base-dir <path>` nests the three directories under one. [`examples/`](examples) is a small project in this layout, and [docs/how-to.md](docs/how-to.md) walks through the commands.

### Upgrading a project that declares lanes in `taipir.toml`

Older projects listed `lanes` (and `[boards.<name>]` tables) in `taipir.toml`. Taipir now refuses such a file and tells you to run:

```sh
taipir migrate --default-board <name>
```

`migrate` turns each old board into a directory under `boards_dir` and each lane into a Lane file in the same order, moves `workflows/<lane>.md` docs into the Lane files, marks the lanes the old `taipir execute` treated as done `completed: true`, moves every task into the flat `tasks_dir` with `board:` set, rewrites `taipir.toml` and rebuilds the index. No task's lane changes. `--default-board` names the board that receives the tasks that sat directly in `tasks_dir`; taipir will not invent that name. Commit first: it edits and moves files in place.

## Installation

### Linux / macOS (one-liner)

```sh
curl -fsSL https://raw.githubusercontent.com/srmullen/taipir/main/install.sh | sh
```

The script detects your OS and CPU architecture, downloads the correct binary from
the [latest GitHub Release](https://github.com/srmullen/taipir/releases/latest),
and installs it to `/usr/local/bin/taipir`. It requires only `curl`, `tar`, and
standard POSIX tools.

### Windows

Download the latest `.zip` from the
[Releases page](https://github.com/srmullen/taipir/releases), extract it, and
add `taipir.exe` to your `PATH`.

### Build from source

Requires Go 1.23+ and Node.js (to build the embedded web UI).

```sh
git clone https://github.com/srmullen/taipir.git
cd taipir
make build
```

This produces `bin/taipir`. See [CONTRIBUTING.md](CONTRIBUTING.md) for details
on why the web UI must be built before the Go binary.

## TODO

- The ./taipir.toml config file should be able to list typically used statuses and tags.
- Should probably have different skills depending on the type of work to be done, (ex backend dev, planning, qa) rather than just execute task. Execute task could do the delegation.
- Alerting/notifications for when tasks move or end in certain states.
- Alerting for running out of tokens.
- Automatically pick up a task when tokens become available.
- Should be able to see parent/child relationships / dependencies between tasks with the list command.
- Taipir should be able to move tasks between columns with a command. When the task is moved it should be able to kick off a relevant process to execute the task.
   - That should mean turning execute-task into a script/command rather than a skill.

- Would a vector database be useful for holding info about the files?
- How to group stories on a board? Sprints? What is the folder structure? Can a user define their own folder structure (in the config)? Organize command? At what point am I just making an inefficient DB?
- Taipir should have skills. Could have a taipir slash command to interact with the skills in taipir. Or do taipir skill get copied/symlinked to the relevant location?
- Should have a command that instructs agents how to use it.
- Changes to taipir config should reflect without needing to restart the server
- Every story should get an id. Should be same as the default name of a task if not name is provided. Tasks can be referenced by their id, which will be more wieldy the the title.
- Improve task cards. (Don't need to display column in the card. add other tags. add assigned to.)
- Filter by parent tasks
- button to copy task title
- `taipir scaffold` command - build out project directories/files (if they dont exist) based on taipir.toml config.

- The board page should have a way of searching tickets to pull them into lanes.

## Usage

### Run the program

```bash
go run ./main.go
```

### Run the tests

```bash
go test ./...
```
## Feature ideas

- MCP proxy: give agents consistent access to tools with a central place to manage auth tokens.

- Build containers that agents can run in. 
   * This allows strict control over what agents have access to. (Github PATs, API keys) Maybe this is already handled by mcp. Need to investigate.
   * Will be able to run an agent anywhere, in a k8ts cluster for example.
   * Moving tasks can lauch docker containers to complete the task.

- May need an mcp server for updating tasks. At least if the tasks are kept in a different repo.

# FIXME

- Link validation does not appear to be working. Show a warning with "build". Does not warn with "sync"
