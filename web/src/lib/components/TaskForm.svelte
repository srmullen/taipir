<script lang="ts">
  import { untrack } from 'svelte'
  import { createTask, patchTask, lanesForBoard, boardLabel } from '../api'
  import type { Task, PatchTaskRequest, Board } from '../api'
  import Button from './Button.svelte'
  import Spinner from './Spinner.svelte'

  let {
    initial = {},
    boards = [],
    currentBoard = '',
    mode = 'create',
    onsaved,
    oncancel,
  }: {
    initial?: Partial<Task>
    boards?: Board[]
    currentBoard?: string
    mode?: 'create' | 'edit'
    onsaved?: (task: Task) => void
    oncancel?: () => void
  } = $props()

  // Form fields (seeded once from props; not meant to track later prop changes)
  let name        = $state(untrack(() => initial.name        ?? ''))
  let board       = $state(untrack(() => initial.board       ?? currentBoard))
  let lanes       = $derived(lanesForBoard(boards, board))
  let lane        = $state(untrack(() => initial.lane        ?? (lanesForBoard(boards, board)[0] ?? '')))
  let description = $state(untrack(() => initial.description ?? ''))
  let status      = $state(untrack(() => initial.status      ?? ''))
  let priority    = $state(untrack(() => initial.priority    ?? ''))
  let tags        = $state(untrack(() => initial.tags        ?? ''))
  let assigned_to = $state(untrack(() => initial.assigned_to ?? ''))
  let estimate    = $state(untrack(() => initial.estimate    ?? ''))
  let due_date    = $state(untrack(() => initial.due_date    ?? ''))
  let parent      = $state(untrack(() => initial.parent      ?? ''))
  let depends_on  = $state(untrack(() => initial.depends_on  ?? ''))
  let related     = $state(untrack(() => initial.related     ?? ''))
  let body        = $state(untrack(() => initial.body        ?? ''))

  let submitting = $state(false)
  let nameError  = $state('')
  let apiError   = $state('')

  function optStr(val: string): string | undefined {
    return val.trim() || undefined
  }

  function onBoardChange(newBoard: string) {
    board = newBoard
    lane = lanesForBoard(boards, board)[0] ?? ''
  }

  async function onSubmit() {
    nameError = ''
    apiError = ''

    if (mode === 'create' && !name.trim()) {
      nameError = 'Name is required.'
      return
    }
    if (!lane) {
      apiError = 'Lane is required.'
      return
    }

    submitting = true
    try {
      let saved: Task
      if (mode === 'create') {
        saved = await createTask({
          name: name.trim(),
          lane,
          board,
          description: optStr(description),
          status: optStr(status),
          priority: optStr(priority),
          tags: optStr(tags),
          assigned_to: optStr(assigned_to),
          estimate: optStr(estimate),
          due_date: optStr(due_date),
          parent: optStr(parent),
          depends_on: optStr(depends_on),
          related: optStr(related),
          body: optStr(body),
        })
      } else {
        // Only send changed fields
        const patch: PatchTaskRequest = {}
        if (lane        !== (initial.lane        ?? '')) patch.lane        = lane
        if (description !== (initial.description ?? '')) patch.description = optStr(description) ?? null
        if (status      !== (initial.status      ?? '')) patch.status      = optStr(status) ?? null
        if (priority    !== (initial.priority    ?? '')) patch.priority    = optStr(priority) ?? null
        if (tags        !== (initial.tags        ?? '')) patch.tags        = optStr(tags) ?? null
        if (assigned_to !== (initial.assigned_to ?? '')) patch.assigned_to = optStr(assigned_to) ?? null
        if (estimate    !== (initial.estimate    ?? '')) patch.estimate    = optStr(estimate) ?? null
        if (due_date    !== (initial.due_date    ?? '')) patch.due_date    = optStr(due_date) ?? null
        if (parent      !== (initial.parent      ?? '')) patch.parent      = optStr(parent) ?? null
        if (depends_on  !== (initial.depends_on  ?? '')) patch.depends_on  = optStr(depends_on) ?? null
        if (related     !== (initial.related     ?? '')) patch.related     = optStr(related) ?? null
        if (body        !== (initial.body        ?? '')) patch.body        = optStr(body) ?? null
        saved = await patchTask(initial.name!, patch)
      }
      onsaved?.(saved)
    } catch (e: any) {
      apiError = e.message ?? 'An error occurred'
    } finally {
      submitting = false
    }
  }
