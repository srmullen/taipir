# User entity: directory-per-user layout under a new top-level `users_dir`

Taipir is gaining a first-class `User` entity (humans and AI agents, distinguished by a `kind` field) so that both can be assignable to tasks and, for agents, have their runtime config — system prompt, skills — stored inside the taipir directory itself. This ADR fixes the on-disk layout and frontmatter schema; it does not cover the SQLite index, the CLI/API surface, or how `Task.assigned-to` references a user — those are separate, later decisions.

Users live under a new top-level `users_dir` config field in `taipir.toml` (defaulting to `users`), sibling to `tasks_dir` rather than nested inside it. Users are global to a project — boards partition tasks, not identity — so putting `users_dir` under `tasks_dir` (whose subdirectory structure is otherwise about board partitioning) would have implied a scoping relationship that doesn't exist.

Each user gets its own directory, `<users_dir>/<name>/`, rather than a flat `<users_dir>/<name>.md` file. A human user has no content beyond identity, but an agent is a bundle — identity, a system prompt, and potentially several skills — and a directory is the natural container for a bundle. This also makes an agent's directory self-contained and portable: the whole definition of an agent is `<users_dir>/<name>/`, handoff-able to whatever external tool ends up injecting it into an agent runtime (out of scope for taipir itself — see the parent map's Destination).

Inside that directory, the user record is always named `user.md` — not `<name>.md`. The directory name already carries the identity; repeating it in the filename is redundant, and a fixed filename lets any code walking `users_dir` find the record without parsing directory names, and treat everything else in the directory (notably `skills/`) as unambiguously not the record itself. This mirrors the existing `SKILL.md` convention inside a skill's own directory.

For agent-kind users, skills live in `<users_dir>/<name>/skills/`, one subdirectory per skill (each containing at least a `SKILL.md`), mirroring the shape of `.claude/skills/`. A human-kind user simply has no `skills/` directory.

`user.md`'s frontmatter is deliberately minimal: `name`, `kind` (`human` | `agent`), `description`, `created-at`, `created-by`. No kind-specific frontmatter fields exist. An agent's system prompt is the file's Markdown body — the same body/frontmatter split `Task` already uses — not a separate field or file. Nothing points at the `skills/` directory from frontmatter either; its presence and contents are the whole of that information, discoverable by convention rather than by reference.

## Considered Options

- Flat `<users_dir>/<name>.md` with skills in a name-correlated sibling location (e.g. `<users_dir>/<name>-skills/`) — rejected: simpler for the common (human, no extra content) case, but forces an awkward special case for agents, inventing a naming-correlation convention where a directory already gives grouping for free.
- Nesting `users_dir` inside `tasks_dir` — rejected: users are global and boards partition tasks, not identity; nesting under `tasks_dir` implies a board-scoping relationship for something that isn't board-scoped.
- Naming the record file `<name>.md` instead of a fixed `user.md` — rejected: redundant with the directory name, and requires directory-name parsing to locate the record instead of a fixed lookup.
- Kind-specific frontmatter fields (e.g. a `system-prompt` field, or a field pointing at the skills directory) — rejected: the body already holds free text for exactly this purpose (as it does for `Task`), and the skills directory's existence is self-describing; a pointer field would just be a second source of truth for something structurally implied by the layout.
- Additional identity fields beyond the minimal set (e.g. contact info for humans) — rejected for now: nothing in the current ask needs them, and `Task.assigned-to` doesn't carry contact info today either; add fields when a real need arises rather than speculatively.

## Status

accepted
