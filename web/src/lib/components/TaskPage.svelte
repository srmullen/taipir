<script lang="ts">
  import { marked } from 'marked'
  import DOMPurify from 'dompurify'
  import { getTask, boardLabel } from '../api'
  import type { Task } from '../api/types'
  import Button from './Button.svelte'
  import Spinner from './Spinner.svelte'

  let { name, onclose, onnavigate, ondelete }: {
    name: string
    onclose?: () => void
    onnavigate?: (name: string) => void
    ondelete?: (task: Task) => void
  } = $props()

  let task = $state<Task | null>(null)
  let loading = $state(true)
  let error = $state('')
  let confirmingDelete = $state(false)

  $effect(() => {
    const target = name
    loading = true
    error = ''
    confirmingDelete = false
    task = null
    getTask(target)
      .then(t => { if (target === name) task = t })
      .catch(() => { if (target === name) error = `Task "${target}" could not be loaded.` })
      .finally(() => { if (target === name) loading = false })
  })

  const META_FIELDS: { key: keyof Task; label: string }[] = [
    { key: 'lane',        label: 'Lane' },
    { key: 'status',      label: 'Status' },
    { key: 'priority',    label: 'Priority' },
    { key: 'tags',        label: 'Tags' },
    { key: 'assigned_to', label: 'Assigned To' },
    { key: 'estimate',    label: 'Estimate' },
    { key: 'due_date',    label: 'Due Date' },
    { key: 'created_at',  label: 'Created' },
    { key: 'created_by',  label: 'Created By' },
    { key: 'updated_at',  label: 'Updated' },
  ]

  function renderBody(body?: string): string {
    if (!body) return ''
    return DOMPurify.sanitize(marked.parse(body) as string)
  }

  function splitLinks(val?: string): string[] {
    if (!val) return []
    return val.split(',').map(s => s.trim()).filter(Boolean)
  }

  // A task's own name should never appear among its own link fields.
  function otherLinks(val: string | undefined, selfName: string | undefined): string[] {
    return splitLinks(val).filter(n => n !== selfName)
  }

  let parentLink = $derived(task && task.parent && task.parent !== task.name ? task.parent : '')
  let dependsOnLinks = $derived(otherLinks(task?.depends_on, task?.name))
  let relatedLinks = $derived(otherLinks(task?.related, task?.name))
</script>

<div class="task-page">
  {#if loading}
    <div class="task-page-status"><Spinner /></div>
  {:else if error}
    <div class="task-page-status task-page-error">{error}</div>
  {:else if task}
    <div class="task-page-header">
      <div class="title-section">
        <h1 class="task-name">{task.name}</h1>
        {#if task.description}
          <p class="task-desc">{task.description}</p>
        {/if}
      </div>
      <div class="header-actions">
        {#if !confirmingDelete}
          <Button variant="danger" onclick={() => (confirmingDelete = true)}>Delete</Button>
        {:else}
          <span class="confirm-msg">Are you sure? This cannot be undone.</span>
          <Button variant="danger" onclick={() => { confirmingDelete = false; ondelete?.(task!) }}>Confirm</Button>
          <Button variant="secondary" onclick={() => (confirmingDelete = false)}>Cancel</Button>
        {/if}
      </div>
    </div>

    <table class="meta-table">
      <tbody>
        <tr>
          <th>Board</th>
          <td>{boardLabel(task.board ?? '')}</td>
        </tr>
        {#each META_FIELDS as f}
          {#if task[f.key]}
            <tr>
              <th>{f.label}</th>
              <td>{task[f.key]}</td>
            </tr>
          {/if}
        {/each}
        {#if parentLink}
          <tr>
            <th>Parent</th>
            <td><button class="link-btn" onclick={() => onnavigate?.(parentLink)}>{parentLink}</button></td>
          </tr>
        {/if}
        {#if dependsOnLinks.length}
          <tr>
            <th>Depends On</th>
            <td class="link-cell">
              {#each dependsOnLinks as n}
                <button class="link-btn" onclick={() => onnavigate?.(n)}>{n}</button>
              {/each}
            </td>
          </tr>
        {/if}
        {#if relatedLinks.length}
          <tr>
            <th>Related</th>
            <td class="link-cell">
              {#each relatedLinks as n}
                <button class="link-btn" onclick={() => onnavigate?.(n)}>{n}</button>
              {/each}
            </td>
          </tr>
        {/if}
      </tbody>
    </table>

    {#if task.body}
      <div class="body-section">
        <h3>Body</h3>
        <div class="markdown-body">
          {@html renderBody(task.body)}
        </div>
      </div>
    {/if}
  {/if}
</div>

<style>
  .task-page {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 28px;
  }

  .task-page-status {
    display: flex;
    justify-content: center;
    padding: 40px 0;
  }

  .task-page-error {
    color: #dc2626;
    font-size: 0.9rem;
  }

  .task-page-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
  }

  .title-section { flex: 1; }

  .task-name {
    margin: 0;
    font-size: 1.5rem;
    font-weight: 700;
    color: #111827;
  }

  .task-desc {
    margin: 4px 0 0;
    color: #6b7280;
    font-size: 0.9rem;
  }

  .header-actions {
    display: flex;
    gap: 8px;
    align-items: center;
    flex-wrap: wrap;
  }

  .confirm-msg {
    font-size: 0.8rem;
    color: #dc2626;
    font-weight: 500;
  }

  .meta-table {
    border-collapse: collapse;
    font-size: 0.875rem;
    width: 100%;
  }

  .meta-table th {
    text-align: left;
    padding: 6px 12px 6px 0;
    color: #6b7280;
    font-weight: 500;
    width: 140px;
    vertical-align: top;
  }

  .meta-table td {
    padding: 6px 0;
    color: #111827;
  }

  .meta-table tr + tr th,
  .meta-table tr + tr td {
    border-top: 1px solid #f3f4f6;
  }

  .link-cell {
    display: flex;
    flex-wrap: wrap;
    gap: 4px 10px;
  }

  .link-btn {
    background: none;
    border: none;
    color: #2563eb;
    cursor: pointer;
    font-size: 0.875rem;
    padding: 0;
    text-decoration: underline;
  }
  .link-btn:hover { color: #1d4ed8; }

  .body-section { display: flex; flex-direction: column; gap: 8px; }
  .body-section h3 { margin: 0; font-size: 1rem; color: #374151; }

  .markdown-body {
    font-size: 0.9rem;
    line-height: 1.6;
    color: #374151;
  }

  :global(.markdown-body h1) { font-size: 1.3rem; margin: 12px 0 6px; }
  :global(.markdown-body h2) { font-size: 1.1rem; margin: 10px 0 5px; }
  :global(.markdown-body h3) { font-size: 1rem; margin: 8px 0 4px; }
  :global(.markdown-body p)  { margin: 6px 0; }
  :global(.markdown-body ul, .markdown-body ol) { padding-left: 20px; margin: 6px 0; }
  :global(.markdown-body code) {
    background: #f3f4f6;
    padding: 1px 5px;
    border-radius: 4px;
    font-family: monospace;
    font-size: 0.85em;
  }
  :global(.markdown-body pre) {
    background: #f3f4f6;
    padding: 12px;
    border-radius: 6px;
    overflow-x: auto;
  }
  :global(.markdown-body pre code) { background: none; padding: 0; }
</style>
