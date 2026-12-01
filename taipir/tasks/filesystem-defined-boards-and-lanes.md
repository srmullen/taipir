---
name: filesystem-defined-boards-and-lanes
description: 'Spec: boards and lanes are defined by the filesystem; a task''s board and lane are optional, unvalidated references (ADR 0028).'
board: main
lane: done
tags: spec,ready-for-agent
created-at: "2026-10-12"
created-by: seanmullen
---

Decision record: docs/adr/0028-filesystem-defined-boards-and-lanes.md. Vocabulary: GLOSSARY.md (**Board**, **Lane**, **Lane file**, **Lane workflow**, **Prefix**, **Config reload**).

## Problem Statement

Boards and lanes are the only taipir entities I still have to declare in `taipir.toml`. Tasks, users and agent skills are already files and directories, so adding a board or a lane is the odd case where I edit a config file instead of the tree.

Because a lane is a config entry and its workflow doc is an optional side file, most lanes end up with nothing describing how they are meant to be used. Agents following the **Execution skill** then have no instructions for those lanes.

Tasks are tied to their board by directory, so moving a task between boards is a file move, and a task cannot exist without a board. Every task must also have a lane, so holding a backlog or a pool of finished work means creating lanes (and hiding them) purely as storage.

## Solution

Every entity is defined by the filesystem. `taipir.toml` keeps only `title`, `db_path` and the locations of the entity directories (`tasks_dir`, `boards_dir`, `users_dir`).

```
<tasks_dir>/<task>.md                  # optional board: and lane: in frontmatter
<boards_dir>/<board>/board.md          # optional: prefix + description
<boards_dir>/<board>/<lane>.md         # flat Lane file
<boards_dir>/<board>/<lane>/lane.md    # directory Lane file, with room for sibling files
<users_dir>/<name>/user.md             # unchanged
```

Adding a board is adding a directory. Adding a lane is adding a **Lane file**, whose body is the **Lane workflow**, so every lane has a place for its description. A task names its board and lane in frontmatter; both are optional and taipir never validates them. Tasks with no board or lane are a normal way to hold backlog or finished work, and are found through an "all tasks" view and an unassigned filter. Existing projects move over with a one-shot `taipir migrate`.

## User Stories

Boards

1. As a project owner, I want every subdirectory of `boards_dir` to be a board, so that adding a board is `mkdir`.
2. As a project owner, I want to set `boards_dir` in `taipir.toml`, so that I choose where boards live.
3. As a project owner, I want the board's name to be its directory name, so that there is no second place to name it.
4. As a project owner, I want an optional `board.md` holding the board's **Prefix** and a description, so that a board can be documented and its prefix overridden without `taipir.toml`.
5. As a project owner, I want a board with no `board.md` to work, with its prefix defaulting to the directory name, so that the file is never required.
6. As a project owner, I want a board directory to be allowed to contain non-lane subdirectories (for example shared scripts), so that I can keep board-wide files there.
7. As a project owner, I want a project with zero boards to be valid, so that I can use taipir as a plain task list.
8. As a user, I want there to be no implicit default board, so that "no board" means exactly that.

Lanes

9. As a project owner, I want a `<lane>.md` file in a board directory to define a lane, so that adding a lane is adding a file.
10. As a project owner, I want a `<lane>/lane.md` file to define a lane too, so that a lane can keep scripts and other files beside its definition.
11. As a project owner, I want a subdirectory without `lane.md` not to be a lane, so that only described directories become columns.
12. As a project owner, I want the directory form to win when both forms exist for one lane name, so that promoting a flat lane to a directory is safe even if I forget the old file.
13. As a project owner, I want `board.md` never to be read as a lane, so that the board's own file cannot become a column.
14. As a project owner, I want an empty Lane file to still define a lane, so that `touch` is enough to create one.
15. As a project owner, I want to set `order` in a Lane file's frontmatter, so that I control column position.
16. As a project owner, I want lanes without `order` to appear after ordered lanes, alphabetically, so that a new lane shows up without configuration.
17. As a project owner, I want lanes with equal `order` to be sorted by name, so that ordering is deterministic.
18. As a project owner, I want to mark a lane `completed: true`, so that taipir knows tasks in it are finished.
19. As a project owner, I want `completed` to default to false, so that nothing is treated as finished by accident.
20. As a project owner, I want each board's lanes to be independent of other boards', so that two boards can both have a `review` lane with different workflows.
21. As a user, I want every lane rendered as a column, so that there is no hidden-lane concept to reason about.

Lane workflow

