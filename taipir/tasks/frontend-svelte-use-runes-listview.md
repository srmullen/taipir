---
name: frontend-svelte-use-runes-listview
description: Migrate ListView.svelte to Svelte 5 runes, including the reactive sort expression.
board: main
lane: done
status: complete
tags: frontend
created-at: "2026-02-25"
created-by: Claude
parent: frontend-svelte-use-runes
depends-on: frontend-svelte-use-runes-leaf-components
---

# Goals

- Remove `createEventDispatcher` and replace `select` event with a callback prop
- Convert all state variables to `$state`
- Replace the `$:` reactive sort statement with `$derived`
- Update DOM event handlers to runes-style attributes
- Update App.svelte's `<ListView>` binding to use callback prop

# Implementation

## ListView.svelte (`web/src/routes/ListView.svelte`)

Current interface:
- Dispatches: `select: Task`
- Has `$: sorted = [...tasks].sort(...)` reactive statement

New interface:

```svelte
<script lang="ts">
  import type { Task } from '$lib/api/types'

  let { onselect }: { onselect?: (task: Task) => void } = $props()

  // State variables
  let tasks = $state<Task[]>([])
  let lanes = $state<string[]>([])
  let loading = $state(false)
  let error = $state<string | null>(null)
  let laneFilter = $state('')
  let statusFilter = $state('')
  let assignedFilter = $state('')
  let priorityFilter = $state('')
  let sortKey = $state<string | null>(null)
  let sortAsc = $state(true)
  let debounceTimer = $state<ReturnType<typeof setTimeout> | null>(null)
</script>
```

Replace the `$:` reactive statement with `$derived`:

```svelte
// OLD
$: sorted = [...tasks].sort((a, b) => {
  if (!sortKey) return 0
  ...
})

// NEW
let sorted = $derived([...tasks].sort((a, b) => {
  if (!sortKey) return 0
  ...
}))
```

The derived expression is recalculated automatically whenever `tasks`, `sortKey`,
or `sortAsc` change — no other changes are needed for the sort logic itself.

Replace dispatch calls:
- `dispatch('select', task)` → `onselect?.(task)`

Update DOM event handlers:
- `on:change={fetchTasks}` → `onchange={fetchTasks}`
- `on:input={onFilterChange}` → `oninput={onFilterChange}`
- `on:click={...}` → `onclick={...}`

Remove `createEventDispatcher` import. If `$:` was the only import reason for
anything from `svelte`, clean up the import list.

## App.svelte — update ListView usage

```svelte
<!-- OLD -->
<ListView on:select={onSelect} />

<!-- NEW -->
<ListView onselect={onSelect} />
```

# Acceptance Criteria

- `ListView.svelte` has no `createEventDispatcher`, no `$:` reactive statements
- All mutable variables use `$state(...)`; the sort computed value uses `$derived(...)`
- `onselect` callback prop is correctly typed and called with `?.()` (optional chaining)
- `App.svelte` passes `onselect` as a prop (not `on:select`)
- Filtering, sorting, and row-click task selection still work correctly
- `npm run build` succeeds in `web/`
