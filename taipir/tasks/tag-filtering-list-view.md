---
name: tag-filtering-list-view
description: Add tag filter (TagInput) and Tags column to the list view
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

Add a tag filter to `ListView.svelte`'s filter bar, using the existing `TagInput` chip/autocomplete component (the same one `TaskPage` uses for editing a task's tags) rather than a plain text input, since filtering is now multi-tag (OR-match). Source autocomplete candidates the same way `TaskPage` already does: fetch all tasks unfiltered and derive the distinct tag set client-side (`Array.from(new Set(tasks.flatMap(t => splitCSV(t.tags))))`).

Wire the selected tags (joined as a comma-separated string via the existing `joinCSV` helper) into the `tags` field of `TaskListFilters`, passed to `listTasks()` exactly like the other filters.

Add a "Tags" column to the list table, rendering each task's tags as small badges (reusing the existing `Badge` component), so filtered results are visually self-explanatory.

See docs/adr/0017-tag-filtering.md for full rationale.

## Acceptance criteria

- [ ] ListView's filter bar includes a tag filter built on TagInput
- [ ] Selecting multiple tags filters to tasks having any of them (OR-match)
- [ ] Tag candidates for autocomplete are derived from all currently-loaded tasks' distinct tags
- [ ] The list table displays each task's tags as badges in a new column
- [ ] Existing filters (lane, priority, status, assigned, board) are unaffected

## Blocked by

tag-filtering-backend
