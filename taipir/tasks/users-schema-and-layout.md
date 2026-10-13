---
name: users-schema-and-layout
description: Design the User entity's frontmatter schema and on-disk file/directory layout
board: main
lane: done
tags: wayfinder:grilling
created-at: "2026-08-06"
created-by: seanmullen
parent: users-and-agents
assigned-to: seanmullen
---

## Question

What is the `User` entity's frontmatter schema (identity fields shared by both kinds, plus any `kind`-specific fields — e.g. what does an agent need beyond a human: system prompt, skills; what, if anything, does a human need beyond a name)? Where do user records live on disk relative to `tasks_dir` (a new `users_dir` config field? naming/slug convention?), and how does an agent's owned skills directory (mirroring `.claude/skills/`) and system-prompt body nest within that layout? Should this introduce a `users/<name>/` directory per user (to hold the user's own file plus an agent's `skills/` subdirectory), or something else?

This is foundational — every other ticket on this map builds on whatever's decided here.

## Comments

Resolved via `/grill-with-docs` (grilling + domain-modeling). Decision:

- **Layout**: directory-per-user at `<users_dir>/<name>/`, containing a fixed `user.md` file (frontmatter + Markdown body) and, for agent-kind users, a `skills/` subdirectory (one directory per skill, mirroring `.claude/skills/`).
- **Location**: new top-level `users_dir` config field in `taipir.toml`, sibling to `tasks_dir`, defaulting to `users`. Global to the project, not board-scoped.
- **Frontmatter schema**: minimal — `name`, `kind` (`human` | `agent`), `description`, `created-at`, `created-by`. No kind-specific frontmatter fields; an agent's system prompt is the `user.md` body, and its skills are represented entirely by the `skills/` directory's presence/contents.

Recorded in `docs/adr/0018-user-schema-and-layout.md` and `CONTEXT.md` (new **User** and **Agent** glossary terms).
