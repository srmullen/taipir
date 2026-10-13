---
name: frontend-shared-components
description: TaskCard and shared UI primitives (Badge, Button, Spinner) used by both list and board views.
board: main
lane: done
status: complete
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
depends-on: frontend-api-client
---

# Goals

- Build a `TaskCard` component that renders a single task's key fields
- Build lightweight shared primitives: `Badge`, `Button`, `Spinner`
- Keep styling scoped with Svelte's built-in `<style>` blocks; no external CSS framework required

# Implementation

**`web/src/lib/components/TaskCard.svelte`**

Props:
```ts
export let task: Task          // from lib/api/types
export let onClick: () => void = () => {}
```

Rendered fields (at minimum):
- `task.name` — as the card title (bold)
- `task.description` — subtitle, truncated to one line
- `task.lane` — shown as a `Badge`
- `task.priority` — shown as a `Badge` (only if set), color-coded: high=red, medium=yellow, low=green
- `task.status` — shown as a `Badge` (only if set)
- `task.assigned_to` — small text at the bottom (only if set)

The whole card is clickable (calls `onClick`).

---

**`web/src/lib/components/Badge.svelte`**

Props:
```ts
export let label: string
export let color: 'default' | 'red' | 'yellow' | 'green' | 'blue' = 'default'
```

Renders a small pill/chip with label and appropriate background.

---

**`web/src/lib/components/Button.svelte`**

Props:
```ts
export let variant: 'primary' | 'secondary' | 'danger' = 'primary'
export let disabled: boolean = false
export let type: 'button' | 'submit' = 'button'
```

Forwards all DOM events with `on:click` etc.

---

**`web/src/lib/components/Spinner.svelte`**

Simple CSS-only loading spinner. No props needed.

---

Export all from `web/src/lib/components/index.ts`:
```ts
export { default as TaskCard } from './TaskCard.svelte'
export { default as Badge } from './Badge.svelte'
export { default as Button } from './Button.svelte'
export { default as Spinner } from './Spinner.svelte'
```

# Acceptance Criteria

- `npm run build` inside `web/` completes without TypeScript or Svelte compiler errors
- `TaskCard` renders without errors when given a `Task` object with only `name` and `lane` set (all optional fields absent)
- `Badge` renders with each valid `color` value
- `Button` forwards click events to a parent handler
- Priority badge is red for `high`, yellow for `medium`, green for `low`
