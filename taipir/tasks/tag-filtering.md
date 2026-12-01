---
name: tag-filtering
description: 'PRD: tag filtering on board and list views'
board: main
lane: done
tags: ready-for-agent,enhancement,prd
created-at: "2026-07-28"
created-by: Claude
---

## What to build

Umbrella task for adding tag-based filtering to both the board and list views. See docs/adr/0017-tag-filtering.md for the full design and rationale. Split into three child slices:

- `tag-filtering-backend` — extend Go tag matching from single-value to OR-match across multiple selected tags
- `tag-filtering-list-view` — tag filter + Tags column in ListView
- `tag-filtering-board-view` — first-ever filter bar in BoardView (priority/status/assigned/tags) + tag badges on cards

## Acceptance criteria

- [x] All three child slices complete
- [x] Tag filtering works identically (OR-match) on both board and list views

## Blocked by

None - can start immediately (children have their own blocking relationships)
