---
name: frontend-svelte-use-runes-taskdetail
description: Migrate TaskDetail.svelte to Svelte 5 runes, replacing createEventDispatcher with callback props.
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

- Replace `export let task` with `$props()`
- Remove `createEventDispatcher` and replace dispatched events (`edit`, `delete`, `navigate`) with typed callback props
- Convert `let confirmingDelete` to `$state`
- Update DOM event handlers to runes-style attributes

# Implementation

## TaskDetail.svelte (`web/src/lib/components/TaskDetail.svelte`)

Current interface:
- `export let task: Task`
- Dispatches: `edit: Task`, `delete: Task`, `navigate: string`

New interface using callback props:

```svelte
<script lang="ts">
  import type { Task } from '$lib/api/types'

  let {
    task,
    onedit,
    ondelete,
    onnavigate
  }: {
    task: Task
    onedit?: (task: Task) => void
    ondelete?: (task: Task) => void
    onnavigate?: (name: string) => void
  } = $props()

  let confirmingDelete = $state(false)
</script>
```

Replace all `dispatch(...)` calls:
- `dispatch('edit', task)` → `onedit?.(task)`
- `dispatch('delete', task)` → `ondelete?.(task)`
- Any navigate dispatches → `onnavigate?.(name)`

Update DOM event handlers in the template:
- `on:click={...}` → `onclick={...}`

Remove the `createEventDispatcher` import from `svelte`.

## App.svelte — update TaskDetail usage

After changing TaskDetail's interface, find where `<TaskDetail>` is used in
`App.svelte` and update the bindings:

```svelte
<!-- OLD -->
<TaskDetail {task} on:edit={onEdit} on:delete={onDelete} on:navigate={onNavigate} />

<!-- NEW -->
<TaskDetail {task} onedit={onEdit} ondelete={onDelete} onnavigate={onNavigate} />
```

Note: `App.svelte` may also need its own `let` state variables converted to `$state`
in a later task (`frontend-svelte-use-runes-app`). For now, only touch the TaskDetail
bindings to avoid scope creep.

# Acceptance Criteria

- `TaskDetail.svelte` has no `export let`, no `createEventDispatcher`, no `on:` custom event bindings
- Callback props `onedit`, `ondelete`, `onnavigate` are correctly typed and called with `?.()` (optional chaining)
- `confirmingDelete` is declared with `$state(false)`
- `App.svelte` passes callbacks as props to `<TaskDetail>` (no `on:edit` etc.)
- App still renders and the edit/delete/navigate actions still work as before
- `npm run build` succeeds in `web/`
