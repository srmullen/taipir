---
name: event-epic
description: Need to raise events when task state changes. Plan out the tools, technology, and workflows needed.
lane: cancelled
tags: epic, events, planning
created-at: 2026-02-26
created-by: srmullen
---

# Event Epic

The goal of this epic is to have a system that responds to events that happen with changes in the taipir tasks. Think deeply about many different scenarios and challenges that could arise in having distributed actors working on these tasks.

## Open questions

- Since tasks can live in different branches and have different states in those branches, how does this effect the events that are raised?
- What technologies are going to be used to raise events and how are messages going to be passed among the machines and agent that will be acting on them?
- How are good/bad states defined?

## Explore

- State machines. Ways to program state machines, (ex. https://stately.ai/docs/xstate). If we use state machines it might be good to also persist the state machines in version control.
- message queues. Should probably be behind a go interface so different providers can be used.

## Goals

1. There needs to be a way to define what happens when a task changes state. For example, the development portion of a task is completed and it is moved to a review column, should be able to notify an agent to pick upt the task for review when ready, or send a notification (such a an email) to a human to review the code.
2. The entities executing the tasks maybe humans or machines. They will not necessarliy all be running on the same computer.
3. Prevent tasks from entering bad states.

# Child Tasks

| Task name                           | Description                                                                        |
|-------------------------------------|------------------------------------------------------------------------------------|
| `event-epic-state-design`           | Design the state machine config — valid lanes, valid transitions, version-controlled |
| `event-epic-event-schema`           | Define Go event types and schema for task lifecycle events                         |
| `event-epic-event-bus`              | Define EventBus interface and in-memory implementation                             |
| `event-epic-state-machine`          | Implement state machine validation and integrate into the task write path          |
| `event-epic-git-branch-strategy`    | ADR: how Git branching affects event semantics and canonical state                 |
| `event-epic-emit-on-change`         | Wire event emission into sync command and HTTP handlers                            |
| `event-epic-handler-system`         | TOML-configurable handler system (run-command, notify-webhook)                     |
| `event-epic-distributed-transport`  | Research and implement distributed event transport adapter                         |
| `event-epic-sse-endpoint`           | SSE endpoint for real-time event streaming to frontend clients                     |
