# Taipir

Taipir is a task manager, expressed as Markdown files with an SQLite index built from them, designed to be used by both AI agents and humans.

## Language

**Task**:
A unit of work, stored as a single Markdown file with YAML frontmatter, directly in `tasks_dir` — the directory is flat, and a task's path says nothing about its **Board**. The file is the source of truth; the SQLite index is a derived, always-rebuildable projection of it.

**Write path**:
The required sequence for any mutating operation on a task: write the `.md` file first, then sync it to the SQLite index (`store.Upsert()`/`store.Delete()`). Centralized in `pkg/writepath` (`Create`, `Update`) so the invariant isn't duplicated per call site. If the sync half fails, the file is still the source of truth — see docs/adr/0007-write-path-rollback-asymmetry.md for why `Create` rolls the file back on a failed sync and `Update` deliberately does not.

**Project**:
The taipir workspace — `title`, `db_path`, and the locations of its entity directories (`tasks_dir`, `boards_dir`, `users_dir`) — rooted at the directory containing a real (non-pointer) `taipir.toml`. Every entity itself (task, board, lane, user) is defined by files and directories, never by a `taipir.toml` entry. Resolved by walking up from the current directory (or `--root`) until a `taipir.toml` is found, following one **pointer** if the file found is one — except by `taipir init`, which creates the project in exactly the current directory (or `--root`). See docs/adr/0028-filesystem-defined-boards-and-lanes.md.

**Project title**:
The optional `title` field in `taipir.toml`, naming the project for display in the web UI's browser tab (as the leading segment, e.g. `Acme – Board`). Defaults to empty, in which case the web UI falls back to its unbranded "Taipir" tab title unchanged. Hot-reloads while the server runs — see **Config reload**.
_Avoid_: Assuming it affects the in-app header ("taipir" label) or anything besides the browser tab — it does not.

**Config reload**:
`taipir server`'s live re-reading of `taipir.toml` while running, so changes to `title`, `tasks_dir`, `boards_dir`, and `users_dir` take effect without a restart. Detected lazily: each incoming request stats the resolved config file's mtime and reloads only when it has changed. A reload that fails to parse or validate is logged and discarded — the server keeps serving the last-good config. If `taipir.toml` is a **Pointer**, only the resolved target file's mtime is watched. CLI overrides keep winning over the file on every reload. See docs/adr/0025-config-hot-reload.md.
_Avoid_: Assuming it covers **Board**s and **Lane**s — those are not config; they are read from `boards_dir` on demand, so adding a board directory or lane file shows up on the next request with no reload involved. Assuming `db_path` reloads — it still requires a restart.

**Pointer**:
A `taipir.toml` containing only `project_dir`, redirecting resolution to another directory's `taipir.toml` instead of defining a project itself. Lets a project's config and tasks live in a separate repo from the code it tracks. Resolves to exactly one hop — a pointer to another pointer is an error — and `project_dir` is relative to the pointer file's own directory.

**Board**:
A named collection of lanes, defined by a subdirectory of `boards_dir` — the directory's name is the board's name, and every subdirectory there is a board. A task joins a board by naming it in its optional `board:` frontmatter field; a task belongs to at most one board and may belong to none. An optional `board.md` in the directory carries the board's **Prefix** and a description. See docs/adr/0028-filesystem-defined-boards-and-lanes.md.
_Avoid_: Project (a board is not the outer project/repo it lives in), default board (there is no implicit, unnamed board — a task with no `board:` is simply on no board).

**Lane**:
One column of a board, existing if and only if its **Lane file** exists. Lanes belong to one board and are not shared across boards. A task is in a lane by naming it in its optional `lane:` frontmatter field; taipir never validates that value, so a task may name no lane or a lane that does not exist. A lane may be marked `completed`, which is how taipir knows a task in it is finished: `taipir execute` counts a dependency as complete only when its lane is `completed` on its own board, and moves a successfully executed task to its board's first `completed` lane. A task that is on no existing lane is found with the unassigned filter (`taipir list --unassigned`, `GET /api/tasks?unassigned=true`).
_Avoid_: Status, state — `lane` is the canonical field name. Column — every lane is rendered, so it is a synonym, not a distinct concept. Hidden lane — removed; a task that should not appear in a column simply has no lane.

**Lane file**:
The Markdown file whose existence defines a **Lane**: either `<lane>.md` directly in the board's directory, or `<lane>/lane.md` when the lane needs a directory of its own for scripts and other files. Its frontmatter configures the lane (`order` for display position, `completed`); its body is the **Lane workflow**. An empty file is still a lane. `board` is the one name a lane cannot have. See docs/adr/0028-filesystem-defined-boards-and-lanes.md.
_Avoid_: Assuming `order` means workflow progression — it only positions the column.

**Prefix**:
The short string a board suggests as the first part of a generated task name (`<prefix>-<n>`). Defaults to the board's directory name; overridable in the board's `board.md`. A suggestion only — task names are never validated against it, and a task created on no board gets no suggestion.

**User**:
An entity a task can be assigned to — a human or an AI agent, distinguished by its `kind` field (`human` | `agent`). Stored the same way as **Task**: a Markdown file (fixed name `user.md`) with YAML frontmatter as source of truth, one per `<users_dir>/<name>/` directory. `users_dir` is a top-level `taipir.toml` field (default `users`), sibling to `tasks_dir` rather than nested inside it, since users are global to the project and belong to no board. Frontmatter is deliberately minimal: `name`, `kind`, `description`, `created-at`, `created-by`. See docs/adr/0018-user-schema-and-layout.md.
_Avoid_: Assignee — a User is the entity; "assignee" describes its relationship to a Task, not the entity itself.

