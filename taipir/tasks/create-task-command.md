---
name: create-task-command
description: Add a command to the cli that will create a new task.
board: main
lane: done
status: complete
tags: plan, task-01
created-at: 2026-02-20
created-by: Claude
parent: task-01
---

# Goals

- Creates a markdown task file with the given attributes.
- Attributes can be provided by flags or the cli will prompt for some to be filled in. Use sensible defaults for some attributes (i.e. created-at)
- Possibly there could be a task template that could optionally be used. Implement in a later phase.
- Sync the database with the newly created task.
