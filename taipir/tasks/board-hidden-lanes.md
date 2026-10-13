---
name: board-hidden-lanes
description: Let boards mark specific lanes as hidden so backlog/done tasks don't clutter the board but stay searchable
board: main
lane: done
tags: ready-for-agent, enhancement, prd
created-at: "2026-07-27"
created-by: Claude
---

## Problem Statement

On a board today, every configured lane always renders as a column, whether or not it represents actionable work. Tasks that aren't ready to be worked on yet (backlog) and tasks that are already finished (done) permanently occupy board real estate, cluttering the view of what's actually in flight. There's no way to keep the board focused on active work while still being able to find and review backlog or completed tasks when needed.

## Solution

A board's lanes can be individually marked hidden. A hidden lane behaves exactly like any other lane — tasks can be filed to it, moved to and from it, filtered and listed by it — it simply doesn't render as a column on the board. A small indicator near the board shows counts of tasks parked in hidden lanes (e.g. "Backlog (12) · Done (48)") and links directly into a list view pre-filtered to that lane, so backlog and done items stay one click away without cluttering the kanban view. This is per-board and fully opt-in: existing boards and `taipir.toml` files are unaffected until a project owner explicitly marks a lane hidden.

## User Stories

1. As a board viewer, I want the board to show only actionable lanes as columns, so that I can focus on in-flight work without backlog/done clutter.
2. As a project owner, I want to mark my board's `backlog` lane hidden, so that not-ready-to-work tasks stop occupying a column.
3. As a project owner, I want to mark my board's `done` lane hidden, so that completed tasks stop occupying a column.
4. As a project owner, I want to mark *any* lane hidden (not just backlog or done), so that the feature isn't limited to two special-cased roles.
5. As a project owner with multiple boards, I want each board's hidden lanes configured independently, so that hiding backlog on one board doesn't affect another board's layout.
6. As a project owner with an existing `taipir.toml`, I want my config to keep parsing and behaving exactly as before after upgrading, so that I'm not forced to migrate or surprised by a suddenly-shorter board.
7. As a project owner running `taipir init` on a new project, I want the default lanes to all be visible as before, so that hidden lanes are something I opt into, not a new default.
8. As a board viewer, I want to see how many tasks are sitting in each hidden lane without opening them, so that I know backlog/done work exists without it cluttering my view.
9. As a board viewer, I want one click from that count into a filtered list of exactly those tasks, so that I can review or triage them without hunting for the right filter myself.
10. As a board viewer, I want the hidden-lane counts scoped to the board I'm looking at, so that a multi-board project doesn't show me another board's numbers.
11. As a user, I want to move a task into a hidden lane from the task detail page's lane selector, so that I can send something to backlog or mark it done even though I can't drag it onto a column that isn't there.
12. As a user, I want to move a task out of a hidden lane back onto the visible board the same way, so that pulling something out of backlog into active work doesn't require a different mechanism.
13. As a user viewing the task list, I want the lane filter dropdown to include hidden lanes, so that I can explicitly filter to backlog or done from the general list view.
14. As a user editing a task's lane from the task detail page, I want hidden lanes to appear as options, so that the selector reflects every lane the board actually has.
15. As a CLI/agent user, I want `taipir list --lane backlog` to keep working unchanged whether or not backlog is hidden, so that automation isn't affected by a UI-only concept.
16. As a CLI/agent user, I want `taipir create --lane backlog` (or any hidden lane name) to keep working unchanged, so that task creation isn't gated by visibility.
17. As a CLI/agent user relying on `taipir execute`'s positional lane conventions (e.g. "third lane is in-progress"), I want zero behavior change, so that hiding a lane doesn't silently break automation that reasons about lane order.
18. As an API client, I want `GET /api/boards` to tell me which lanes are hidden, so that I can build my own tooling that respects the same visibility rules as the web UI.
19. As an API client, I want `GET /api/tasks?lane=<hidden lane>` to return results exactly like any other lane, so hidden lanes aren't second-class in the API.
20. As a project owner, I want a task that's currently in a hidden lane to still show up in an unfiltered `taipir list` / list view, so that "hidden from the board" doesn't mean "invisible everywhere."
21. As a project owner, I want the `taipir.toml` syntax for marking a lane hidden to be simple to read and write by hand, so that I don't need tooling to configure it.
22. As a project owner reading `taipir config`'s output, I want the lane list to still show me all my lanes, so that CLI introspection isn't degraded by the hidden concept living only in the web UI for now.

## Implementation Decisions

