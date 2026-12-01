---
name: create-wizard-board-prompt
description: taipir create's interactive wizard prompts for board when more than one is configured
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-07-28"
created-by: Claude
---

## What to build

Add an interactive board prompt to `taipir create` (cmd/create.go), matching the existing `promptLane` numbered-list style, listing "Default" first followed by each configured named board (sorted). Show this prompt only when the project has more than one board configured (`len(cfg.Boards) > 0`, since the default board always implicitly exists) — skip it entirely for single-board (default-only) projects.

This prompt must run before the existing name/description/lane prompts, since the resolved board determines the lane list (`bc.Lanes.Names()`) passed to `promptLane` and whether a name gets auto-suggested via `task.SuggestName`.

Move the existing name-suggestion gate (currently `if board != "" && name == ""`, evaluated only against the `--board` flag value before any prompts run) to evaluate after board is resolved from either the flag or the new prompt, so picking a named board interactively also triggers suggestion, matching the flag path's behavior. The default board still never gets a suggested name (only `BoardConfig` carries a `Prefix`).

See docs/adr/0016-create-wizard-board-prompt.md for full rationale and rejected alternatives.

## Acceptance criteria

- [x] `taipir create` (no `--board` flag) prompts for board via a numbered list when the project has 2+ boards configured
- [x] The prompt is skipped when the project has only the default board (matches current single-board behavior exactly)
- [x] "Default" is listed first, followed by named boards
- [x] Board resolution (from flag or prompt) happens before the name/description/lane prompts
- [x] Name auto-suggestion fires when a named board is chosen interactively, not just via `--board` flag
- [x] `--board` flag usage is unchanged (no prompt shown when the flag is passed)

## Blocked by

None - can start immediately
