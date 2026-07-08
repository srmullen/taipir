# Taipir

Taipir is a task manager, expressed as Markdown files with an SQLite index built from them, designed to be used by both AI agents and humans.

## Language

**Task**:
A unit of work, stored as a single Markdown file with YAML frontmatter. The file is the source of truth; the SQLite index is a derived, always-rebuildable projection of it.

**Board**:
A named partition of tasks with its own lane list, backed by a subdirectory of `tasks_dir`. A project may have zero named boards — in that case `tasks_dir`/`lanes` at the top of `taipir.toml` act as a single implicit **default board**. Boards are opt-in; adding one never changes the meaning of a project that doesn't use them.
_Avoid_: Project (a board is not the same thing as the outer project/repo it lives in — one tasks repo can hold boards for several projects), Column (a column is a single lane, not the board itself).

**Lane**:
One stage in a board's ordered Kanban-style workflow (e.g. `backlog`, `todo`, `done`). Each board defines its own ordered lane list; lanes are not shared globally across boards.
_Avoid_: Status, column, state — `lane` is the canonical field name in frontmatter and config.

**Default board**:
The implicit, unnamed board defined by the top-level `tasks_dir`/`lanes` fields in `taipir.toml`, as opposed to a named board declared under `[boards.<name>]`.

**Prefix**:
The short string a board suggests as the first part of a generated task name (`<prefix>-<n>`). Defaults to the board's directory name; overridable per board. A suggestion only — task names are never validated against it.
