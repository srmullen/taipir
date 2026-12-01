# Issue tracker: Taipir (this repo)

Issues, specs, and work items for this repo live as taipir tasks — this repo
is its own task manager, self-hosted. Everything is a file:

- **Tasks** are markdown files with YAML frontmatter, flat in `taipir/tasks/` (`tasks_dir` in `taipir.toml`), indexed into SQLite by the `taipir` CLI.
- **Boards** are the subdirectories of `taipir/boards/` (`boards_dir`). This repo has one, `main`.
- **Lanes** are the **Lane files** in a board's directory: `taipir/boards/main/<lane>.md` (or `<lane>/lane.md`). A lane exists if and only if its Lane file does. The file's frontmatter sets `order` (column position) and `completed` (whether a task in that lane is finished); its body is the **Lane workflow**, the instructions for using that lane. To see a board's lanes, list its directory or call `GET /api/boards`.

A task names its board and lane in its `board:` and `lane:` frontmatter. Both are optional and taipir never validates them: a task with neither is a normal way to hold work that is on no column, and a misspelt value is accepted silently. `taipir list --unassigned` (or `GET /api/tasks?unassigned=true`) finds every task with no board, no lane, or a board/lane that does not exist.

`taipir/tasks/github-issues/` is an old import that is not part of any board; taipir does not index subdirectories of `tasks_dir`, so ignore it.

## Conventions

- **Create a task**: `taipir create --name <slug> --board main --lane backlog --description "..." [--tags ... --priority ... --assigned-to ...]`. `--board` and `--lane` are recorded as given, not checked. With `--board` and no `--name`, a name is suggested from the board's prefix; with no `--board`, `--name` is required. Pass `--interactive` / `-i` to be prompted for the fields not given as flags.
- **Read a task**: `taipir show <name>`.
- **List / query tasks**: `taipir list` lists every task. Narrow it with `--board <board> --lane <lane> --status <status> --assigned <person> --tags <tag> --priority <p> --parent <name>`, or `--unassigned`.
- **Update a task**: edit the task's frontmatter directly, then `taipir sync <file>` to reindex — or use `PATCH /api/tasks/{name}` against a running `taipir server`, which writes and syncs atomically. Prefer the API for programmatic updates.
- **Move a task**: change its `lane:` (and `board:`, to change boards — the file does not move). Before acting on a task, read its lane's workflow: `taipir lane workflow <lane> --board <board>`.
- **Comment / record conversation**: append markdown to the task body under a `## Comments` heading, then re-sync.
- **Close**: move the task to a `completed` lane of its board — a lane whose Lane file has `completed: true` in its frontmatter (`GET /api/boards` reports the flag for every lane). That flag, not the lane's name, is what makes a task finished: `taipir execute` treats a dependency as done only when its lane is `completed` on its own board. For work that is dropped rather than finished (won't fix / abandoned), move it to the board's lane for dropped work; unless that lane is also marked `completed`, the task still counts as unfinished to anything that depends on it.
- **Labels**: taipir has no native labels field — use the comma-separated `tags` frontmatter field (`--tags` on `create`, or edit directly). See `triage-labels.md` for how the five canonical triage roles map onto tags.

`lane` tracks kanban workflow stage; triage role is orthogonal and lives in
`tags`.

## Pull requests as a triage surface

N/A — taipir has no PR concept.

## When a skill says "publish to the issue tracker"

Create a taipir task: `taipir create --name <slug> --board main --lane backlog ...` (or `POST /api/tasks` with `"board"` and `"lane"` in the body).

## When a skill says "fetch the relevant ticket"

Run `taipir show <name>` (or `GET /api/tasks/{name}`).

## Wayfinding operations

Used by `/wayfinder`. The **map** is a single task with **child** tasks
linked via taipir's native `parent` field.

- **Map**: a task tagged `wayfinder:map`, holding the Notes / Decisions-so-far / Fog body. `taipir create --name <map-slug> --board main --lane <a lane for work under way> --tags wayfinder:map`.
- **Child ticket**: a task with `parent: <map-task-name>` (taipir's native parent-linking field). Tags: `wayfinder:<type>` (`research`/`prototype`/`grilling`/`task`). Once claimed, `assigned-to` is set to the driving dev.
- **Blocking**: taipir's native `depends-on` field (comma-separated task names). A task is unblocked when every task listed in `depends-on` is in a `completed` lane of its own board. A dependency with no lane, or a lane that does not exist, is not complete.
- **Frontier query**: `taipir list --parent <map-name>`, then drop any task that is closed (its lane is a `completed` lane of its board, or it was dropped — see **Close**), whose `depends-on` tasks aren't all in `completed` lanes, or that already has an `assigned-to`; first by creation order wins.
- **Claim**: set `assigned-to` to the session's identity (edit + `taipir sync`, or `PATCH`) — the session's first write.
- **Resolve**: move the child to a `completed` lane of its board, append the answer under `## Comments` on the child, then append a context pointer (gist + link) to the map's Decisions-so-far.
