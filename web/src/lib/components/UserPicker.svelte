<script lang="ts">
  import type { User } from '../api/types'

  // Backs `assigned-to` in TaskPage edit mode and the `assigned` filter on
  // BoardView/ListView (docs/adr/0023-user-web-ui.md, Variant A). Unlike
  // LinkPicker/TagInput, this is a closed vocabulary with no typeahead —
  // a button opens a grouped (Humans/Agents) dropdown of avatar+name rows,
  // and there's no free-text fallback on any surface that uses it.
  let { value = $bindable(''), users, placeholder = 'Unassigned', clearLabel = 'Unassigned', compact = false, onchange }: {
    value?: string
    users: User[]
    placeholder?: string
    clearLabel?: string
    compact?: boolean
    onchange?: (value: string) => void
  } = $props()

  let open = $state(false)

  let humans = $derived(users.filter(u => u.kind === 'human'))
  let agents = $derived(users.filter(u => u.kind === 'agent'))

  function initials(name: string): string {
    const parts = name.split(/[\s-]+/).filter(Boolean)
    if (parts.length < 2) return name.slice(0, 2).toUpperCase()
    return (parts[0][0] + parts[1][0]).toUpperCase()
  }

  function select(name: string) {
    value = name
    open = false
    onchange?.(value)
  }

  function clear() {
    value = ''
    open = false
    onchange?.(value)
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      open = false
    }
  }
</script>

<div class="user-picker" class:compact>
  <button
    type="button"
    class="picker-trigger"
    class:placeholder={!value}
    aria-haspopup="listbox"
    aria-expanded={open}
    onclick={() => (open = !open)}
    onblur={() => (open = false)}
    onkeydown={onKeydown}
  >
    <span class="trigger-label">{value || placeholder}</span>
    <span class="chevron">&#9662;</span>
  </button>
  {#if open}
    <ul class="user-menu" role="listbox">
      <li>
        <button
          type="button"
          class="user-option clear-option"
          tabindex="-1"
          onmousedown={e => e.preventDefault()}
          onclick={clear}
        >
          {clearLabel}
        </button>
      </li>
      {#if humans.length}
        <li class="group-label">Humans</li>
        {#each humans as u (u.name)}
          <li>
            <button
              type="button"
              class="user-option"
              tabindex="-1"
              onmousedown={e => e.preventDefault()}
              onclick={() => select(u.name)}
            >
              <span class="avatar avatar-human">{initials(u.name)}</span>
              {u.name}
            </button>
          </li>
        {/each}
      {/if}
      {#if agents.length}
        <li class="group-label">Agents</li>
        {#each agents as u (u.name)}
          <li>
            <button
              type="button"
              class="user-option"
              tabindex="-1"
              onmousedown={e => e.preventDefault()}
              onclick={() => select(u.name)}
            >
              <span class="avatar avatar-agent">{initials(u.name)}</span>
              {u.name}
            </button>
          </li>
        {/each}
      {/if}
      {#if !humans.length && !agents.length}
        <li class="empty">No users found</li>
      {/if}
    </ul>
  {/if}
</div>

<style>
  .user-picker {
    position: relative;
    display: inline-block;
    width: 100%;
    max-width: 320px;
  }

  .user-picker.compact {
    max-width: 160px;
  }

  .picker-trigger {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
    width: 100%;
    padding: 6px 10px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    font-family: inherit;
    background: #fff;
    color: #111827;
    cursor: pointer;
    box-sizing: border-box;
  }
  .picker-trigger:hover { border-color: #9ca3af; }
  .picker-trigger.placeholder { color: #9ca3af; }

  .trigger-label {
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }

  .chevron {
    font-size: 0.65rem;
    color: #6b7280;
    flex-shrink: 0;
  }

  .user-menu {
    position: absolute;
    z-index: 10;
    top: calc(100% + 2px);
    left: 0;
    min-width: 200px;
    margin: 0;
    padding: 4px;
    list-style: none;
    background: #fff;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    max-height: 260px;
    overflow-y: auto;
  }

  .group-label {
    padding: 6px 8px 2px;
    font-size: 0.7rem;
    font-weight: 600;
    text-transform: uppercase;
    letter-spacing: 0.03em;
    color: #9ca3af;
  }

  .user-option {
    display: flex;
    align-items: center;
    gap: 8px;
    width: 100%;
    text-align: left;
    background: none;
    border: none;
    border-radius: 4px;
    padding: 6px 8px;
    cursor: pointer;
    font-family: inherit;
    font-size: 0.85rem;
    color: #111827;
  }
  .user-option:hover { background: #f3f4f6; }

  .clear-option { color: #6b7280; font-style: italic; }

  .avatar {
    display: inline-flex;
    align-items: center;
    justify-content: center;
    width: 20px;
    height: 20px;
    border-radius: 9999px;
    font-size: 0.65rem;
    font-weight: 600;
    flex-shrink: 0;
  }
  .avatar-human { background: #dbeafe; color: #1e40af; }
  .avatar-agent { background: #ede9fe; color: #6d28d9; }

  .empty {
    padding: 8px;
    font-size: 0.8rem;
    color: #9ca3af;
  }
</style>
