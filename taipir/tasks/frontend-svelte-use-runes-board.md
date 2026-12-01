---
name: frontend-svelte-use-runes-board
description: Migrate BoardColumn.svelte and BoardView.svelte to Svelte 5 runes, updating the event dispatch chain.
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

- Replace `export let` props with `$props()` in BoardColumn and BoardView
- Remove `createEventDispatcher` from both components
- Replace dispatched events (`cardclick`, `cardmove`, `select`) with callback props
- Convert `let dragOver` to `$state`
- Update BoardView to pass callback props to `<BoardColumn>` instead of `on:` handlers
- Update App.svelte's `<BoardView>` binding to use callback prop

# Implementation

## BoardColumn.svelte (`web/src/lib/components/BoardColumn.svelte`)

Current interface:
- `export let lane: string`
- `export let tasks: Task[]`
- Dispatches: `cardclick: Task`, `cardmove: { task: Task; toLane: string }`

New interface:

```svelte
<script lang="ts">
  import type { Task } from '$lib/api/types'

  let {
    lane,
    tasks,
    oncardclick,
    oncardmove
  }: {
    lane: string
    tasks: Task[]
    oncardclick?: (task: Task) => void
    oncardmove?: (payload: { task: Task; toLane: string }) => void
  } = $props()

  let dragOver = $state(false)
</script>
```

Replace dispatch calls:
- `dispatch('cardclick', task)` → `oncardclick?.(task)`
- `dispatch('cardmove', { task, toLane })` → `oncardmove?.({ task, toLane })`

Update drag event handlers in the template:
- `on:dragover={onDragOver}` → `ondragover={onDragOver}`
- `on:dragleave={onDragLeave}` → `ondragleave={onDragLeave}`
- `on:drop={onDrop}` → `ondrop={onDrop}`
- `on:dragstart={...}` → `ondragstart={...}`

Remove `createEventDispatcher` import.

## BoardView.svelte (`web/src/routes/BoardView.svelte`)

Current interface:
- Dispatches: `select: Task`
- Exports a public `refresh()` function (bound by parent via `bind:this`)
- Uses `on:cardclick` and `on:cardmove` on `<BoardColumn>`

New interface:

```svelte
<script lang="ts">
  import type { Task } from '$lib/api/types'

  let {
    onselect
  }: {
    onselect?: (task: Task) => void
  } = $props()

  // All state variables become $state:
  let lanes = $state<string[]>([])
  let taskMap = $state<Record<string, Task[]>>({})
  let loading = $state(false)
  let error = $state<string | null>(null)
  let toast = $state<string | null>(null)

  // refresh() stays as a regular function — it's called externally via bind:this
  export function refresh() { ... }
</script>
```

Note: `export function refresh()` uses the older export-function pattern which is still
valid in Svelte 5 for exposing methods via `bind:this`. Keep this as-is unless the
parent is also being refactored to avoid `bind:this`.

Replace dispatch inside BoardView:
- `dispatch('select', task)` → `onselect?.(task)`

Update `<BoardColumn>` usage inside BoardView's template:

```svelte
<!-- OLD -->
<BoardColumn {lane} {tasks}
  on:cardclick={onSelect}
  on:cardmove={e => handleCardMove(e.detail.task, e.detail.toLane)}
/>

<!-- NEW -->
<BoardColumn {lane} {tasks}
  oncardclick={onSelect}
  oncardmove={e => handleCardMove(e.task, e.toLane)}
/>
```

Note: with callback props, the payload arrives directly (not wrapped in `e.detail`).

## App.svelte — update BoardView usage

```svelte
<!-- OLD -->
<BoardView bind:this={boardView} on:select={onSelect} />

<!-- NEW -->
<BoardView bind:this={boardView} onselect={onSelect} />
```

# Acceptance Criteria

- `BoardColumn.svelte` has no `export let`, no `createEventDispatcher`; `dragOver` uses `$state`
- `BoardView.svelte` has no `export let` (except `refresh`), no `createEventDispatcher`; all state uses `$state`
- `<BoardColumn>` inside BoardView uses `oncardclick` / `oncardmove` props (not `on:` events)
- `<BoardView>` in `App.svelte` uses `onselect` prop (not `on:select`)
- Drag-and-drop card movement still works correctly in the board view
- Clicking a card still opens the task detail panel
- `npm run build` succeeds in `web/`
