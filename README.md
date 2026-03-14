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

Requires Go 1.23+.

```sh
git clone https://github.com/srmullen/taipir.git
cd taipir
go build -o taipir .
```

## TODO

- Frontend
- An agent should be able to create tasks and determine what needs to be worked on next.
- The ./taipir.toml config file should be able to list typically used statuses and tags.
- Should probably have different skills depending on the type of work to be done, (ex backend dev, planning, qa) rather than just execute task. Execute task could do the delegation.
- Alerting/notifications for when tasks move or end in certain states.
- Alerting for running out of tokens.
- Automatically pick up a task when tokens become available.
- CI/CD pipeline
- Should be able to see parent/child relationships / dependencies between tasks with the list command.
- Taipir should be able to move tasks between columns with a command. When the task is moved it should be able to kick off a relevant process to execute the task.
   - That should mean turning execute-task into a script/command rather than a skill.

## Usage

### Run the program

```bash
go run ./main.go
```

### Run the tests

```bash
go test ./...
```

## Tech

- sqlc
- htmx frontend
- openapi
- diataxis for documentation

## Feature ideas

- MCP proxy: give agents consistent access to tools with a central place to manage auth tokens.

- Build containers that agents can run in. 
   * This allows strict control over what agents have access to. (Github PATs, API keys) Maybe this is already handled by mcp. Need to investigate.
   * Will be able to run an agent anywhere, in a k8ts cluster for example.
   * Moving tasks can lauch docker containers to complete the task.

- May need an mcp server for updating tasks. At least if the tasks are kept in a different repo.

## FIXME

## Actor model

An actor has its own internal, encapsulated state that can only be updated by the actor itself. An actor my choose to update its internal state in response to a message it recieves, but it cannot be updated by any other entity. Messages are sent and recieved asynchronously. That means that each actor is an individual process. This is something that should be separate from taipir.

Central orchestrator / message bus? NATS?

Need to make a POC with state machines running on NATS. done!

taipir is a configurable task manager that an agent can use to understand what it needs to work on. All tasks are stored in version control.

How can a task board be represented as a FSM?
