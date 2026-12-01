---
name: config-hot-reload
description: taipir server should hot-reload taipir.toml (title, lanes, boards, tasks_dir, users_dir) without a restart; db_path stays restart-only.
board: main
lane: done
tags: ready-for-agent
created-at: "2026-08-13"
created-by: seanmullen
assigned-to: imp
priority: medium
---

## Problem Statement

`taipir server` reads `taipir.toml` once, at startup. Any edit to it while the
server is running — adding a lane, adding or renaming a board, changing the
project title, moving `tasks_dir`/`users_dir` — has no effect until the
server is stopped and started again. For a local, always-on dev tool this is
an unnecessary interruption: adjusting a Kanban workflow or fixing a typo in
the project title shouldn't require killing and relaunching the process (and
anyone with the web UI open loses nothing today only because they don't yet
expect config changes to appear — the moment they do expect it, the restart
requirement is a surprise).

## Solution

`taipir server` picks up changes to `taipir.toml` while it keeps running, so
edits to `title`, `lanes`, `boards` (including each board's own `lanes` and
`dir`), `tasks_dir`, and `users_dir` take effect without a restart. `db_path`
is the one deliberate exception — it stays bound to the database connection
opened at startup, so changing it still requires a restart. Detection is
lazy: the server checks whether the resolved `taipir.toml` has changed as
part of handling each incoming request, and reloads only when it has. A
reload that fails to parse or fails validation is logged and discarded — the
server keeps serving the last known-good configuration rather than crashing
or serving a broken one. See `docs/adr/0025-config-hot-reload.md` for the
full decision record, including the alternatives (background poll ticker,
`fsnotify` watcher, crash-on-bad-reload) that were considered and rejected,
and `CONTEXT.md`'s **Config reload** glossary entry for the user-facing
summary.

## User Stories

1. As a developer running `taipir server`, I want editing the `title` field in `taipir.toml` to update the project title returned by the API without restarting the server, so that I can rebrand a project's browser tab live.
2. As a developer running `taipir server`, I want adding a new lane to the default board's `lanes` list to be reflected without a restart, so that I can adjust my Kanban workflow on the fly.
3. As a developer running `taipir server`, I want removing a lane to be reflected without a restart, so that retiring a stage doesn't require downtime.
4. As a developer running `taipir server`, I want renaming a lane to be reflected without a restart, so that fixing a typo in a lane name doesn't require downtime.
5. As a developer running `taipir server`, I want reordering lanes to be reflected without a restart, so that adjusting workflow stage order takes effect immediately.
6. As a developer running `taipir server`, I want marking a lane `hidden` (or un-hiding one) to be reflected without a restart, so that board-view column visibility changes take effect immediately.
7. As a developer running `taipir server`, I want adding a new named board (with its own `dir`/`lanes`/`prefix`) to appear without a restart, so that I can grow a project's board structure while the server keeps running.
8. As a developer running `taipir server`, I want removing a named board to disappear without a restart, so that decommissioning a board doesn't require downtime.
9. As a developer running `taipir server`, I want changing a named board's `lanes` to be reflected without a restart, so that per-board workflow changes take effect immediately.
10. As a developer running `taipir server`, I want changing `tasks_dir` to change where new tasks get created without a restart, so that I can relocate a project's task files while the server stays up.
11. As a developer running `taipir server`, I want changing `users_dir` to change where new users get created without a restart, so that user storage location changes take effect immediately too.
12. As a developer running `taipir server`, I want a `db_path` edit in `taipir.toml` to have no live effect and to still require a restart, so that I understand this one field behaves differently and don't expect the server to reconnect to a different database file mid-session.
13. As a developer running `taipir server`, I want the server to only re-read `taipir.toml` when it has actually changed, not reparse it on every single request regardless, so that hot reload doesn't add meaningful per-request overhead.
14. As a developer running `taipir server` with the web UI open, I want a config change to show up within a few seconds without me doing anything else, so that the UI's existing auto-refresh naturally surfaces the update.
15. As a developer running `taipir server` with no active traffic at all, I want the server to still pick up a config change on the very next request it receives, even after a long idle period, so that a stale config never permanently sticks until I notice and restart.
16. As a developer editing `taipir.toml`, I want a save that produces invalid TOML (a syntax typo) to not crash the running server, so that a mid-edit mistake never takes my server down.
17. As a developer editing `taipir.toml`, I want a save that fails config validation (e.g. a board defined with no `lanes`) to not crash the server and not silently apply a broken config, so that the server keeps serving the last known-good configuration.
18. As a developer editing `taipir.toml`, I want a log line when a reload attempt fails to parse or validate, so that I can tell why my edit didn't take effect.
19. As a developer editing `taipir.toml`, I want a log line when a reload succeeds, so that I have positive confirmation my change was picked up rather than silence either way.
20. As a developer editing `taipir.toml`, I want fixing a previously-broken edit to successfully reload on the next request, so that recovering from a mistake doesn't require a restart either.
21. As a developer running `taipir server` with `--tasks-dir`/`--users-dir` CLI flags set, I want those flags to keep overriding the file's values across every reload, not just at startup, so that my explicit CLI choice isn't silently undone by a later file edit.
22. As a developer running a project whose `taipir.toml` is a pointer file (`project_dir` redirecting to another directory), I want edits to the resolved target directory's real `taipir.toml` to hot-reload normally, so that pointer-based projects get the same live-reload experience as direct ones.
23. As a developer running a project whose `taipir.toml` is a pointer file, I want changing what directory the pointer points to to have no live effect (it stays fixed until restart), so that a rare mid-session re-pointing doesn't produce a surprising mid-flight project switch.
24. As an agent or script issuing concurrent HTTP requests right as a config file changes, I want every in-flight and subsequent request to see one consistent version of the config, never a mix of old and new fields, so a reload can never produce an inconsistent response.
25. As a developer running one-shot CLI commands (`taipir list`, `show`, `build`, etc.), I want their existing behavior of loading config fresh on every invocation to stay exactly as it is today, so this change is additive to `taipir server` only.
26. As a maintainer of this project, I want the hot-reload behavior and its `db_path` exception documented in the domain glossary and recorded as an ADR, so the decision and its rejected alternatives are discoverable later instead of only living in code.

