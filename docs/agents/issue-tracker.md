# Issue tracker: Taipir (this repo)

Issues, specs, and work items for this repo live as taipir tasks — this repo
is its own task manager, self-hosted. Tasks are markdown files with YAML
frontmatter under `taipir/tasks/` (`tasks_dir` in `taipir.toml`), indexed into SQLite by the `taipir` CLI.

## Conventions

- **Create a task**: `taipir create --name <slug> --lane backlog --description "..." [--tags ... --priority ... --assigned-to ...]`. Fields not given as flags fall back to defaults (the name is auto-suggested); pass `--interactive` / `-i` to be prompted for them instead.
- **Read a task**: `taipir show <name>`.
- **List / query tasks**: `taipir list --lane <lane> --status <status> --assigned <person> --tags <tag> --priority <p> --parent <name>`.
- **Update a task**: edit the task's frontmatter directly, then `taipir sync <file>` to reindex — or use `PATCH /api/tasks/{name}` against a running `taipir server`, which writes and syncs atomically. Prefer the API for programmatic updates.
- **Comment / record conversation**: append markdown to the task body under a `## Comments` heading, then re-sync.
- **Close**: move `lane` to `done` (resolved) or `cancelled` (won't fix / abandoned).
- **Labels**: taipir has no native labels field — use the comma-separated `tags` frontmatter field (`--tags` on `create`, or edit directly). See `triage-labels.md` for how the five canonical triage roles map onto tags.

Default lanes are `backlog, todo, in-progress, review, done, cancelled`
(configurable in `taipir.toml`). `lane` tracks kanban workflow stage; triage
role is orthogonal and lives in `tags`.

## Pull requests as a triage surface

N/A — taipir has no PR concept.

## When a skill says "publish to the issue tracker"

Create a taipir task: `taipir create --name <slug> --lane backlog ...` (or `POST /api/tasks`).

## When a skill says "fetch the relevant ticket"

Run `taipir show <name>` (or `GET /api/tasks/{name}`).

## Wayfinding operations

Used by `/wayfinder`. The **map** is a single task with **child** tasks
linked via taipir's native `parent` field.

- **Map**: a task tagged `wayfinder:map`, holding the Notes / Decisions-so-far / Fog body. `taipir create --name <map-slug> --lane in-progress --tags wayfinder:map`.
- **Child ticket**: a task with `parent: <map-task-name>` (taipir's native parent-linking field). Tags: `wayfinder:<type>` (`research`/`prototype`/`grilling`/`task`). Once claimed, `assigned-to` is set to the driving dev.
- **Blocking**: taipir's native `depends-on` field (comma-separated task names). A task is unblocked when every task listed in `depends-on` has reached a completed lane (`done`, or another lane your `taipir.toml` treats as terminal).
- **Frontier query**: `taipir list --parent <map-name>`, then drop any task whose lane is `done`/`cancelled`, whose `depends-on` tasks aren't all complete, or that already has an `assigned-to`; first by creation order wins.
- **Claim**: set `assigned-to` to the session's identity (edit + `taipir sync`, or `PATCH`) — the session's first write.
- **Resolve**: move `lane` to `done`, append the answer under `## Comments` on the child, then append a context pointer (gist + link) to the map's Decisions-so-far.
