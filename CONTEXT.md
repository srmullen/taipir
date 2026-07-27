# Taipir

Taipir is a task manager, expressed as Markdown files with an SQLite index built from them, designed to be used by both AI agents and humans.

## Language

**Task**:
A unit of work, stored as a single Markdown file with YAML frontmatter. The file is the source of truth; the SQLite index is a derived, always-rebuildable projection of it.

**Write path**:
The required sequence for any mutating operation on a task: write the `.md` file first, then sync it to the SQLite index (`store.Upsert()`/`store.Delete()`). Centralized in `pkg/writepath` (`Create`, `Update`) so the invariant isn't duplicated per call site. If the sync half fails, the file is still the source of truth — see docs/adr/0007-write-path-rollback-asymmetry.md for why `Create` rolls the file back on a failed sync and `Update` deliberately does not.

**Project**:
The taipir workspace — config, `tasks_dir`, `db_path`, and boards — rooted at the directory containing a real (non-pointer) `taipir.toml`. Resolved by walking up from the current directory (or `--root`) until a `taipir.toml` is found, following one **pointer** if the file found is one.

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
