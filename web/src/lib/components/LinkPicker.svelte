<script lang="ts">
  import type { Task } from '../api/types'
  import { splitCSV, joinCSV } from '../task-fields'

  // Backs `parent` (mode="single") and `depends-on`/`related`
  // (mode="multi") in TaskPage edit mode. Owns the comma-separated-string
  // <-> chip-list boundary: `value` stays the wire format the caller
  // already round-trips through buildPatch/CreateTaskRequest, same
  // boundary behavior TaskForm had before this component existed.
  let { value = $bindable(''), mode, candidates, placeholder = 'Search tasks…' }: {
    value?: string
    mode: 'single' | 'multi'
    candidates: Task[]
    placeholder?: string
  } = $props()

  let query = $state('')
  let open = $state(false)
  let highlightedIndex = $state(-1)

  let selected = $derived(splitCSV(value))

  let filtered = $derived.by(() => {
    const q = query.trim().toLowerCase()
    return candidates.filter(t => {
      if (selected.includes(t.name)) return false
      if (!q) return true
      return t.name.toLowerCase().includes(q) || (t.description ?? '').toLowerCase().includes(q)
    })
  })

  // Re-highlight nothing whenever the candidate list changes shape (typing,
  // or a selection resetting the query) — arrow keys are what set it.
  $effect(() => {
    filtered
    highlightedIndex = -1
  })

  function select(name: string) {
    value = mode === 'single' ? name : joinCSV([...selected, name])
    query = ''
  }

  function remove(name: string) {
    value = joinCSV(selected.filter(n => n !== name))
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'ArrowDown' || e.key === 'ArrowUp') {
      if (!filtered.length) return
      e.preventDefault()
      open = true
      if (highlightedIndex === -1) {
        highlightedIndex = e.key === 'ArrowDown' ? 0 : filtered.length - 1
      } else {
        const delta = e.key === 'ArrowDown' ? 1 : -1
        highlightedIndex = (highlightedIndex + delta + filtered.length) % filtered.length
      }
    } else if (e.key === 'Enter') {
      // Closed vocabulary — Enter only confirms an explicitly highlighted
      // suggestion, there's no free-typed fallback like TagInput has.
      if (open && highlightedIndex >= 0 && highlightedIndex < filtered.length) {
        e.preventDefault()
        select(filtered[highlightedIndex].name)
      }
    }
  }
</script>

<div class="link-picker">
  {#if selected.length}
    <div class="chips">
      {#each selected as name (name)}
        <span class="chip">
          {name}
          <button type="button" class="chip-remove" aria-label={`Remove ${name}`} onclick={() => remove(name)}>&times;</button>
        </span>
      {/each}
    </div>
  {/if}
  <div class="picker-input-wrap">
    <!-- Deliberately no onfocus={() => open = true}: with three of these
         fields in a row (parent/depends-on/related), auto-opening on mere
         focus meant tabbing through them flashed each one's full candidate
         list open then closed in turn. Typing (or an explicit arrow press)
         is what shows suggestions, matching the "typing... shows
         suggestions" behavior the spec actually asks for. -->
    <input
      type="text"
      class="picker-input"
      bind:value={query}
      aria-label={placeholder}
      {placeholder}
      oninput={() => (open = true)}
      onblur={() => (open = false)}
      onkeydown={onKeydown}
    />
    {#if open && filtered.length}
      <ul class="suggestions">
        {#each filtered as t, i (t.name)}
          <li>
            <button
              type="button"
              class="suggestion"
              class:highlighted={i === highlightedIndex}
              tabindex="-1"
              onmousedown={e => e.preventDefault()}
              onmouseenter={() => (highlightedIndex = i)}
              onclick={() => select(t.name)}
            >
              <span class="suggestion-name">{t.name}</span>
              {#if t.description}<span class="suggestion-desc">{t.description}</span>{/if}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

<style>
  .link-picker {
    display: flex;
    flex-direction: column;
    gap: 6px;
    max-width: 320px;
  }

  .chips {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 6px;
  }

  .chip {
    display: inline-flex;
    align-items: center;
    gap: 4px;
    background: #dbeafe;
    color: #1e40af;
    border-radius: 9999px;
    padding: 2px 6px 2px 10px;
    font-size: 0.8rem;
    font-weight: 500;
  }

  .chip-remove {
    background: none;
    border: none;
    cursor: pointer;
    color: #1e40af;
    font-size: 1rem;
    line-height: 1;
    padding: 0 2px;
  }
  .chip-remove:hover { color: #1e3a8a; }

  .picker-input-wrap {
    position: relative;
  }

  .picker-input {
    width: 100%;
    padding: 6px 9px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    font-family: inherit;
    background: #fff;
    color: #111827;
    box-sizing: border-box;
  }

  .suggestions {
    position: absolute;
    z-index: 10;
    top: calc(100% + 2px);
    left: 0;
    right: 0;
    margin: 0;
    padding: 4px;
    list-style: none;
    background: #fff;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    box-shadow: 0 4px 12px rgba(0, 0, 0, 0.1);
    max-height: 220px;
    overflow-y: auto;
  }

  .suggestion {
    display: flex;
    flex-direction: column;
    align-items: flex-start;
    gap: 1px;
    width: 100%;
    text-align: left;
    background: none;
    border: none;
    border-radius: 4px;
    padding: 6px 8px;
    cursor: pointer;
    font-family: inherit;
  }
  .suggestion:hover,
  .suggestion.highlighted { background: #f3f4f6; }

  .suggestion-name {
    font-size: 0.85rem;
    color: #111827;
  }

  .suggestion-desc {
    font-size: 0.75rem;
    color: #6b7280;
  }
</style>