## Implementation Decisions

- **Scope**: `Title`, `Lanes`, `Boards` (each board's own `Dir`/`Lanes`/`Prefix`), `TasksDir`, and `UsersDir` all hot-reload. `DBPath` is explicitly excluded — it stays bound to the database connection opened once at server startup, independent of the config value, so a `db_path` edit has no live effect and still requires a restart.
- **Detection**: no new dependency, no background goroutine or ticker, no filesystem-event watcher. The server's existing single entry point that already wraps every incoming request (today used for CORS headers and request logging) gains a check: stat the resolved `taipir.toml` and compare its modification time against the last one loaded. Reload only happens when the mtime has changed: an unmodified file costs one stat call and nothing else.
- **Reload procedure**: on a detected change, reload config from the resolved project root using the same load-and-resolve sequence the CLI already performs at startup (parse the file, apply defaults, resolve relative paths), then re-apply the `--tasks-dir`/`--users-dir` CLI overrides captured when the server started — those flags keep winning over the file for the entire process lifetime, matching today's startup precedence.
- **Concurrency**: the server holds its current config behind an atomically-swappable reference rather than a plain field, and every read of it goes through an accessor. This guarantees a request never observes a torn/partially-updated config mid-swap — it sees either fully the old version or fully the new one.
- **Failure handling**: a reload attempt that fails to parse or fails config validation (e.g. a board with no `lanes`) is logged and discarded; the server keeps serving the last known-good config. This applies uniformly — no distinction between "syntax error" and "valid TOML but invalid config shape."
- **Pointer files**: when `taipir.toml` is a pointer (`project_dir` redirecting elsewhere), only the resolved target file's mtime is watched after the initial pointer hop at startup. The pointer's target directory itself is fixed for the process's lifetime; re-pointing a project while the server is running is not supported without a restart.
- **Observability**: both a successful reload and a failed reload attempt produce a log line in the existing per-request log stream, so a change taking effect (or failing to) is always visible without guessing.
- **Constructor change**: the server's construction entry point needs to know the resolved `taipir.toml` path (today it only receives an already-loaded config value with no memory of which file it came from), so it has something to stat on each request. This is the one interface change this feature requires.
- **Out of this feature's reach**: nothing about how config is loaded once at CLI startup (for `taipir list`/`show`/`build`/etc., or for the server's own first load) changes — this only adds re-reading on top of that existing path.

## Testing Decisions

Good tests here assert on externally observable behavior — an HTTP response reflecting a changed value, or continuing to reflect the last-good value after a bad edit — never on internal reload-state bookkeeping.

