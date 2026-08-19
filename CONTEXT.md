# Taipir

Taipir is a task manager, expressed as Markdown files with an SQLite index built from them, designed to be used by both AI agents and humans.

## Language

**Task**:
A unit of work, stored as a single Markdown file with YAML frontmatter. The file is the source of truth; the SQLite index is a derived, always-rebuildable projection of it.

**Write path**:
The required sequence for any mutating operation on a task: write the `.md` file first, then sync it to the SQLite index (`store.Upsert()`/`store.Delete()`). Centralized in `pkg/writepath` (`Create`, `Update`) so the invariant isn't duplicated per call site. If the sync half fails, the file is still the source of truth — see docs/adr/0007-write-path-rollback-asymmetry.md for why `Create` rolls the file back on a failed sync and `Update` deliberately does not.

**Project**:
The taipir workspace — config, `tasks_dir`, `db_path`, `title`, and boards — rooted at the directory containing a real (non-pointer) `taipir.toml`. Resolved by walking up from the current directory (or `--root`) until a `taipir.toml` is found, following one **pointer** if the file found is one.

**Project title**:
The optional `title` field in `taipir.toml`, naming the project for display in the web UI's browser tab (as the leading segment, e.g. `Acme – Board`). Defaults to empty, in which case the web UI falls back to its unbranded "Taipir" tab title unchanged. Hot-reloads while the server runs, same as **Board**/**Lane** config — see **Config reload**.
_Avoid_: Assuming it affects the in-app header ("taipir" label) or anything besides the browser tab — it does not.

**Config reload**:
`taipir server`'s live re-reading of `taipir.toml` while running, so changes to `title`, `lanes`, `boards`, `tasks_dir`, and `users_dir` take effect without a restart. Detected lazily: each incoming request stats the resolved config file's mtime and reloads only when it has changed, rather than a background poll or filesystem watcher. A reload that fails to parse or fails validation (e.g. a board missing `lanes`) is logged and discarded — the server keeps serving the last-good config rather than crashing or serving a broken one. If `taipir.toml` is a **Pointer**, only the resolved target file's mtime is watched; the pointer hop itself stays fixed for the process's lifetime. CLI overrides (`--tasks-dir`/`--users-dir`) keep winning over the file on every reload, same precedence as at startup. See docs/adr/0025-config-hot-reload.md.
_Avoid_: Assuming reload is instant or push-based — a fully idle server (no requests at all) won't pick up a change until its next request arrives. Assuming `db_path` reloads too — it's bound to the SQLite connection opened once at startup, so changing it still requires a restart.

**Pointer**:
A `taipir.toml` containing only `project_dir`, redirecting resolution to another directory's `taipir.toml` instead of defining a project itself. Lets a project's config and tasks live in a separate repo from the code it tracks. Resolves to exactly one hop — a pointer to another pointer is an error — and `project_dir` is relative to the pointer file's own directory.

**Board**:
A named partition of tasks with its own lane list, backed by a subdirectory of `tasks_dir`. A project may have zero named boards — in that case `tasks_dir`/`lanes` at the top of `taipir.toml` act as a single implicit **default board**. Boards are opt-in; adding one never changes the meaning of a project that doesn't use them.
_Avoid_: Project (a board is not the same thing as the outer project/repo it lives in — one tasks repo can hold boards for several projects), Column (see **Column** — not every lane is one).

**Lane**:
One stage in a board's ordered Kanban-style workflow (e.g. `backlog`, `todo`, `done`), declared as a `{ name, hidden }` entry in the board's ordered lane list. Each board defines its own lanes; lanes are not shared globally across boards. `hidden` defaults to false; existing configs using the plain string-list shape are unaffected and stay fully visible (see docs/adr/0014-per-lane-visibility-config.md).
_Avoid_: Status, state — `lane` is the canonical field name in frontmatter and config. Not synonymous with **Column**.

**Column**:
A lane that is not hidden — one of a board's lanes actually rendered on the board view. Every column is a lane; not every lane is a column.
_Avoid_: Using "column" and "lane" interchangeably — before hidden lanes existed the two were synonyms, but now only visible lanes are columns.

**Hidden lane**:
A lane whose tasks are excluded from the board view's rendered columns by default, but which remains a valid `lane:` value and stays queryable/listable directly (e.g. via `?lane=`), and editable via the task detail page's lane selector. Scoped per-board, like any other lane — not a separate field on Task, and not shared across boards. Backlogs and done-pools are the expected uses, but any lane can be marked hidden.
_Avoid_: Archived, shelved — those would imply a separate field; a hidden lane is still just a lane.

**Default board**:
The implicit, unnamed board defined by the top-level `tasks_dir`/`lanes` fields in `taipir.toml`, as opposed to a named board declared under `[boards.<name>]`. Its canonical identifier, everywhere a board name is passed or stored — config lookups, `task.Board`, the `?board=` query param, the `GET /api/boards` response — is the empty string `""`, not a name like `"default"`.

**Prefix**:
The short string a board suggests as the first part of a generated task name (`<prefix>-<n>`). Defaults to the board's directory name; overridable per board. A suggestion only — task names are never validated against it.

**User**:
An entity a task can be assigned to — a human or an AI agent, distinguished by its `kind` field (`human` | `agent`). Stored the same way as **Task**: a Markdown file (fixed name `user.md`) with YAML frontmatter as source of truth, one per `<users_dir>/<name>/` directory. `users_dir` is a top-level `taipir.toml` field (default `users`), sibling to `tasks_dir` rather than nested inside it, since users are global to the project — not scoped to a board the way tasks are. Frontmatter is deliberately minimal: `name`, `kind`, `description`, `created-at`, `created-by`. See docs/adr/0018-user-schema-and-layout.md.
_Avoid_: Assignee — a User is the entity; "assignee" describes its relationship to a Task, not the entity itself.

