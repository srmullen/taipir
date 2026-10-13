---
name: frontend-svelte-use-runes-leaf-components
description: Migrate Badge, Button, Spinner, and TaskCard to Svelte 5 runes syntax.
board: main
lane: done
status: complete
tags: frontend
created-at: "2026-02-25"
created-by: Claude
parent: frontend-svelte-use-runes
---

# Goals

- Replace `export let` with `$props()` in Badge, Button, and TaskCard
- Replace `on:click` event forwarding in Button with a callback prop
- Replace `on:click` / `on:keydown` DOM event handlers with runes-style handlers
- Confirm Spinner.svelte needs no changes (already clean)

# Implementation

## Badge.svelte (`web/src/lib/components/Badge.svelte`)

Change the `<script>` block:

```svelte
<script lang="ts">
  let { label, color = 'default' }: {
    label: string
    color?: 'default' | 'red' | 'yellow' | 'green' | 'blue'
  } = $props()
</script>
```

No template changes needed.

## Button.svelte (`web/src/lib/components/Button.svelte`)

Replace `export let` props and the `on:click` event forwarder with a callback prop.
In Svelte 5 you can spread rest props onto the element to forward all event handlers:

```svelte
<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    variant = 'primary',
    disabled = false,
    type = 'button',
    children,
    ...restProps
  }: {
    variant?: 'primary' | 'secondary' | 'danger'
    disabled?: boolean
    type?: 'button' | 'submit'
    children?: Snippet
    [key: string]: unknown
  } = $props()
</script>

<button {type} {disabled} class="..." {...restProps}>
  {@render children?.()}
</button>
```

Alternatively, if Button currently uses a slot for its content, replace `<slot />` with
`{@render children?.()}` and add `children?: Snippet` to the props type. If it has no
slot/children, just spread restProps onto the element and remove the `on:click` forwarder.

## TaskCard.svelte (`web/src/lib/components/TaskCard.svelte`)

`onClick` is already passed as a prop (not via createEventDispatcher). Migrate to $props
and update the DOM handlers:

```svelte
<script lang="ts">
  import type { Task } from '$lib/api/types'

  let { task, onClick = () => {} }: {
    task: Task
    onClick?: () => void
  } = $props()
</script>
```

In the template change event attributes:
- `on:click={onClick}` → `onclick={onClick}`
- `on:keydown={e => e.key === 'Enter' && onClick()}` → `onkeydown={e => e.key === 'Enter' && onClick()}`

## Spinner.svelte (`web/src/lib/components/Spinner.svelte`)

Verify the file has no `export let`, `$:`, or `createEventDispatcher`. If so, no
changes are required.

# Acceptance Criteria

- `Badge.svelte` has no `export let`; uses `let { ... } = $props()`
- `Button.svelte` has no `export let` or `on:click` event forwarder
- `TaskCard.svelte` has no `export let`; DOM event handlers use the runes-style attribute syntax (`onclick`, `onkeydown`)
- Running `npx svelte-check` (or equivalent) in `web/` reports no migration warnings for these four files
- The app still builds successfully (`npm run build` or `npm run dev` in `web/`)