</script>

<form class="task-form" onsubmit={e => { e.preventDefault(); onSubmit() }}>
  {#if apiError}
    <div class="error-banner">{apiError}</div>
  {/if}

  <div class="field">
    <label for="f-name">Name <span class="required">*</span></label>
    <input id="f-name" type="text" bind:value={name} readonly={mode === 'edit'} class:readonly={mode === 'edit'} />
    {#if nameError}<span class="field-error">{nameError}</span>{/if}
  </div>

  <div class="field">
    <label for="f-board">Board</label>
    {#if mode === 'edit'}
      <input id="f-board" type="text" value={boardLabel(board)} readonly class="readonly" />
    {:else}
      <select id="f-board" value={board} onchange={e => onBoardChange((e.target as HTMLSelectElement).value)}>
        {#each boards as b (b.name)}
          <option value={b.name}>{boardLabel(b.name)}</option>
        {/each}
      </select>
    {/if}
  </div>

  <div class="field">
    <label for="f-lane">Lane <span class="required">*</span></label>
    <select id="f-lane" bind:value={lane}>
      {#each lanes as l}
        <option value={l}>{l}</option>
      {/each}
    </select>
  </div>

  <div class="field">
    <label for="f-desc">Description</label>
    <input id="f-desc" type="text" bind:value={description} />
  </div>

  <div class="field">
    <label for="f-status">Status</label>
    <input id="f-status" type="text" bind:value={status} />
  </div>

  <div class="field">
    <label for="f-priority">Priority</label>
    <select id="f-priority" bind:value={priority}>
      <option value="">—</option>
      <option value="high">high</option>
      <option value="medium">medium</option>
      <option value="low">low</option>
    </select>
  </div>

  <div class="field">
    <label for="f-tags">Tags</label>
    <input id="f-tags" type="text" bind:value={tags} placeholder="comma-separated" />
  </div>

  <div class="field">
    <label for="f-assigned">Assigned To</label>
    <input id="f-assigned" type="text" bind:value={assigned_to} />
  </div>

  <div class="field">
    <label for="f-estimate">Estimate</label>
    <input id="f-estimate" type="text" bind:value={estimate} />
  </div>

  <div class="field">
    <label for="f-due">Due Date</label>
    <input id="f-due" type="date" bind:value={due_date} />
  </div>

  <div class="field">
    <label for="f-parent">Parent</label>
    <input id="f-parent" type="text" bind:value={parent} />
  </div>

  <div class="field">
    <label for="f-depends">Depends On</label>
    <input id="f-depends" type="text" bind:value={depends_on} placeholder="comma-separated task names" />
  </div>

  <div class="field">
    <label for="f-related">Related</label>
    <input id="f-related" type="text" bind:value={related} placeholder="comma-separated task names" />
  </div>

  <div class="field field-body">
    <label for="f-body">Body (Markdown)</label>
    <textarea id="f-body" bind:value={body} rows="8"></textarea>
  </div>

  <div class="form-actions">
    <Button type="submit" variant="primary" disabled={submitting}>
      {#if submitting}<Spinner />{/if}
      {mode === 'create' ? 'Create' : 'Save'}
    </Button>
    <Button variant="secondary" onclick={() => oncancel?.()}>Cancel</Button>
  </div>
</form>

<style>
  .task-form {
    display: flex;
    flex-direction: column;
    gap: 14px;
  }

  .error-banner {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
  }

  .field {
    display: flex;
    flex-direction: column;
    gap: 4px;
  }

  label {
    font-size: 0.8rem;
    font-weight: 600;
    color: #374151;
  }

  .required { color: #dc2626; }

  input[type="text"],
  input[type="date"],
  select,
  textarea {
    padding: 7px 10px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    font-family: inherit;
    background: #fff;
    color: #111827;
  }

  input.readonly {
    background: #f9fafb;
    color: #6b7280;
    cursor: not-allowed;
  }

  textarea { resize: vertical; }

  .field-error {
    font-size: 0.8rem;
    color: #dc2626;
  }

  .form-actions {
    display: flex;
    gap: 8px;
    align-items: center;
  }
</style>