**Agent** (a kind of User):
A User whose `kind` is `agent`. Its system prompt is its `user.md` body — the same body/frontmatter split **Task** already uses — not a separate field or file. Its skills live in a `skills/` subdirectory of its user directory, one subdirectory per skill mirroring `.claude/skills/`'s shape (each containing at least a `SKILL.md`). Taipir stores an agent's identity and config; it does not invoke, dispatch, or orchestrate agents — see docs/adr/0018-user-schema-and-layout.md.
_Avoid_: Implying taipir runs agents — it is a passive store only. That boundary is deliberate; see the "Users and Agents" wayfinder map for what's out of scope.

**Assignment**:
The relationship expressed by a Task's `assigned-to` field holding a **User**'s `name`. Representation is unchanged from today — still a bare string — but it's now a soft reference to a User, validated the same way `parent`/`depends-on`/`related` already are (`pkg/validate/links.go`): a name that doesn't match any User produces a `taipir build`-time warning, never a hard error, and nothing blocks writing or syncing a task whose `assigned-to` doesn't (yet, or ever) match a User record. No migration exists or is needed for pre-existing free-text `assigned-to` values — they keep working unchanged. See docs/adr/0019-assigned-to-references-user.md.
_Avoid_: Treating a missing match as invalid — an unmatched `assigned-to` is a warning, not an error, exactly like an unmatched `parent`/`depends-on`/`related` today.

**Lane workflow**:
A markdown document describing how one specific board's lane is meant to be used — entry/exit conditions, what a task's tags imply, when and how a task moves to another lane. Discovered by filesystem convention rather than a `taipir.toml` field: a single flat file at `<board-dir>/workflows/<lane-name>.md` (`<tasks_dir>/workflows/<lane-name>.md` for the default board). Scoped to one board's **Lane** entry, not shared by name across boards — two boards' same-named lanes have independent, unrelated workflow docs. Read-only: served via `GET /api/lanes/{name}/workflow` and `taipir lane workflow`, never written through taipir itself. See docs/adr/0026-lane-workflow-docs.md.
_Avoid_: Lane skill — reads as a per-lane instance of **Execution skill**, which it isn't; a Lane workflow is inert content, the Execution skill is the one thing that reads it. Assuming it's indexed in SQLite or referenced from `taipir.toml` — it's discovered purely by path convention and read from disk on request, the same way an Agent's `skills/` directory is.

**Agent runtime**:
The external coding-agent tool or environment (Claude Code, Codex, OpenCode, etc.) that discovers and runs skills from its own conventions-defined directory. Taipir never invokes, is aware of, or assumes a specific runtime — it only ever projects files into whatever directory a given runtime expects, via **Skill install**. "Harness" is the same concept under a different name; the canonical term is agent runtime.
_Avoid_: Harness — synonym, not a distinct concept; use agent runtime for consistency with docs/adr/0026 and docs/adr/0027.

**Execution skill**:
The single, project-wide skill taipir ships that tells an agent how to act on a task: fetch the task's **Lane workflow** and follow it. Its canonical copy lives at a taipir-owned `.taipir/skill/SKILL.md`, scaffolded by `taipir init`, and is shaped like a Claude Code skill purely for portability — not because taipir assumes Claude Code is the **Agent runtime**. Projected to a runtime via **Skill install**. See docs/adr/0026-lane-workflow-docs.md.
_Avoid_: Bootstrap skill — describes it by when it runs, not what it does. Agent skills (an Agent's own `skills/` directory, docs/adr/0018) — those are an individual agent's personal capabilities; the Execution skill is taipir's own, one per project, specifically about following Lane workflow.

**Skill install**:
The `taipir skill install --target <dir> [--user <name>]` command: copies (never symlinks) the **Execution skill** into an **Agent runtime**'s skill directory, and — when `--user <name>` names an Agent — that Agent's own skills too, both in one invocation. Stateless: `--target`/`--user` are per-invocation flags, never persisted, since a local filesystem path has no home in the shared, git-committed `taipir.toml`. Naming a nonexistent User, or a `human`-kind User, is an error; an Agent with no skills yet is not. See docs/adr/0026-lane-workflow-docs.md, docs/adr/0027-skill-install-covers-agent-skills.md.
_Avoid_: **Agent bundle** — that's the HTTP/inlined-content path for a caller *without* filesystem access to the taipir project directory; Skill install is the CLI/filesystem-copy path for a caller (a human, typically) that already has it and wants files placed into a runtime's own directory.

**Agent bundle**:
The inlined, self-contained content of an **Agent** — its `body` (free text, conventionally its system prompt) and every file of every skill in its `skills/` directory, embedded directly in an API response (`GET /api/users/{name}/bundle`) rather than referenced by path. Exists specifically to serve callers without filesystem access to the taipir project directory; a caller that already has such access has no need for it, since reading `<users_dir>/<name>/` directly is simpler. See docs/adr/0022-user-http-api-surface.md.
_Avoid_: Assuming taipir does anything with a bundle beyond returning it — fetching one is the caller's move, not taipir's; producing it is where taipir's passive-store responsibility ends. **Skill install** — that's the filesystem-copy counterpart for callers that already have local access.