**Agent** (a kind of User):
A User whose `kind` is `agent`. Its system prompt is its `user.md` body — the same body/frontmatter split **Task** already uses — not a separate field or file. Its skills live in a `skills/` subdirectory of its user directory, one subdirectory per skill mirroring `.claude/skills/`'s shape (each containing at least a `SKILL.md`). Taipir stores an agent's identity and config; it does not invoke, dispatch, or orchestrate agents — see docs/adr/0018-user-schema-and-layout.md.
_Avoid_: Implying taipir runs agents — it is a passive store only. That boundary is deliberate; see the "Users and Agents" wayfinder map for what's out of scope.

**Assignment**:
The relationship expressed by a Task's `assigned-to` field holding a **User**'s `name`. Representation is unchanged from today — still a bare string — but it's now a soft reference to a User, validated the same way `parent`/`depends-on`/`related` already are (`pkg/validate/links.go`): a name that doesn't match any User produces a `taipir build`-time warning, never a hard error, and nothing blocks writing or syncing a task whose `assigned-to` doesn't (yet, or ever) match a User record. No migration exists or is needed for pre-existing free-text `assigned-to` values — they keep working unchanged. See docs/adr/0019-assigned-to-references-user.md.
_Avoid_: Treating a missing match as invalid — an unmatched `assigned-to` is a warning, not an error, exactly like an unmatched `parent`/`depends-on`/`related` today.

**Lane workflow**:
The prose body of a **Lane file**: how that lane is meant to be used — entry/exit conditions, what a task's tags imply, when and how a task moves to another lane. Read-only through taipir (`GET /api/lanes/{name}/workflow?board=<board>`, `taipir lane workflow <lane> --board <board>`); the board is required in both, since a lane belongs to one board. May be empty, which is distinct from the lane not existing (a 404, or a CLI error). See docs/adr/0026-lane-workflow-docs.md, docs/adr/0028-filesystem-defined-boards-and-lanes.md.
_Avoid_: Lane skill — reads as a per-lane instance of **Execution skill**, which it isn't; a Lane workflow is inert content, the Execution skill is the one thing that reads it. Using it to mean the whole file — that is the **Lane file**.

**Agent runtime**:
The external coding-agent tool or environment (Claude Code, Codex, OpenCode, etc.) that discovers and runs skills from its own conventions-defined directory. Taipir never invokes, is aware of, or assumes a specific runtime — it only ever projects files into whatever directory a given runtime expects, via **Skill install**. "Harness" is the same concept under a different name; the canonical term is agent runtime.
_Avoid_: Harness — synonym, not a distinct concept; use agent runtime for consistency with docs/adr/0026 and docs/adr/0027.

**Execution skill**:
The single, project-wide skill taipir ships that tells an agent how to act on a task: fetch the task's **Lane workflow** — the workflow of the task's lane on the task's board — and follow it. Its canonical copy lives at a taipir-owned `.taipir/skill/SKILL.md`, scaffolded by `taipir init`, and is shaped like a Claude Code skill purely for portability — not because taipir assumes Claude Code is the **Agent runtime**. Projected to a runtime via **Skill install**. See docs/adr/0026-lane-workflow-docs.md.
_Avoid_: Bootstrap skill — describes it by when it runs, not what it does. Agent skills (an Agent's own `skills/` directory, docs/adr/0018) — those are an individual agent's personal capabilities; the Execution skill is taipir's own, one per project, specifically about following Lane workflow.

**Skill install**:
The `taipir skill install --target <dir> [--user <name>]` command: copies (never symlinks) the **Execution skill** into an **Agent runtime**'s skill directory, and — when `--user <name>` names an Agent — that Agent's own skills too, both in one invocation. Stateless: `--target`/`--user` are per-invocation flags, never persisted, since a local filesystem path has no home in the shared, git-committed `taipir.toml`. Naming a nonexistent User, or a `human`-kind User, is an error; an Agent with no skills yet is not. See docs/adr/0026-lane-workflow-docs.md, docs/adr/0027-skill-install-covers-agent-skills.md.
_Avoid_: **Agent bundle** — that's the HTTP/inlined-content path for a caller *without* filesystem access to the taipir project directory; Skill install is the CLI/filesystem-copy path for a caller (a human, typically) that already has it and wants files placed into a runtime's own directory.

**Agent bundle**:
The inlined, self-contained content of an **Agent** — its `body` (free text, conventionally its system prompt) and every file of every skill in its `skills/` directory, embedded directly in an API response (`GET /api/users/{name}/bundle`) rather than referenced by path. Exists specifically to serve callers without filesystem access to the taipir project directory; a caller that already has such access has no need for it, since reading `<users_dir>/<name>/` directly is simpler. See docs/adr/0022-user-http-api-surface.md.
_Avoid_: Assuming taipir does anything with a bundle beyond returning it — fetching one is the caller's move, not taipir's; producing it is where taipir's passive-store responsibility ends. **Skill install** — that's the filesystem-copy counterpart for callers that already have local access.
