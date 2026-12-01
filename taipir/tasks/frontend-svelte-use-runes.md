---
name: frontend-svelte-use-runes
description: Upgrade the frontend to use svelte runes rather than the old syntax.
board: main
lane: done
status: complete
tags: planning, frontend
created-at: "2026-02-25"
created-by: srmullen
---

The frontend is currently written using the ols svelte syntax. This frontend application should be updated to use the new runes syntax as described in the Svelte documentation https://svelte.dev/docs/svelte/overview.

# Requirements

- Do not use `export let` bindings. Use $props instead.
- Make use of other runes as required. $state, $derived, $effect, etc.

# Child Tasks

| Task name                                        | Description                                                                 |
|--------------------------------------------------|-----------------------------------------------------------------------------|
| `frontend-svelte-use-runes-leaf-components`      | Migrate Badge, Button, Spinner, and TaskCard to Svelte 5 runes syntax       |
| `frontend-svelte-use-runes-taskdetail`           | Migrate TaskDetail.svelte, replacing createEventDispatcher with callback props |
| `frontend-svelte-use-runes-taskform`             | Migrate TaskForm.svelte, converting all form state and event dispatchers    |
| `frontend-svelte-use-runes-board`                | Migrate BoardColumn.svelte and BoardView.svelte, updating the event chain   |
| `frontend-svelte-use-runes-listview`             | Migrate ListView.svelte, including the reactive sort expression             |
| `frontend-svelte-use-runes-app`                  | Migrate App.svelte after all child components have been updated             |

---

## Execution Report

**Date:** 2026-02-25

### Changes

- `web/src/lib/components/Badge.svelte`: Replaced `export let label` and `export let color` with `let { label, color = 'default' } = $props()`
- `web/src/lib/components/Button.svelte`: Replaced three `export let` props with `$props()`, removed `on:click` event forwarding, replaced `<slot />` with `{@render children?.()}` using a `Snippet` type prop; added explicit `onclick` prop
- `web/src/lib/components/TaskCard.svelte`: Replaced `export let task` and `export let onClick` with `$props()`, updated `on:click` and `on:keydown` DOM handlers to `onclick` and `onkeydown`
- `web/src/lib/components/Spinner.svelte`: No changes needed — already had no old-syntax patterns
- `web/src/lib/components/TaskDetail.svelte`: Removed `createEventDispatcher`, replaced with `onedit`, `ondelete`, `onnavigate` callback props; converted `let confirmingDelete` to `$state(false)`; updated all Button usages to use `onclick` prop; converted `on:click` on native buttons to `onclick`
- `web/src/lib/components/TaskForm.svelte`: Removed `createEventDispatcher`, replaced with `onsaved` and `oncancel` callback props; converted all 13 form fields and 3 UI state variables to `$state()`; updated `on:submit|preventDefault` to `onsubmit` with inline `e.preventDefault()` call; updated Button to use `onclick`
- `web/src/lib/components/BoardColumn.svelte`: Replaced `export let` props with `$props()`, removed `createEventDispatcher`, replaced with `oncardclick` and `oncardmove` callback props; converted `let dragOver` to `$state(false)`; updated all drag DOM handlers to runes-style attributes
- `web/src/routes/BoardView.svelte`: Removed `createEventDispatcher`, replaced with `onselect` callback prop; converted `lanes`, `taskMap`, `loading`, `error`, `toast` to `$state()`; updated `<BoardColumn>` bindings from `on:cardclick`/`on:cardmove` to `oncardclick`/`oncardmove` props (payload now arrives directly, not via `e.detail`)
- `web/src/routes/ListView.svelte`: Removed `createEventDispatcher`, replaced with `onselect` callback prop; converted all state variables to `$state()`; replaced `$: sorted = ...` reactive statement with `let sorted = $derived(...)`; updated `on:change`, `on:input`, `on:click` handlers to `onchange`, `oninput`, `onclick`
- `web/src/App.svelte`: Removed `<svelte:window on:keydown>`, replaced with `$effect(() => { window.addEventListener('keydown', onKeydown); return () => removeEventListener(...) })`; converted `view`, `selectedTask`, `editingTask`, `showForm`, `lanes` to `$state()`; converted `boardRef` and `listRef` to `$state(null!)` for `bind:this` reactivity; updated all child component bindings from `on:event` to callback props (`onedit`, `ondelete`, `onnavigate`, `onsaved`, `oncancel`, `onselect`); updated svelte-ignore comment names to Svelte 5 underscore format; removed `CustomEvent<T>` unwrapping from handler signatures

### Decisions & Trade-offs

- `Button.svelte` uses an explicit `onclick?: (e: MouseEvent) => void` prop rather than `{...restProps}` spread, keeping the component's interface intentional and type-safe
- `boardRef` and `listRef` in App.svelte use `$state<BoardView>(null!)` — `bind:this` in Svelte 5 requires a reactive variable; the non-null assertion suppresses the type error since the ref is guaranteed valid when used inside an `{#if view === 'board'}` branch
- `TaskForm.svelte` state fields are initialized from `initial` props at component creation time (intentional form-reset-on-open pattern). Svelte 5 emits `state_referenced_locally` warnings for this, but using `$derived` instead would make form fields read-only. The warnings are acceptable noise for this pattern.
- `export async function refresh()` in BoardView and ListView is kept as-is — Svelte 5 still supports exposing methods via `export function` for `bind:this` access

### Follow-up Tasks

- Silence `state_referenced_locally` warnings in TaskForm by wrapping the `$state()` initializers in `untrack()` from `svelte`
