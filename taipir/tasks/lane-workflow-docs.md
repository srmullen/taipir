---
name: lane-workflow-docs
description: Attach filesystem-convention workflow docs to lanes, serve them read-only, and ship a portable execution skill so agents discover and follow them
board: main
lane: done
tags: ready-for-agent, prd
created-at: "2026-08-14"
created-by: Claude (grilling session)
---

## Problem Statement

A Lane today is just a named stage with an order and a hidden flag — nothing about it says what's supposed to happen there. When a task lands in a lane, there's no attached guidance on what "done with this stage" looks like, what a task's tags imply while it sits there, or when/how it should move to the next lane. That knowledge only lives in people's heads or in hand-maintained docs living outside taipir entirely (this repo's own `docs/agents/issue-tracker.md` is exactly that kind of doc). Agents acting on taipir tasks are worse off still: they can see a task's current lane, but taipir gives them no way to discover what that lane expects of them, and no consistent way to even know to look.

## Solution

A Lane can have an attached **Lane workflow**: a markdown document describing how that specific board's lane is meant to be used. It's discovered by filesystem convention (no new config field), lives at `<board-dir>/workflows/<lane-name>.md`, and is read-only through taipir — hand-edited and committed like `taipir.toml` itself. It's served read-only via a new HTTP endpoint and CLI command, and the web UI can display it. To close the loop on discovery — the open question this design started from — taipir ships a single, project-wide **Execution skill** that any agent runtime can install: an instruction to fetch and follow the current task's lane workflow before acting. Taipir remains a passive store throughout: it never notices a task entering a lane or pushes anything at an agent: an agent following the Execution skill is what does the noticing.

See docs/adr/0026-lane-workflow-docs.md for the full decision record, and CONTEXT.md's **Lane workflow** and **Execution skill** glossary entries.

## User Stories

1. As a project maintainer, I want to attach a markdown workflow doc to a specific lane on a specific board, so that I can document entry/exit conditions, tag-triggered behavior, and hand-off rules for that stage without touching `taipir.toml`.
2. As a project maintainer, I want the workflow doc to be a plain file I hand-edit and commit, so that authoring it fits the same git-based workflow I already use for task files and `taipir.toml`.
3. As a project maintainer, I want two boards that both happen to have a lane named `review` to be able to carry independent workflow docs (or have only one of them carry one at all), so that lane workflows don't leak meaning across unrelated boards.
4. As a project maintainer, I want the default (unnamed) board's lane workflows to live under `<tasks_dir>/workflows/<lane-name>.md`, so that projects with no named boards still get the feature without any extra configuration.
5. As a project maintainer, I want a hidden lane to be able to carry a workflow doc exactly like a visible one, so that backlog/done-pool lanes can document their own conventions too.
6. As a project maintainer, I want a lane with no workflow file to behave exactly as it does today (no error, no warning, nothing required), so that adopting this feature is fully opt-in per lane.
7. As an agent with only HTTP access to a running `taipir server`, I want to fetch a given board+lane's workflow content over the API, so that I can read and follow it without filesystem access to the taipir project directory.
8. As an agent (or any API caller), I want `GET /api/lanes/{name}/workflow?board=<board>` to return a 404 when no workflow file exists for that board+lane, so that "no workflow" is a plain, unambiguous response rather than an empty body or a 200 with null content.
9. As an agent (or any API caller), I want a request for a lane or board that isn't configured at all to be rejected distinctly from "workflow doesn't exist," so that I can tell a typo'd board/lane apart from a lane that's simply undocumented.
10. As an agent (or any caller) with local filesystem access to the taipir project directory, I want to be able to just read `<board-dir>/workflows/<lane-name>.md` directly instead of going through the API, so that the API isn't the only way to get at the content.
11. As a developer using the `taipir` CLI, I want `taipir lane workflow <lane-name> [--board <board>]` to print a lane's workflow content to stdout, so that I can read it the same way I already use `taipir show <name>` for tasks.
12. As a developer using the CLI, I want `taipir lane workflow` to fail clearly (non-zero exit, clear message) when the named lane has no workflow doc, so that scripting around it is straightforward.
13. As a web UI user browsing the board view, I want to see an indicator on a lane/column that has a workflow doc attached, so that I know there's guidance to read before I need to go looking for it.
14. As a web UI user, I want to click into a lane's workflow and see it rendered as formatted markdown (not raw text), so that it's as readable as a task's body already is on the task detail page.
15. As a web UI user, I want lanes with no workflow doc to show no such affordance at all, so that the board view doesn't get cluttered with dead links.
16. As a project maintainer bootstrapping a new taipir project, I want `taipir init` to scaffold a canonical Execution skill file into my project automatically, so that agent pickup of lane workflows works without me having to author anything myself.
17. As a project maintainer, I want the canonical Execution skill to live in a taipir-owned location (not written directly into `.claude/skills/` or any other runtime-specific directory), so that `taipir init` doesn't assume which agent runtime I'm using.
18. As a project maintainer using Claude Code (or another skill-shaped agent runtime), I want a single command to project the canonical Execution skill into my runtime's own skill directory, so that wiring it up takes one command instead of a manual copy.
19. As a project maintainer supporting more than one agent runtime on the same project, I want to be able to run the install command multiple times with different targets, so that every runtime I use gets the same Execution skill.
20. As an agent that has the Execution skill installed, I want it to tell me, before I act on a task, to determine the task's board and lane and fetch that lane's workflow (via the API or CLI), so that I follow project-specific process instead of guessing.
21. As an agent following the Execution skill, I want the skill to tell me what to do when a lane has no workflow doc (proceed with no extra process), so that the absence of a workflow doesn't leave me stuck.
22. As a project maintainer, I want the Execution skill's content to be generic and project-agnostic (no hardcoded task/lane names), so that the same scaffolded file works unmodified for any taipir project.
23. As a developer reading `GET /api/boards`, I want each lane's JSON representation to include a cheap `has_workflow` boolean, so that I (or the web UI) can decide whether to fetch the workflow without guessing or eating a 404.
24. As a developer, I want `has_workflow` to reflect a real, current file-existence check (not a cached or stale value), so that adding or removing a workflow file on disk is immediately visible without a rebuild step.
25. As a maintainer of `pkg/laneworkflow`, I want its core functions (`Read`, `Exists`) to take an already-resolved board directory rather than a `Config`, so that they're trivially unit-testable against a `t.TempDir()` with no server or CLI scaffolding involved — mirroring how `pkg/server/bundle.go`'s `loadSkills` is already structured.

## Implementation Decisions

- **New package `pkg/laneworkflow`** is the single shared seam between the HTTP handler and the CLI command, mirroring how `pkg/writepath` is already shared between `cmd/` and `pkg/server`, and mirroring the shape of `pkg/server/bundle.go`'s `loadSkills(skillsDir string)` (a pure function over an already-resolved directory, no `Config` coupling):
  - `Read(boardDir, lane string) (content string, ok bool, err error)` — reads `<boardDir>/workflows/<lane>.md`; `ok=false, err=nil` when the file doesn't exist; a real read error is returned distinctly.
  - `Exists(boardDir, lane string) bool` — cheap `os.Stat`-based existence check, used to compute `has_workflow`; does not read file content.
- **Storage convention**: `<board-dir>/workflows/<lane-name>.md`. For the default (unnamed) board, `board-dir` is `tasks_dir`, so the path is `<tasks_dir>/workflows/<lane-name>.md`. No new `taipir.toml` field. Not indexed in SQLite — read from disk on every request, same as the Agent bundle endpoint. `workflows/` is a subdirectory, and `parseFlatDir` (`pkg/task/task.go`) already skips directory entries when scanning a board dir for task files, so no change is needed there for task discovery to keep ignoring it.
- **Scope**: per-board lane, per docs/adr/0026. A workflow's identity is the pair (board, lane name), not lane name alone.
- **HTTP endpoint**: `GET /api/lanes/{name}/workflow?board=<board>` (query param, matching the existing `?board=` convention already used by `GET /api/tasks`). Resolves the board via the existing `Config.ResolveBoard`/`Config.LaneDetails`; a board that doesn't exist or a lane not present in that board's lane list is a 400; a valid board+lane with no workflow file is a 404; success is 200 with a small JSON body (name, board, content). Read-only — no `PUT`/`PATCH` on this endpoint.
- **`laneResponse`** (`pkg/server/types.go`, used by `GET /api/boards`) gains `has_workflow bool`, computed via `laneworkflow.Exists` at response-build time for each lane.
- **CLI**: new `taipir lane` command group (`cmd/lane.go`), first command `taipir lane workflow <lane-name> [--board <board>]`. Resolves the board the same way other CLI commands already do (project config + `--board`/global flags), calls `laneworkflow.Read` directly — no HTTP round-trip, consistent with `taipir show` operating directly against the filesystem/store rather than through `taipir server`. Prints raw markdown content to stdout; exits non-zero with a clear error when no workflow file exists for that board+lane.
- **Web UI**: board view gains a per-lane/column affordance (e.g. a small icon or "View workflow" link) shown only when that lane's `has_workflow` is `true` (from `GET /api/boards`). Selecting it fetches `GET /api/lanes/{name}/workflow?board=` and renders the content read-only, reusing the existing `marked` + `DOMPurify` rendering pipeline already used for task bodies on `TaskPage.svelte` (no new markdown-rendering dependency). No editor — this is a view-only surface, matching the filesystem-only edit decision.
- **No write path** for Lane workflow content anywhere in this PRD: no `PUT`/`PATCH` HTTP endpoint, no CLI edit/create command, no web UI editor. Authoring is entirely "hand-edit the file, commit it."
- **Execution skill**: canonical copy scaffolded by `taipir init` at a taipir-owned path, `.taipir/skill/SKILL.md`, alongside the config/tasks-dir/`.gitignore` scaffolding `taipir init` already performs (`cmd/init.go`). Content is a fixed, project-agnostic `SKILL.md`-shaped document (shaped like a Claude Code skill for portability, without assuming Claude Code is the runtime) instructing an agent: before acting on a task, determine its board and lane, fetch that lane's workflow (via the HTTP endpoint or `taipir lane workflow`), and follow it if present; proceed normally if the lane has no workflow.
- **`taipir skill install --target <dir>`** (new `cmd/skill.go`): copies `.taipir/skill/SKILL.md`'s content into `<dir>/<skill-name>/SKILL.md` (a subdirectory containing `SKILL.md`, matching the shape a Claude Code-style skill directory expects). Copies rather than symlinks, for portability across filesystems that don't support symlinks reliably. `--target` is required (no implicit default runtime is assumed); running it again with a different `--target` re-projects the same canonical content into a second runtime's skill directory.
- **Boundary reaffirmed**: taipir does not detect a task entering a lane, does not notify or dispatch an agent, and adds no event/webhook mechanism. Discovery is entirely the Execution skill's job, run by whatever already invokes the agent — consistent with the existing Agent/User boundary (docs/adr/0018, 0022).

## Testing Decisions

- Tests should exercise observable behavior — file content in, JSON/stdout out, or HTTP status codes — not internal call sequencing. A good test for this feature writes a workflow `.md` file (or doesn't) into a `t.TempDir()`-based board layout and asserts on what `Read`/`Exists`/the handler/the CLI command produce, the same style `pkg/server/bundle_test.go` already uses for `loadSkills`.
- `pkg/laneworkflow`: the primary, most thorough test target. Cover: file present → correct content; file absent → `ok=false, err=nil`; nested/default-board-style directory layouts; `Exists` true/false matching `Read`'s `ok`. No HTTP or CLI involved in these tests, mirroring `pkg/server/bundle_test.go`'s tests of `loadSkills`/`loadSkillFiles` in isolation from `TestHandleGetUserBundle_*`.
- `pkg/server`: thin handler-level tests for `GET /api/lanes/{name}/workflow` — happy path (200 + content), missing workflow file (404), unconfigured board (400), lane not in that board's lane list (400), default-board case (no `?board=`). Mirrors the split already present for the bundle endpoint (`TestHandleGetUserBundle_noSkillsYet`, `_notFound`, `_humanKindRejected` in `pkg/server/server_test.go`) — wiring/status-code tests here, content-shape tests already covered at the `pkg/laneworkflow` level.
- `pkg/server`: `GET /api/boards` gains a test asserting `has_workflow` is `true`/`false` correctly per lane, following the existing `boardResponse`/`laneResponse` test pattern (`pkg/server/types_test.go` if lane/board shape is tested there, or `server_test.go` alongside the existing boards-endpoint test).
- `cmd/`: `cmd/lane_test.go` for `taipir lane workflow` — content printed on success, non-zero exit and clear stderr/error on a missing workflow file, `--board` flag correctly targeting a named board vs. the default board. Follows the pattern of `cmd/show_test.go`/`cmd/user_test.go` (build a temp project directory, run the command via its `Execute`, assert on output).
- `cmd/init_test.go` gains a case asserting `taipir init` scaffolds `.taipir/skill/SKILL.md` with non-empty, expected content, following the existing pattern there (e.g. `TestInitCmd_Default`, `TestInitCmd_AppendsToExistingGitignore`) of asserting on files present after `Execute()`.
- `cmd/skill_test.go` (new) for `taipir skill install --target <dir>`: asserts the target directory ends up containing `<target>/<skill-name>/SKILL.md` with content matching the canonical `.taipir/skill/SKILL.md`; missing `--target` is a clear usage error; running it twice with different targets doesn't disturb the first target's copy.
- Web UI: no new automated test framework introduced. If this repo has any existing Svelte component tests for board/lane rendering, extend them for the `has_workflow` affordance the same way; otherwise this surface is verified manually against a running `taipir server` (per this repo's CLAUDE.md guidance to test UI changes live in a browser before calling them done), not blocked on a new test harness.

## Out of Scope

- Any write path for Lane workflow content through taipir (web UI editor, `PUT`/`PATCH` endpoint, CLI create/edit command). Filesystem-only editing for now.
- Workflow docs shared by lane name across boards. Strictly per-(board, lane).
- Bundled/multi-file workflow docs (a `workflows/<lane-name>/` directory with supporting resources, mirroring Agent `skills/<name>/`). A single flat file only.
- Any active notification, event, or webhook when a task enters a lane. Taipir stays a passive store; pickup is the Execution skill's job, run by whatever already invokes the agent.
- Validation, warnings, or `taipir build`-time checks related to workflow files (e.g. warning about an empty or malformed workflow doc). There's no reference field to validate against, unlike `assigned-to`/`parent`/`depends-on`.
- SQLite indexing of workflow content or metadata.
- Auto-detecting a sensible default `--target` for `taipir skill install` (e.g. detecting `.claude/skills` if present). `--target` is required in this PRD.
- Authoring the actual prose content of individual projects' Lane workflow docs — this PRD ships the mechanism, not example workflow docs for taipir's own lanes.

## Further Notes

- docs/adr/0026-lane-workflow-docs.md is the authoritative decision record for this feature; this PRD should be read alongside it, not as a replacement.
- CONTEXT.md already carries the **Lane workflow** and **Execution skill** glossary entries this PRD relies on.
- The Execution skill's exact prose content (what the `SKILL.md` file actually says) is an implementation detail left to whoever picks this up, constrained only by user stories 20–22 above (generic, project-agnostic, tells the agent what to do when no workflow exists).