22. As an agent, I want `taipir lane workflow <lane> --board <board>` to return the body of the Lane file, so that I can follow the lane's instructions.
23. As a remote agent, I want `GET /api/lanes/{name}/workflow?board=<board>` to return the same body, so that I do not need filesystem access.
24. As an agent, I want the workflow returned without the Lane file's frontmatter, so that I read instructions and not settings.
25. As an agent, I want an empty workflow to be returned as empty content for a lane that exists, and a not-found result for a lane that does not, so that I can tell the two apart.
26. As a project owner, I want taipir to ignore a lane directory's other files, so that I can put anything there.

Tasks

27. As a user, I want all tasks stored flat in `tasks_dir`, so that a task's path never changes when it moves boards.
28. As a user, I want a task to name its board in an optional `board:` frontmatter field, so that moving it between boards is an edit.
29. As a user, I want `lane:` to be optional, so that a task can exist without being placed in a column.
30. As a user, I want a task with no board and no lane to be valid, so that I can hold backlog or finished work without creating lanes for it.
31. As a user, I want a task with a board but no lane to be valid, so that I can attach it to a board before placing it.
32. As a user, I want a task with a lane but no board to be valid, so that taipir does not reject what I wrote.
33. As a user, I want taipir to accept a `board:` or `lane:` value that matches nothing, on create and update through the CLI and API, so that taipir never assumes what I meant.
34. As a user, I want `taipir build` and `taipir sync` to produce no errors or warnings for missing, unset or unknown board and lane values, so that the index always builds.
35. As a user, I want changing a task's board to leave its `lane:` untouched, so that taipir changes only what I asked for.
36. As a user, I want a task whose lane file was deleted to keep its `lane:` value, so that restoring the file restores the task's place.
37. As a user, I want `taipir create --board <board>` to suggest a name from that board's prefix, so that naming stays convenient.
38. As a user, I want `taipir create` with no board to require a name, so that no prefix is invented.
39. As a user, I want the interactive create flow to let me skip board and lane, so that optional fields are optional there too.
40. As a user, I want task names to stay globally unique, so that links and paths keep working in one flat directory.

Viewing

41. As a user, I want `taipir list` with no board filter to list every task, so that nothing is hidden by default.
42. As a user, I want `GET /api/tasks` with no `board` parameter to return every task, so that API clients get the same behaviour.
43. As a user, I want to filter by board and by lane as today, so that board views still work.
44. As a user, I want an unassigned filter (`taipir list --unassigned`, `GET /api/tasks?unassigned=true`), so that I can find tasks that are on no column.
45. As a user, I want the unassigned filter to include tasks with no board, tasks with no lane, and tasks whose board or lane does not exist, so that orphans and typos are findable.
46. As a web user, I want an "All tasks" scope in the list view, so that I can see every task regardless of board.
47. As a web user, I want an unassigned filter in the list view, so that I can find orphaned tasks from the browser.
48. As a web user, I want the board view to show one column per lane, in lane order, so that the board matches the directory.
49. As a web user, I want the board switcher to list only real boards, so that there is no unnamed default entry.
50. As a web user, I want the task page to let me clear a task's board or lane, so that I can move a task off the board.
51. As a web user, I want the task page's lane selector to offer the task's board's lanes while still showing a current value that matches none of them, so that a dangling value is visible and not silently replaced.
52. As an API client, I want `GET /api/boards` to return each board's name, prefix, description and ordered lanes with their `completed` flag, so that I can render boards without reading files.

Completion and execution

53. As a user of `taipir execute`, I want a dependency to count as complete when its lane is marked `completed` on its own board, so that blocker checks do not depend on lane names.
54. As a user of `taipir execute`, I want a dependency with no lane, or a lane that does not exist, to count as not complete, so that the rule is simple and predictable.
55. As a user of `taipir execute`, I want a successfully executed task moved to its board's first `completed` lane, so that execution still finishes tasks.
56. As a user of `taipir execute`, I want the task's lane left unchanged when its board has no `completed` lane or it has no board, so that taipir does not guess.

Live behaviour

57. As a server operator, I want a new board directory or Lane file to appear on the next request, so that I never restart the server for board changes.
58. As a server operator, I want edits to a Lane file's `order`, `completed` or body to appear on the next request, so that tuning a board is immediate.
59. As a server operator, I want `title`, `tasks_dir`, `boards_dir` and `users_dir` to keep hot-reloading from `taipir.toml`, so that **Config reload** still works.

Init

60. As a new user, I want `taipir init` to create `taipir.toml`, `tasks_dir`, `boards_dir` and `users_dir`, so that a project is usable immediately.
61. As a new user, I want `init` to create one board, named by a flag that defaults to `main`, so that I have somewhere to put tasks.
62. As a new user, I want that board to have a single `todo` lane whose workflow explains that lanes are files and how to add ones specific to my project, so that the board teaches me how to shape it.
63. As a new user, I want `init` to create a seed task in that lane asking me to define the project's lanes and write their workflows, so that the first task on the board is shaping the board.
64. As a new user, I want the generated `taipir.toml` to contain no `lanes` or `[boards]` keys, so that it shows the current model.

