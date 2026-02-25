<script lang="ts">
  import type { Snippet } from 'svelte'

  let {
    variant = 'primary',
    disabled = false,
    type = 'button',
    onclick,
    children,
  }: {
    variant?: 'primary' | 'secondary' | 'danger'
    disabled?: boolean
    type?: 'button' | 'submit'
    onclick?: (e: MouseEvent) => void
    children?: Snippet
  } = $props()
</script>

<button
  {type}
  {disabled}
  class="btn btn-{variant}"
  {onclick}
>
  {@render children?.()}
</button>

<style>
  .btn {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    padding: 6px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
    font-weight: 500;
    cursor: pointer;
    border: 1px solid transparent;
    transition: opacity 0.15s;
  }
  .btn:disabled { opacity: 0.5; cursor: not-allowed; }
  .btn-primary   { background: #2563eb; color: #fff; }
  .btn-primary:hover:not(:disabled) { background: #1d4ed8; }
  .btn-secondary { background: #f3f4f6; color: #374151; border-color: #d1d5db; }
  .btn-secondary:hover:not(:disabled) { background: #e5e7eb; }
  .btn-danger    { background: #dc2626; color: #fff; }
  .btn-danger:hover:not(:disabled) { background: #b91c1c; }
</style>
