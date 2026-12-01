---
name: frontend-svelte-use-runes-taskform
description: Migrate TaskForm.svelte to Svelte 5 runes, converting all form state and event dispatchers.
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

- Replace `export let initial`, `export let lanes`, `export let mode` with `$props()`
- Remove `createEventDispatcher` and replace `saved` / `cancel` events with callback props
- Convert all form field state variables to `$state`
- Update the form submit and cancel DOM event handlers to runes-style attributes

# Implementation

## TaskForm.svelte (`web/src/lib/components/TaskForm.svelte`)

Current interface:
- `export let initial: Partial<Task> = {}`
- `export let lanes: string[] = []`
- `export let mode: 'create' | 'edit' = 'create'`
- Dispatches: `saved: Task`, `cancel: void`

New props block:

```svelte
<script lang="ts">
  import type { Task } from '$lib/api/types'

  let {
    initial = {},
    lanes = [],
    mode = 'create',
    onsaved,
    oncancel
  }: {
    initial?: Partial<Task>
    lanes?: string[]
    mode?: 'create' | 'edit'
    onsaved?: (task: Task) => void
    oncancel?: () => void
  } = $props()
```

Convert all local state variables to `$state`. There are roughly 16 variables
(form fields + UI state). Convert each one:

```svelte
  // Form fields
  let name = $state(initial.name ?? '')
  let lane = $state(initial.lane ?? lanes[0] ?? '')
  let description = $state(initial.description ?? '')
  // ... etc for all fields

  // UI state
  let submitting = $state(false)
  let nameError = $state('')
  let apiError = $state('')
</script>
```

Replace dispatch calls:
- `dispatch('saved', task)` → `onsaved?.(task)`
- `dispatch('cancel')` → `oncancel?.()`

Update DOM event handlers:
- `on:submit|preventDefault={onSubmit}` → `onsubmit={e => { e.preventDefault(); onSubmit() }}`
  (or keep using the `|preventDefault` modifier — Svelte 5 still supports modifiers in event handlers)
- `on:click={...}` → `onclick={...}`

Remove the `createEventDispatcher` import.

## App.svelte — update TaskForm usage

Find `<TaskForm>` in `App.svelte` and update bindings:

```svelte
<!-- OLD -->
<TaskForm {lanes} on:saved={onSaved} on:cancel={onCancel} />

<!-- NEW -->
<TaskForm {lanes} onsaved={onSaved} oncancel={onCancel} />
```

Note: Only update the TaskForm bindings in App.svelte here. The broader App.svelte
migration happens in `frontend-svelte-use-runes-app`.

# Acceptance Criteria

- `TaskForm.svelte` has no `export let`, no `createEventDispatcher`
- All form field variables and UI state variables use `$state(...)`
- Callback props `onsaved` and `oncancel` are correctly typed
- `App.svelte` passes callbacks as props to `<TaskForm>` (no `on:saved` etc.)
- Creating and editing tasks still works end-to-end in the app
- `npm run build` succeeds in `web/`
