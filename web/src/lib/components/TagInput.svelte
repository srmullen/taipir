<script lang="ts">
  import { splitCSV, joinCSV } from '../task-fields'

  // Backs `tags` in TaskPage edit mode (gh-55). Unlike LinkPicker, this is
  // an open vocabulary: `candidates` only seed suggestions, typing a value
  // that matches nothing is still accepted as a new chip on Enter/comma.
  // Owns the same comma-separated-string <-> chip-list wire boundary.
  let { value = $bindable(''), candidates, placeholder = 'Add tag…', onchange }: {
    value?: string
    candidates: string[]
    placeholder?: string
    onchange?: (value: string) => void
  } = $props()

  let query = $state('')
  let open = $state(false)
  let highlightedIndex = $state(-1)

  let selected = $derived(splitCSV(value))

  let filtered = $derived.by(() => {
    const q = query.trim().toLowerCase()
    return candidates.filter(c => {
      if (selected.includes(c)) return false
      return q === '' ? true : c.toLowerCase().includes(q)
    })
  })

  // Re-highlight nothing whenever the candidate list changes shape (typing,
  // or a selection resetting the query) — arrow keys are what set it.
  $effect(() => {
    filtered
    highlightedIndex = -1
  })

  function addTag(raw: string) {
    const tag = raw.trim()
    query = ''
    if (!tag || selected.includes(tag)) return
    value = joinCSV([...selected, tag])
    onchange?.(value)
  }

  function remove(tag: string) {
    value = joinCSV(selected.filter(t => t !== tag))
    onchange?.(value)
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
    } else if (e.key === 'Enter' || e.key === ',') {
      e.preventDefault()
      if (open && highlightedIndex >= 0 && highlightedIndex < filtered.length) {
        addTag(filtered[highlightedIndex])
      } else {
        addTag(query)
      }
    }
  }
</script>

<div class="tag-input">
  {#if selected.length}
    <div class="chips">
      {#each selected as tag (tag)}
        <span class="chip">
          {tag}
          <button type="button" class="chip-remove" aria-label={`Remove ${tag}`} onclick={() => remove(tag)}>&times;</button>
        </span>
      {/each}
    </div>
  {/if}
  <div class="picker-input-wrap">
    <!-- Deliberately no onfocus={() => open = true}: auto-opening on mere
         focus meant tabbing into this field flashed the full candidate list
         open every time, even before typing anything. Typing (or an
         explicit arrow press) is what shows suggestions, matching the
         "typing... shows suggestions" behavior the spec actually asks for. -->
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
        {#each filtered as tag, i (tag)}
          <li>
            <button
              type="button"
              class="suggestion"
              class:highlighted={i === highlightedIndex}
              tabindex="-1"
              onmousedown={e => e.preventDefault()}
              onmouseenter={() => (highlightedIndex = i)}
              onclick={() => addTag(tag)}
            >
              {tag}
            </button>
          </li>
        {/each}
      </ul>
    {/if}
  </div>
</div>

<style>
  .tag-input {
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
    background: #e5e7eb;
    color: #374151;
    border-radius: 9999px;
    padding: 2px 6px 2px 10px;
    font-size: 0.8rem;
    font-weight: 500;
  }

  .chip-remove {
    background: none;
    border: none;
    cursor: pointer;
    color: #374151;
    font-size: 1rem;
    line-height: 1;
    padding: 0 2px;
  }
  .chip-remove:hover { color: #111827; }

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
    display: block;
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
  .suggestion:hover,
  .suggestion.highlighted { background: #f3f4f6; }
</style>
