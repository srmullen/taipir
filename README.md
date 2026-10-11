taipir
======

Taipir is a task manager for agents and humans.

Tasks are markdown files. A sqlite database can be built from the md files so the status can be queried without needing to read through md files.

Markdown tasks can be commited to git.

Tasks can be linked together.
Tasks can be in any number of states/swim-lanes/columns.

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

- An agent should be able to create tasks and determine what needs to be worked on next.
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
- There should be a way to see tickets that don't have a lane, or have a lane that isn't on a board (ex. misspelled lane).
- Filter by parent tasks
- button to copy task title
- `taipir scaffold` command - build out project directories/files (if they dont exist) based on taipir.toml config.

- Should boards be configured via the taipir.toml file? Or should it be entirely directory driven? Add a board/lane means adding board directory and lane files.

I'm starting to like the idea of as much configuration by directory as possible. Adding a board means adding a directory. Adding a Lane means adding a workflow file for the lane. It enforces that a lane must have some type of workflow. That way how a lane is used is always described.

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
