---
name: frontend-svelte-use-runes-taskform-untrack
description: Silence state_referenced_locally warnings in TaskForm by using untrack() for $state initializers.
lane: backlog
tags: frontend
created-at: "2026-02-25"
created-by: Claude
parent: frontend-svelte-use-runes
---

# Goals

- Eliminate the `state_referenced_locally` build warnings in `TaskForm.svelte` without changing form behaviour
