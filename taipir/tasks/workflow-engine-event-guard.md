---
name: workflow-engine-event-guard
description: Implement event-type statechart guards — the server waits for an inbound NATS message before completing a transition to a guarded state.
lane: backlog
tags: statecharts, nats, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- When a transition has `guard: {type: event, subject: "..."}`, the server should suspend the transition, subscribe to the given subject, and complete the transition only when the matching NATS message arrives.
- If the message does not arrive within a configurable timeout, the transition is rejected and a failure event is published.
