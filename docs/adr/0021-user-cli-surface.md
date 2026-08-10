# User management gets a nested `taipir user` command group; `build` gains users, `sync` gets a per-entity twin

With User's file layout, assignment semantics, and SQLite store all decided (docs/adr/0018, 0019, 0020), the CLI needed a shape.

Every existing taipir command is a flat top-level verb (`init`, `build`, `sync`, `list`, `show`, `create`, `server`, `config`, `version`, `execute`) — there's never been a nested command group, because there's only ever been one entity to manage. User management uses a nested `taipir user <verb>` group instead of extending the existing `create`/`list`/`show` with a `--kind` flag: User is a genuinely second top-level noun in the domain now, not a variant of Task (different fields entirely — no lane, no depends-on), and overloading `taipir create` to sometimes mean "create a user" via a flag would conflate two different entities behind one command for no real gain. The flat style wasn't a rejection of nesting; it was simply what one entity looks like.

`taipir build` — the single "the project's derived index is stale or missing, recreate it fully" command — is extended to walk `users_dir` and rebuild the `users` table in the same pass, rather than gaining a separate `taipir user build`. Splitting that into two commands the operator has to remember to *both* run would risk a silently stale or half-rebuilt index; with `users` and `tasks` sharing one SQLite connection (docs/adr/0020-user-sqlite-store.md), "rebuild everything" should stay one command.

`sync`, by contrast, gets `taipir user sync <file>` as a twin to (not a merge into) the existing `taipir sync <file>`. Unlike `build`, `sync` is inherently per-file and per-entity — one invocation parses one file and upserts one row of one table — so it doesn't generalize the way a full rebuild does, and instead follows the same per-entity pattern as `create`/`list`/`show` living under the `user` group.

No `taipir user update` exists. Task — the only other entity in this system — has never had an `update` command; edits go through hand-editing the `.md` file plus `sync`, or (once it exists) `PATCH /api/users/{name}`. Nothing about User's situation (fewer fields than Task) justifies giving it stricter tooling than the entity it's modeled after.

`taipir user create` writes only frontmatter — `name`, `kind` (required, `human`|`agent`), `description`, `created-by` (defaults to the current OS user, matching `taipir create`) — and leaves `user.md`'s body empty. This mirrors Task exactly: `taipir create` has never set `Task.BodyMD` via any flag or prompt, and a system prompt is exactly the kind of longer-form free text a single-line prompt (the only interactive-input pattern this CLI has, via `bufio.Reader.ReadString('\n')`) handles badly. The system prompt is written by hand-editing `user.md` after creation, then `taipir user sync`. `--kind` gets a numbered-list interactive prompt when omitted, mirroring `promptLane`'s treatment of another small fixed vocabulary.

For agent-kind users, `taipir user create` does not scaffold an empty `skills/` subdirectory. An empty directory carries no information and isn't even reliably preserved by git without a placeholder file; `skills/` is created (by whatever process ends up adding an agent's first skill — out of scope here) at the point it actually has content.

`taipir user list` runs `QueryAll()` and applies an in-memory `--kind` filter via a minimal `user.Filter{Kind}` (mirroring `task.Filter`), consistent with docs/adr/0020's decision not to add a dedicated `QueryByKind` to the store layer. Output columns: `NAME  KIND  DESCRIPTION  CREATED-BY`. `taipir user show <name>` runs `QueryByName` and prints each non-empty field line by line like `taipir show`, plus — for an agent — whether `skills/` exists and how many entries it has, computed live via a directory read rather than stored.

## Considered Options

- A `--kind`/`--user` flag extending the existing `create`/`list`/`show` — rejected: conflates two structurally different entities behind one command; User isn't a variant of Task.
- Flat hyphenated commands (`taipir user-create`, `taipir user-list`, ...) — rejected: technically flat like today's commands, but User is genuinely a second noun in the domain; a noun-then-verb group (`taipir user create`) reads better, especially at the `--help` level, than five more entries flattened in alongside the task verbs.
- A separate `taipir user build` instead of extending `taipir build` — rejected: fragments "rebuild the project's index" into two commands sharing one underlying SQLite connection/schema, risking a silently stale half of the index if only one is run.
- Merging `sync`'s logic into a single polymorphic command that detects file type — rejected: `sync` already exists as a simple, explicit, one-entity-at-a-time command (`task.ParseFile` → `store.Upsert`); a twin under `user` keeps that simplicity rather than adding path/content sniffing to guess entity type.
- A `taipir user update` command — rejected: no precedent on the Task side; adding it here would make the newer, simpler entity more heavily tooled than the one it's modeled after.
- `--system-prompt` flag or multi-line interactive prompt for the system prompt at creation time — rejected: Task has never set body content via `create`; a single-line prompt handles long free text badly, and hand-editing (or an actual editor) is a better tool for drafting a system prompt than a CLI prompt regardless.
- Scaffolding an empty `skills/` directory on agent creation — rejected: carries no information, isn't reliably preserved by git without a placeholder, and can be created exactly when the first skill is actually added.

## Status

accepted