- **Seam**: the server package's existing `httptest`-based tests (the same request-driving helper and response-recorder pattern already used for every handler test in that package, e.g. the project/boards endpoint tests). No new test infrastructure is introduced.
- **Pattern**: write a real `taipir.toml` into a temp directory, construct the server pointed at it, issue a request and assert the baseline value, rewrite the file on disk, issue another request, and assert the response now reflects the change. This exercises the feature exactly the way a real user would experience it — through the HTTP API — rather than through any reload-internal accessor.
- **Coverage**: one such round-trip test per hot-reloadable field or field group (title; a lane added/removed/renamed/reordered/hidden; a board added/removed/changed); a test confirming a `db_path` edit has no live effect; a test confirming an invalid-TOML rewrite leaves the previous good response unchanged (and doesn't error/crash the handler); a test confirming a subsequent valid rewrite after a bad one successfully reloads; a test confirming `--tasks-dir`/`--users-dir` overrides survive a reload (a file rewrite to an overridden field has no effect); a test confirming an unmodified file (same mtime) does not trigger a reload (e.g. by asserting no change is observed across repeated requests with no file rewrite in between).
- **Concurrency**: a test issuing concurrent requests around a config rewrite (e.g. via Go's race detector, `go test -race`, which this repo's test suite should already be run under) to confirm no data race on the swapped config reference.
- **Prior art**: the project's/boards-endpoint tests already construct a server against config values and assert on JSON response shape — this extends that exact pattern to add a file-rewrite step in between two requests, rather than introducing a new way of testing the server.

## Out of Scope

- Live reconnection of the database when `db_path` changes — remains a restart-only change.
- Any filesystem-event-driven watching (`fsnotify` or otherwise) or a background poll ticker independent of request traffic — rejected in `docs/adr/0025-config-hot-reload.md` in favor of the per-request check.
- Re-resolving a pointer file's target directory live — the pointer hop stays fixed for the process's lifetime; moving a project's `project_dir` requires a restart.
- Any change to `taipir.toml`'s schema, its validation rules, or its defaults — this feature only changes *when* the existing load-and-validate logic runs, not what it accepts.
- Any change to one-shot CLI commands (`list`, `show`, `create`, `build`, `sync`, `execute`, `user`, etc.) — they already load config fresh on every invocation and are unaffected.
- The web UI proactively re-fetching project/board data to reflect a changed title or lane set without the user navigating or the existing task-list poll firing. Today's client-side auto-refresh (`docs/adr/0015-board-list-auto-refresh.md`) only polls the tasks endpoint every 5 seconds; whether/how the project title or board list should similarly auto-refresh client-side is a separate, unscoped question this PRD does not answer — it only guarantees the *server* reflects a changed file on its next request.

## Further Notes

- Full architectural rationale, including every rejected alternative and why, lives in `docs/adr/0025-config-hot-reload.md`.
- `CONTEXT.md`'s **Config reload** glossary entry (and the corrected **Project title** entry, which previously stated config was "loaded once... not re-read live") document the user-facing behavior — keep both in sync with this feature's final shape if implementation details shift during build.
- This PRD was produced via a `/grill-with-docs` session that resolved scope, detection mechanism, failure handling, pointer-file behavior, CLI-override precedence, and logging as explicit decisions before any code was written — see that session's ADR for the "why" behind each one.

## Comments

Implemented in full: `Server` now holds config behind `atomic.Pointer[config.Config]`;
a `configReload` type bundles the reload source, a mutex, and the last known-good
modtime, and does a lock-free `os.Stat` + int64 comparison on every request,
only taking the mutex once a change is actually observed (with a double-check
under the lock so concurrent requests racing the same change reload at most
once). `db_path` is excluded exactly as scoped — the store is never touched by
reload. `cmd/root.go`'s `configReloader` (folded into `loadConfigResolved`'s
return, replacing a separate `ResolvedRoot`) reapplies `--tasks-dir`/`--users-dir`/
`--db-path` overrides on every reload, and captures `resolved.Dir` once so a
pointer file's target stays fixed even if the pointer itself is later edited.
A bad edit (invalid TOML or failed validation) is logged and the last-good
config keeps serving; fixing the file recovers on the next request.

`pkg/server/config_reload_test.go` (17 tests) covers title, each lane
variant (added/removed/renamed/reordered/hidden), board added/removed,
tasks_dir/users_dir, db_path exclusion, invalid-TOML keep-last-good and
recovery, unchanged-file skip (via a call-counting fake Reload), concurrent
requests under `-race`, the zero-value-disables-reload escape hatch, and
override-survives-reload observed through the HTTP API. `cmd/root_test.go`
adds 3 tests for `configReloader.Load` directly: override precedence,
file-reflects-when-unset, and the pointer-stays-fixed guarantee. Full suite
(`go build`, `go vet`, `go test ./...`, `go test -race ./pkg/server/...
./cmd/...`) passes. Also manually smoke-tested against the real built
binary: edited a running server's `taipir.toml` title on disk and confirmed
`GET /api/project` reflected the change on the next request with no restart,
plus the expected `config reloaded from ...` log line.

A `/code-review` pass (Standards + Spec axes against this PRD and ADR-0025)
found and fixed: `loadConfigResolved`'s 4-tuple return (Data Clump) collapsed
to 3 by folding `ResolvedRoot` into `configReloader`; `Server`'s three loose
reload-state fields (Primitive Obsession) bundled into `configReload`;
`maybeReload` took a mutex on every request even when nothing changed,
contradicting the PRD's "one stat call and nothing else" — fixed to a
lock-free fast path; missing test coverage for the pointer-file guarantee
and three lane variants (removed/renamed/reordered) — added; the CLI-override
test bypassed the PRD's mandated `pkg/server` httptest seam — added the
HTTP-level version alongside the existing unit test.
