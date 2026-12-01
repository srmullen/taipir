# Backlog/done visibility is a per-lane `hidden` flag, opt-in, on a richer lane structure

Boards needed a way to hold tasks that shouldn't always render as a column — a backlog of not-ready work and a pool of completed work, both queryable on demand but not cluttering the board. We modeled this as a **hidden lane**: an ordinary lane (still the task's `lane:` value, still per-board) that the board view excludes from its rendered columns but that remains listable directly (e.g. `?lane=backlog`) and editable from the task detail page's existing lane selector. No new field on `Task`, no drag-and-drop target — moving a task into or out of a hidden lane is an edit, same as any other lane change.

Representing visibility required changing `lanes` in `taipir.toml` from a flat `[]string` to an array of per-lane objects (`{ name, hidden }`), touching config parsing, task validation's `lanes []string` signature, CLI prompts, and API responses. We chose this over a parallel `hidden_lanes = [...]` list — which would have kept `lanes` untouched — because a richer per-lane structure leaves room for other per-lane settings later (e.g. WIP limits, colors) without a second schema migration.

Hidden lanes are per-board (a board's own lane list, like today) and strictly opt-in: existing `taipir.toml` files using the old flat-list shape are unaffected, and no lane is hidden by default — not even `backlog` or `done` in `DefaultLanes`. A project only gets hidden lanes by rewriting its config to the new per-lane structure and marking specific lanes hidden.

## Considered Options

- A `hidden_lanes = [...]` list parallel to the existing `lanes = [...]` — rejected in favor of the richer per-lane structure for future extensibility, at the cost of a bigger schema change.
- A global backlog/done pool shared across all boards, independent of board membership — rejected: a task already belongs to exactly one board by directory (ADR-0001), and only that board's lanes apply to it. A cross-board pool would mean tasks with no board yet, or a new special board, breaking that model.
- An orthogonal `archived`/`shelved` field on `Task`, independent of `lane` — rejected: it would need a new Task field, a migration for existing `lane: backlog`/`lane: done` tasks, and a rule for what lane an archived task keeps. A hidden lane needs none of that.
- Auto-hiding `backlog` and `done` in `DefaultLanes` on upgrade — rejected in favor of fully opt-in, so existing boards don't silently lose columns.

## Status

superseded by ADR-0028
