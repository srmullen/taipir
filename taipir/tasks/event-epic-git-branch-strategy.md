---
name: event-epic-git-branch-strategy
description: Research and document how Git branching affects event semantics and propose a cross-branch strategy
lane: cancelled
tags: events, git, design, architecture
created-at: 2026-02-26
created-by: Claude
parent: event-epic
depends-on: event-epic-state-design, event-epic-event-schema
---

# Goals

- Define what it means for a task to "change state" when tasks exist across Git branches
- Decide whether events are branch-scoped or merge-scoped (or something else)
- Document edge cases: conflicting states, tasks deleted in one branch, etc.
- Produce an ADR to guide distributed transport and event emission implementations

# Implementation

Research and document these three scenarios:

**Scenario A — Branch-local events**
- Each agent runs `taipir sync` on their own branch
- Events fire immediately when sync runs, regardless of merge status
- Agent A on `feature/auth` sees task `auth-api` move to `in-progress`
- Agent B on `main` receives no event until A's branch merges
- Simplest to implement; events reflect local state

**Scenario B — Merge-triggered events**
- Events are only emitted when task changes are merged to the main branch
- Requires a CI/CD hook or post-merge script to run `taipir build` and diff state
- Lower noise; canonical state is always main
- Latency from event → handler could be hours (depends on merge cadence)

**Scenario C — Centralised server (branch-agnostic)**
- All agents PATCH tasks via the HTTP API rather than committing `.md` files
- The server holds canonical state; events are server-scoped, not branch-scoped
- Git becomes an audit log (server syncs to Git periodically)
- Best fit for real-time distributed actors; highest operational complexity

For each scenario document:
1. How events are triggered
2. How state conflicts are resolved
3. Suitability for human vs. machine actors

Output format: `docs/adr/001-event-git-branch-strategy.md` using MADR format
(https://adr.github.io/madr/).

Also update the open questions in `event-epic.md` with references to the ADR.

# Acceptance Criteria

- ADR document exists at `docs/adr/001-event-git-branch-strategy.md`
- The ADR covers all three scenarios above with pros/cons
- The ADR includes a clear decision and rationale (not "TBD")
- The `event-epic-distributed-transport` task references the ADR decision
- `go build ./...` still passes (this is primarily a docs/design task)
