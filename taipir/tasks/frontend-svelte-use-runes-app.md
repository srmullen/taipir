---
name: frontend-svelte-use-runes-app
description: Migrate App.svelte to Svelte 5 runes after all child components have been updated.
board: main
lane: done
status: complete
tags: frontend
created-at: "2026-02-25"
created-by: Claude
parent: frontend-svelte-use-runes
depends-on: frontend-svelte-use-runes-taskdetail, frontend-svelte-use-runes-taskform, frontend-svelte-use-runes-board, frontend-svelte-use-runes-listview
---

# Goals

- Convert all `let` state variables in App.svelte to `$state`
- Replace `on:keydown` window listener with an `$effect` using `addEventListener`
- Confirm all child component bindings already use callback props (from prior tasks)
- Verify the whole app builds and functions end-to-end

# Implementation

## App.svelte (`web/src/App.svelte`)

### State variables → `$state`

Find each `let` variable that holds mutable UI state and add `$state(...)`:

```svelte
<script lang="ts">
  import { onMount } from 'svelte'
  // ... component imports

  let view = $state<'board' | 'list'>('board')
  let selectedTask = $state<Task | null>(null)
  let showCreate = $state(false)
  // ... any other state variables found in the file
</script>
```

Read the file and identify every `let` that is reassigned in handlers — those
all need `$state`. Variables that are only assigned once and never change can
stay as plain `let`.

### Window keydown listener

The `on:keydown` on `<svelte:window>` or via `onMount` should be replaced with
an `$effect`:

```svelte
// OLD (if using svelte:window)
<svelte:window on:keydown={onKeydown} />

// NEW
// In <script>:
$effect(() => {
  window.addEventListener('keydown', onKeydown)
  return () => window.removeEventListener('keydown', onKeydown)
})
// Remove the <svelte:window> element from the template
```

If the keydown handler is already inside `onMount` with cleanup, that remains
valid in Svelte 5 — you can leave it, or convert to `$effect` for consistency.

### Confirm child component bindings

By the time this task runs, prior subtasks will have updated:
- `<TaskDetail>` to use `onedit`, `ondelete`, `onnavigate` props
- `<TaskForm>` to use `onsaved`, `oncancel` props
- `<BoardView>` to use `onselect` prop
- `<ListView>` to use `onselect` prop

Verify none of the old `on:edit`, `on:delete`, `on:navigate`, `on:saved`,
`on:cancel`, `on:select` attributes remain. If any do (because a sibling task
was incomplete), fix them now.

### No new component restructuring

Do not refactor the component composition or routing logic. Only convert syntax.

# Acceptance Criteria

- `App.svelte` has no `on:` event bindings for custom component events
- All mutable state variables in App.svelte use `$state(...)`
- Window keyboard listener uses either `$effect` + `addEventListener` or `onMount` + cleanup (no `<svelte:window on:keydown>`)
- The full app works end-to-end: board view, list view, task detail, create task, edit task, delete task, drag-and-drop
- `npx svelte-check` (run from `web/`) reports zero errors or migration warnings
- `npm run build` succeeds in `web/`