- **Config schema**: `Config.Lanes` and `BoardConfig.Lanes` change from a flat `[]string` to a list of per-lane entries carrying a name and a `hidden` boolean. Parsing accepts both the legacy flat-string-array shape (every lane defaults to not-hidden) and the new per-lane-table shape, so existing `taipir.toml` files need no migration. `DefaultLanes` (used by `taipir init` and configless projects) is updated to the new shape with every lane not-hidden, preserving today's behavior exactly.
- **Preserving existing consumers untouched**: the existing `LanesForBoard(board) []string` accessor keeps returning the plain ordered list of lane names (hidden or not) exactly as it does today. Every current consumer of lane order/names — `taipir execute`'s positional lane conventions, `taipir build`'s task validation, `taipir config`'s display output, `taipir create`'s lane prompt and validation — continues to call this accessor and requires no code changes, since hidden lanes are never removed or reordered, only flagged.
- **New hidden-aware accessor**: a new accessor exposing each lane's name *and* hidden flag, scoped to a board, is added specifically for the HTTP boards endpoint — the only place visibility needs to cross a boundary.
- **`GET /api/boards` wire contract**: the per-board lane list in the response changes from a flat array of strings to a list of `{name, hidden}` entries. No other endpoint's contract changes — task read/create/update/patch endpoints keep validating lanes by name only, so writing a task into a hidden lane via the API or CLI behaves identically to any other lane.
- **Frontend lane derivation**: the web `Board` type's `lanes` field is updated to match the new wire shape. Two derivations are exposed from it: the existing all-names derivation (unchanged, used by the list view's lane filter and the task detail page's lane selector) and a new visible-only derivation (used by the board view to decide which columns to render).
- **Discoverability affordance**: the board view gains a small element near the board (e.g. "Backlog (12) · Done (48)") listing each hidden lane with tasks and its count, computed from the same task fetch the board view already performs for its columns — no additional network request. Each entry links into the list view, pre-scoped to the current board and that specific lane.
- **List view pre-scoping**: the list view gains the ability to open already scoped to a specific lane (in addition to its existing board scoping), so the discoverability link can land the user directly on the filtered results.
- **Movement mechanic**: moving a task into or out of a hidden lane is done by editing its lane on the task detail page (whose lane selector already lists every lane for the board). No board drag-and-drop target is added for hidden lanes.
- **Per-board, opt-in scope**: hidden lanes are configured per board, independent of other boards, and nothing is hidden by default — a project owner must explicitly mark a lane hidden in `taipir.toml` for this to take effect.

## Testing Decisions

Good tests here assert observable, external behavior — parsed config shape, JSON wire contracts, and rendered UI/DOM state — not internal helper call counts or component internals.

- **`pkg/config`**: extend the existing black-box `Load()` tests to cover (a) the legacy flat-string lanes list still parses with every lane defaulting to not-hidden, (b) the new per-lane shape parses each lane's `hidden` flag correctly, (c) per-board lanes support both shapes independently of the top-level default board's lanes. Prior art: `TestLoad_CustomConfig` / `TestLoad_Defaults` in `pkg/config/config_test.go`.
- **`pkg/server`**: extend the existing `GET /api/boards` handler tests to assert the hidden flag appears correctly for both the default board and a named board. Prior art: `TestHandleGetBoards_defaultOnly` / `TestHandleGetBoards_includesNamedBoard`. No changes are needed to the task create/update/patch handler tests, since lane validation behavior for hidden lanes is identical to visible ones.
- **Web (Playwright e2e, mocked API)**: extend the existing mocked-`/api/boards`-plus-`/api/tasks`, real-rendered-app pattern to cover: a hidden lane does not render as a board column; a hidden lane with tasks shows the correct count in the discoverability affordance; clicking that affordance opens the list view pre-filtered to the right board and lane; the list view's lane filter and the task detail page's lane selector both still list hidden lanes as options; changing a task's lane to a hidden lane via the task detail page succeeds and the task disappears from the board's columns without error. Prior art: `board-view.test.ts`, `list-view.test.ts` / `list-view-board-scoping.test.ts`, `task-page-edit.test.ts`.
- No isolated unit-test seam is added for the frontend's visible-lanes derivation specifically — it's covered through the existing e2e pattern above, matching how the rest of this UI layer is tested.

## Out of Scope

- A global or cross-board backlog shared across every board in a project — tasks belong to exactly one board (see ADR-0001), and this feature doesn't change that.
- An orthogonal `archived`/`shelved` field on Task, independent of lane — hidden-lane membership is expressed purely through the existing `lane` field.
- Auto-hiding `backlog`/`done` in existing configs or in `DefaultLanes` on upgrade — this ships fully opt-in.
- Drag-and-drop directly into or out of a hidden lane on the board — movement happens through the task detail page's lane selector only.
- Reserved or special-cased "backlog"/"done" lane names or roles — any lane, with any name, can be marked hidden.
- Additional per-lane settings beyond visibility (WIP limits, colors, etc.) — the new per-lane config structure leaves room for these later, but none are being added now.
- Automatic migration of existing `taipir.toml` files to the new per-lane structure — the legacy flat-string shape keeps working indefinitely; adopting the new shape is manual and optional.
- Changes to CLI output (`taipir config`, `taipir list`, `taipir show`) to visually flag a lane as hidden — hidden-lane awareness is a web-UI concern for this pass; all CLI commands remain fully functional against hidden lanes regardless.

## Child Issues

This spec was broken into two vertical-slice issues (see `/to-issues`):

1. `board-hidden-lanes-config-columns` — per-lane `hidden` config flag, `GET /api/boards` wire contract, board view filters columns to visible lanes only, plus regression guarantees for existing lane consumers (`execute`/`build`/`config`/`create`). Not blocked.
2. `board-hidden-lanes-ux` — hidden lanes stay editable (task detail lane selector), filterable (list view dropdown), and discoverable (board-side count + link into a pre-scoped list view). Blocked by `board-hidden-lanes-config-columns`.

## Further Notes

- Domain vocabulary for this feature — **Lane**, **Column**, **Hidden lane** — is recorded in `CONTEXT.md`. The config schema decision (richer per-lane structure over a parallel `hidden_lanes` list) and its rejected alternatives are recorded in `docs/adr/0014-per-lane-visibility-config.md`; this spec treats that decision as settled rather than re-litigating it.
- Test seams were confirmed with the requester ahead of writing this spec: `pkg/config` parsing, the `GET /api/boards` wire contract, and Playwright e2e for all UI-facing behavior — no new test infrastructure, reusing exactly the patterns already in place for each layer.