Migration

65. As an existing user, I want taipir to refuse a `taipir.toml` containing `lanes` or `[boards]` with an error that names `taipir migrate`, so that I am never left with a half-working project.
66. As an existing user, I want `taipir migrate` itself to run against a legacy `taipir.toml`, so that the refusal does not block the fix.
67. As an existing user, I want `migrate` to require a flag naming the board that receives the old default board's tasks whenever such tasks exist, so that no name is invented for me.
68. As an existing user, I want `migrate` to create a board directory for the old default board and each named board, so that every old board survives.
69. As an existing user, I want each old lane to become a Lane file whose `order` preserves the old list order, so that my columns look the same.
70. As an existing user, I want an existing `workflows/<lane>.md` to become the body of that lane's Lane file, so that I keep what I wrote.
71. As an existing user, I want lanes that had no workflow doc to get empty Lane files, so that no lane disappears.
72. As an existing user, I want lanes that were `hidden` to become ordinary lanes, so that no task loses its lane.
73. As an existing user, I want `completed: true` written into every lane the old heuristic treated as done, so that `execute` behaves the same after migrating.
74. As an existing user, I want every task moved into the flat `tasks_dir` with `board:` set to its old board, so that board membership is preserved.
75. As an existing user, I want a per-board `prefix` override carried into that board's `board.md`, so that name suggestions do not change.
76. As an existing user, I want `lanes` and `[boards]` removed from `taipir.toml` and `boards_dir` added, so that the config loads afterwards.
77. As an existing user, I want `migrate` to rebuild the index when it finishes, so that the project works straight away.
78. As an existing user, I want `migrate` to refuse to run on a project that is already in the new layout, so that running it twice does no harm.
79. As an existing user whose `taipir.toml` is a **Pointer**, I want `migrate` to operate on the resolved project, so that pointers keep working.

Documentation

80. As a contributor, I want `CLAUDE.md`, `README.md`, the issue-tracker doc and the shipped **Execution skill** text updated to the new layout, so that agents are not told about lanes in `taipir.toml`.
81. As this repo's maintainer, I want this repo's own `taipir/` project migrated, so that taipir dogfoods the new layout.

## Implementation Decisions

- **Config**: remove `lanes`, the `[boards]` table, per-board `dir`, and the default lanes list. Add `boards_dir` (default `boards`), resolved relative to the project root like `tasks_dir`. Loading a file that contains `lanes` or `boards` fails with an error naming `taipir migrate`. Add a `--boards-dir` global flag alongside `--tasks-dir`/`--users-dir`, with the same override-wins-on-reload behaviour.
- **Boards module (deep module, replaces the lane-workflow package)**: one package owns reading `boards_dir`. Its interface: list boards; get one board (name, prefix, description, ordered lanes); get one lane (name, order, completed, workflow body). It hides both Lane file forms, directory-wins precedence, the `board.md` exclusion, frontmatter parsing, and ordering (ordered lanes ascending, ties by name, then unordered lanes by name). It is stateless and reads disk on every call. Nothing else in the codebase touches `boards_dir` paths.
- **Lane file frontmatter**: `order` (integer, optional) and `completed` (boolean, default false). A file with no frontmatter block is valid; the whole content is the workflow. Unknown keys are ignored.
- **`board.md` frontmatter**: `prefix` (optional) and `description` (optional); the body is free text. Absent file means prefix = directory name.
- **Task**: `board` becomes a real, optional frontmatter field that is parsed and formatted; it is no longer derived from the file's directory. `lane` becomes optional. Validation requires only what it required before minus `lane`; the lane-membership check and its warning are removed. Task directory parsing becomes a single flat scan of `tasks_dir` with no board map.
- **Store**: the tasks table keeps `board` and `lane` as plain nullable-or-empty text with no foreign keys. Query filters gain "no board filter = all boards" and an unassigned filter. The unassigned filter takes the set of existing (board, lane) pairs from the boards module as input, so the store stays unaware of the filesystem. The dependency-completion query takes completed (board, lane) pairs instead of a list of lane names. Schema changes go through sqlc; generated files are regenerated, not edited.
- **Write path**: unchanged in shape. New tasks are always created in `tasks_dir`. No board or lane validation on create, replace or patch. Patch can set `board` and `lane` to empty.
- **HTTP API**:
  - `GET /api/boards` returns `[{name, prefix, description, lanes: [{name, order, completed}]}]`; `hidden` and `has_workflow` are removed; there is no `""` entry.
  - `GET /api/tasks`: omitted `board` means all tasks; `board=<name>` and `lane=<name>` filter as today; `unassigned=true` returns tasks with no board, no lane, or a board/lane pair that does not exist.
  - Task responses and create/replace/patch requests carry `board` as an ordinary optional field.
  - `GET /api/lanes/{name}/workflow?board=<board>` returns the Lane file body; `board` is required; 404 when the lane does not exist; 200 with empty content when it exists and is empty.
