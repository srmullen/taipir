---
name: workflow-engine-server-test-events
description: Add server integration tests for the POST /api/tasks/{name}/events endpoint.
lane: backlog
tags: testing, api, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- Test that a valid transition event returns 200 and updates the task state in DB and markdown.
- Test that a transition rejected by a command guard returns 422 with an error message.
- Test that sending an event to an unknown task returns 404.
- Test that a TaskEvent is published to the MemoryBus on every call (accepted or not).
