---
name: users-and-agents
description: Design spec for a first-class User entity (human|agent) in taipir, assignable to tasks, with agent system prompt/skills owned in the taipir directory
lane: in-progress
tags: wayfinder:map
created-at: "2026-08-06"
created-by: seanmullen
---

## Destination

A design spec for a first-class `User` entity in taipir — one entity with a `kind` field (`human` | `agent`), stored the same way as Task/Board (Markdown files as source of truth + a derived SQLite index), assignable to tasks, global across all boards in a project. For agent-kind users, taipir owns the agent's system prompt and skills as content inside the taipir directory (skills as an owned directory per agent, mirroring `.claude/skills/`; system prompt as the user file's Markdown body). The spec covers: the User frontmatter schema and on-disk layout, the SQLite storage layer, how `Task.assigned-to` references a User, the CLI command surface, and the HTTP API surface (including how an external tool fetches a runnable agent bundle to inject into an agent runtime of its choosing).

The destination is the **spec**, not the implementation — this map stops once the decisions are locked; turning them into build tickets (à la `tag-filtering-backend`/`tag-filtering-board-view`) is a fast follow-on, not more fog to chart. Taipir stays a **passive store**: it does not invoke, orchestrate, or dispatch agents. It only holds identity and config for something else to read.

## Notes

- Domain: this is taipir itself (Go task manager, Markdown+YAML tasks with a derived SQLite index). Consult `CONTEXT.md` and `docs/agents/domain.md` for existing vocabulary (Task, Board, Lane, Project, Pointer, write path) before introducing User/Agent terms — extend `CONTEXT.md`'s style rather than diverging from it.
- Resolve `wayfinder:grilling` tickets with `/grill-with-docs` (runs `/grilling` + `/domain-modeling`, and writes findings to `CONTEXT.md`/`docs/adr/` as it goes). Per standing preference, `/grill-with-docs` only ever touches `CONTEXT.md` and `docs/adr/` — never source, tests, or config — even once a decision seems to clarify what to build; ask explicitly before implementing anything.
- If a ticket's decision is architecturally binding, propose a new `docs/adr/` entry following the numbered convention — `docs/adr/0017-tag-filtering.md` is the closest precedent (a design-decision ADR that fed follow-on build tickets, the same shape this whole effort is aiming for).
- This repo is its own issue tracker (see `docs/agents/issue-tracker.md`) — no external tracker involved.

## Decisions so far

- [Design the User entity's frontmatter schema and on-disk file/directory layout](taipir/tasks/users-schema-and-layout.md) — directory-per-user (`<users_dir>/<name>/user.md` + `skills/` for agents), new top-level `users_dir` config (sibling to `tasks_dir`, default `users`), minimal frontmatter (`name`, `kind`, `description`, `created-at`, `created-by`). See `docs/adr/0018-user-schema-and-layout.md`.
- [Design how tasks reference users for assignment](taipir/tasks/users-assignment-mechanism.md) — `assigned-to` stays a bare string (now semantically a User `name`), validated as a `taipir build`-time warning only (never a hard error), mirroring `parent`/`depends-on`/`related`. No migration needed for existing free-text values. See `docs/adr/0019-assigned-to-references-user.md`.
- [Design the SQLite storage layer for users](taipir/tasks/users-sqlite-store.md) — new `UserStore` interface (Close/Build/Upsert/Delete/QueryAll/QueryByName only, no hierarchy/lane/board methods), `users` table added to the existing `schema.sql`/`queries.sql`/generated package (one shared SQLite connection), columns `name`/`kind`/`description`/`created_at`/`created_by`/directory-path. No dedicated `QueryByKind`. See `docs/adr/0020-user-sqlite-store.md`.
- [Design the CLI command surface for managing users](taipir/tasks/users-cli-surface.md) — nested `taipir user create/list/show` group (first nested group in this CLI), no `update` (mirrors Task), `taipir build` extended to rebuild users too while `taipir user sync` stays a separate per-entity twin. `create` writes frontmatter only — system prompt is hand-edited into `user.md` afterward, no `skills/` scaffolding. See `docs/adr/0021-user-cli-surface.md`.
- [Design the HTTP API surface for users](taipir/tasks/users-http-api-surface.md) — full CRUD parity on `/api/users` (unlike the CLI, which skips `update`), `UserResponse` mirrors `TaskResponse`'s not-stored-in-SQLite handling for `body`, no skills on the basic response. New `GET /api/users/{name}/bundle` returns skills content inline (not paths) for agent-kind users, since the endpoint only makes sense for callers without filesystem access. See `docs/adr/0022-user-http-api-surface.md`.
- [Design how the web UI exposes user/agent management and task assignment UX](taipir/tasks/users-web-ui.md) — a new directory-style Users view (sidebar grouped by kind + detail pane, chosen over a Kanban-board and a dense-table alternative after prototyping all three). `TaskPage`'s free-text `Assigned To` field and the Board/List `assigned` filters become a grouped avatar+name dropdown, replacing free text outright. See `docs/adr/0023-user-web-ui.md`.

## Not yet specified

- Whether any access-control/permissions model is needed around who can create or edit User records — taipir currently has no auth anywhere, so this may stay out of scope entirely, but it's not yet ruled on.
- Whether agent definitions (system prompt + skills) should be shareable/importable across separate taipir projects, or are always local to one project's user store.

## Out of scope

- Automating or triggering agent invocation (e.g. a webhook firing when a task is assigned to an agent) — raised during destination-naming and explicitly set aside. Taipir stays a passive store for now; actually running agents is a different effort with its own lifecycle concerns.