- **CLI**:
  - `list` gains `--board` (if not already present) meaning one board, no flag meaning all, and `--unassigned`.
  - `create --board` suggests a name from the board's prefix by scanning `tasks_dir`; without a board, a name is required.
  - `lane workflow` requires `--board`.
  - `execute`: completion comes from `completed` on the dependency's own board; the lane-name heuristic and its "second-to-last lane" fallback are removed; on success the task moves to its board's first completed lane in lane order, or stays put if there is none.
  - `init`: scaffolds config, the three entity directories, one board (`--board`, default `main`), a `todo` Lane file with a starter workflow, a seed task in that board and lane, the Execution skill, and `.gitignore` as today.
  - `migrate`: new command, with `--default-board <name>` required when the old default board has tasks or lanes. It reads the legacy config through a dedicated legacy reader (the normal loader rejects it), performs the steps in user stories 67–77, and refuses to run when no legacy keys are present. It writes `completed: true` to every lane the old completion logic would have treated as done, including the fallback case, so behaviour is preserved exactly.
- **Server**: boards and lanes are read through the boards module on each request that needs them. The existing mtime-based reload keeps handling `taipir.toml`; it no longer carries boards or lanes.
- **Web UI**: remove hidden-lane handling and the default-board entry; add an "All tasks" list scope and an unassigned filter; board and lane are clearable on the task page; the lane selector shows a dangling current value as-is. Board selection in the URL keeps working, with "no board selected" meaning the all-tasks scope.
- **Docs and dogfooding**: update `CLAUDE.md`, `README.md`, `CONTRIBUTING.md` if affected, the agent issue-tracker doc, the example projects, and the shipped Execution skill text; migrate this repo's own `taipir/` project using the new command.
- Suggested build order: boards module → config → task/store → API and CLI reads → writes and execute → init → migrate → web UI → docs and dogfood migration.

## Testing Decisions

- A good test here drives taipir the way a user does (a command, an HTTP request, a browser action) against real files in a temp directory and a real SQLite index, and asserts on what comes back or what is on disk. It does not assert on internal function calls or struct shapes, and it does not mock the filesystem (ADR 0004).
- No new seams. Four existing ones are used:
  - **CLI**: the existing command-execution helper in the `cmd` tests, against a temp project. Covers `init` output, `migrate` (a legacy fixture project in, new layout out, including refusal on re-run and the required flag), legacy-key rejection, `build`/`sync` producing no warnings for unset or unknown values, `create` with and without a board, `list` with no filter, `--board` and `--unassigned`, `lane workflow` for both Lane file forms, and `execute` completion and done-lane behaviour.
  - **HTTP**: `httptest` against the real server with a temp dir and in-memory SQLite, following the existing server tests. Covers `/api/boards` shape and ordering, task filters including `unassigned`, unvalidated create/patch, clearing board and lane, the workflow endpoint's 200-empty vs 404, and on-demand pickup of a board or Lane file added after the server was constructed (prior art: the config-reload tests).
  - **Store contract**: extend the reusable store contract tests for the board field, the all-boards query, the unassigned query, and completion by (board, lane) pairs.
  - **Web**: Playwright with the existing mocked-API helper. Covers the all-tasks scope, unassigned filter, column order, absence of a default board in the switcher, and clearing board/lane on the task page. The hidden-lane test files are deleted.
- The boards module is tested directly with temp directories, replacing the lane-workflow package's tests of the same style: both Lane file forms, directory-wins, `board.md` excluded, non-lane subdirectories ignored, ordering rules, empty file, missing frontmatter.
- Existing tests that encode the old model (default board, `hidden`, lane validation warnings, per-board directory parsing) are rewritten or removed, not kept behind compatibility code.

## Out of Scope

- Enforcing lane-to-lane transitions (a state machine). `order` is display position only so this can be added later.
- Any task-level completion marker; lane-less finished tasks are not complete to `execute`.
- Serving or indexing a lane directory's extra files.
- Editing boards, lanes or workflows through the API or web UI; they remain hand-edited files.
- Reading the legacy layout at runtime, or any compatibility shim beyond `taipir migrate`.
- Warnings or lint for dangling references or empty Lane files.
- Changes to users, agents, **Skill install** or the **Agent bundle**.

## Further Notes

- The glossary and ADR 0028 were written ahead of this work and already describe the target design; the code is what needs to catch up.
- ADR 0028 supersedes ADR 0001 and ADR 0014, supersedes the default-board sentinel in ADR 0008, and amends ADR 0025 and ADR 0026.
- This is large enough to be split into child tasks along the suggested build order before implementation starts.
