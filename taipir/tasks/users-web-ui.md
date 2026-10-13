---
name: users-web-ui
description: Design how the web UI exposes user/agent management and task assignment UX
board: main
lane: done
tags: wayfinder:prototype
created-at: "2026-08-06"
created-by: seanmullen
assigned-to: seanmullen
parent: users-and-agents
depends-on: users-schema-and-layout,users-assignment-mechanism,users-http-api-surface
---

## Question

How should the web UI expose user/agent management (a new view for listing/creating/editing users, distinguishing human vs agent) and how does task assignment UX change — does the free-text `assigned-to` field on task forms/filters become a picker sourced from the users API? Use the `/prototype` skill to build a rough, reactable mockup rather than reasoning about this in the abstract.

## Comments

Built three structurally different working prototypes via the `/prototype` skill, switchable at `?proto=users-web-ui&variant=A|B|C` in the Svelte dev app (mock user data — no real `/api/users` exists yet):

- **A — Directory sidebar**: grouped (Humans/Agents) sidebar list + detail pane, inbox-style. Assignment field becomes a button opening a small grouped avatar+name dropdown (no typing).
- **B — Kanban board**: fixed Humans/Agents columns, cards styled like `TaskCard`, centered overlay like `TaskPage`'s for editing. Assignment reuses `LinkPicker`'s typeahead-with-chip interaction verbatim, candidates sourced from users.
- **C — Dense table**: mirrors `ListView`'s table, right-side edit drawer. Assignment is a native `<select>` with `<optgroup label="Humans"/"Agents">`.

@seanmullen reviewed all three and chose **Variant A** for both the Users view and the task-assignment picker. Full rationale recorded in `docs/adr/0023-user-web-ui.md`. The prototype code was throwaway per the `/prototype` skill and has been deleted — implementing Variant A for real is a fast-follow build ticket, not part of this design-spec map.
