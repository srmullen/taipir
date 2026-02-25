---
name: frontend-svelte-use-runes
description: Upgrade the frontend to use svelte runes rather than the old syntax.
lane: todo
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
