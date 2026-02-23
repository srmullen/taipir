taipir
======

Taipir is a task manager for agents and humans.

Tasks are markdown files. A sqlite database can be built from the md files so the status can be queried without needing to read through md files.

Markdown tasks can be commited to git.

Tasks can be linked together.
Tasks can be in any number of states/swim-lanes/columns.

## TODO

- Frontend
- An agent should be able to create tasks and determine what needs to be worked on next.
- The ./taipir.toml config file should be able to list typically used statuses and tags.
- Should probably have different skills depending on the type of work to be done, (ex backend dev, planning, qa) rather than just execute task. Execute task could do the delegation.
- Alerting/notifications for when tasks move or end in certain states.
- Alerting for running out of tokens.
- Automatically pick up a task when tokens become available.
- CI/CD pipeline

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

# FIXME

- Link validation does not appear to be working. Show a warning with "build". Does not warn with "sync"
