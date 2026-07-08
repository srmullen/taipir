---
name: frontend-optimistic-list-updates
description: Apply optimistic updates to ListView on create/edit/delete to avoid full re-fetches
lane: backlog
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
---

# Goals

- After creating a task in ListView, insert it into the local task array immediately without re-fetching all tasks
- After editing a task, update the matching row in-place
- After deleting a task, remove the row from the array immediately
- Fall back to a full re-fetch only on error, to maintain consistency
