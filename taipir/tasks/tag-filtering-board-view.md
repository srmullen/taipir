---
name: tag-filtering-board-view
description: Add BoardView's first filter bar (priority/status/assigned/tags) and tag badges on cards
board: main
lane: done
tags: ready-for-agent,enhancement
created-at: "2026-07-28"
created-by: Claude
parent: tag-filtering
depends-on: tag-filtering-backend
---

## Parent

tag-filtering

## What to build

Add a filter bar to `BoardView.svelte` — it has none today. Include priority, status, assigned, and tags filters (reusing the same filter controls/patterns already in `ListView`, including the `TagInput`-based multi-tag filter from `tag-filtering-list-view`). Deliberately do **not** add a lane filter — the board's columns already partition tasks by lane, so a redundant lane filter would be confusing rather than useful.

Wire the selected filters into the existing `listTasks({ board: forBoard, ... })` call in `fetchAll()`.

Add tag badges to `TaskCard.svelte` (reusing the existing `Badge` component, alongside the existing priority/status badges) so filtered board results are visually self-explanatory.

See docs/adr/0017-tag-filtering.md for full rationale.

## Acceptance criteria

- [ ] BoardView has a filter bar with priority, status, assigned, and tags controls
- [ ] No lane filter is added to BoardView (columns already partition by lane)
- [ ] Filters apply to the tasks fetched for board columns, same OR-match tag semantics as list view
- [ ] TaskCard displays a task's tags as badges
- [ ] Hidden-lane count/discoverability behavior (from ADR-0014) is unaffected by the new filters

## Blocked by

tag-filtering-backend
