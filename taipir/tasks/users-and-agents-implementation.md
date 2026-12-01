---
name: users-and-agents-implementation
description: 'PRD: implement the User (human|agent) entity spec across storage, CLI, HTTP API, and web UI'
board: main
lane: done
tags: ready-for-agent,enhancement,prd
created-at: "2026-08-10"
created-by: Claude
---

## What to build

Umbrella task for implementing the User entity design spec locked by the `users-and-agents` wayfinder map (`taipir/tasks/users-and-agents.md`, `docs/adr/0018` through `docs/adr/0023`). Adds a first-class `User` entity (`kind`: `human`|`agent`) alongside Task — Markdown files as source of truth, a derived SQLite index, assignable to tasks via `assigned-to`, and (for agents) an owned system prompt + skills directory taipir can hand off to an external agent runtime. Taipir stays a passive store — it does not invoke or orchestrate agents.

Split into six child slices:

- `users-store-and-cli` — User file format/layout, SQLite store, and `taipir user create/list/show/sync`
- `users-assignment-validation` — `taipir build` warns on an `assigned-to` that doesn't match a User
- `users-http-api` — full CRUD on `/api/users`
- `users-agent-bundle-endpoint` — `GET /api/users/{name}/bundle`
- `users-web-ui-directory-view` — new Users page in the web UI
- `users-task-assignment-picker` — task assignment field/filter becomes a picker sourced from Users

## Acceptance criteria

- [x] All six child slices complete
- [x] `CONTEXT.md`/`docs/agents/domain.md`'s User/Agent/Assignment glossary terms (already added while designing) match the shipped behavior

## Blocked by

None - can start immediately (children have their own blocking relationships)

## Comments

All six child slices are done. Verified `CONTEXT.md`'s User/Agent/Assignment/
Agent bundle glossary entries against the shipped behavior: Assignment
stays a soft, unvalidated reference (the web picker sets `assigned_to` to a
User's `name` but adds no existence check, matching ADR-0019); Agent bundle
matches `GET /api/users/{name}/bundle`'s shape exactly (body + inlined skill
files); nothing in the glossary claims skills are editable anywhere, which
holds for both the CLI and the new web UI. No mismatches found.
