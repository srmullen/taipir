<script lang="ts">
  import { marked } from 'marked'
  import DOMPurify from 'dompurify'
  import type { Task } from '../api/types'
  import { boardLabel } from '../api'
  import Button from './Button.svelte'

  let { task, onedit, ondelete, onnavigate }: {
    task: Task
    onedit?: (task: Task) => void
    ondelete?: (task: Task) => void
    onnavigate?: (name: string) => void
  } = $props()

  let confirmingDelete = $state(false)

  function renderBody(body?: string): string {
    if (!body) return ''
    const html = marked.parse(body) as string
    return DOMPurify.sanitize(html)
  }

  function onNavigate(name?: string) {
    if (name) onnavigate?.(name)
  }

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

  function splitLinks(val?: string): string[] {
    if (!val) return []
    return val.split(',').map(s => s.trim()).filter(Boolean)
  }
</script>

<div class="detail">
  <div class="detail-header">
    <div class="title-section">
      <h1 class="task-name">{task.name}</h1>
      {#if task.description}
        <p class="task-desc">{task.description}</p>
      {/if}
    </div>
    <div class="header-actions">
      <Button variant="secondary" onclick={() => onedit?.(task)}>Edit</Button>
      {#if !confirmingDelete}
        <Button variant="danger" onclick={() => (confirmingDelete = true)}>Delete</Button>
      {:else}
        <span class="confirm-msg">Are you sure? This cannot be undone.</span>
        <Button variant="danger" onclick={() => { confirmingDelete = false; ondelete?.(task) }}>Confirm</Button>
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
    </tbody>
  </table>

  {#if task.parent || task.depends_on || task.related}
    <div class="links-section">
      <h3>Links</h3>
      {#if task.parent}
        <div class="link-row">
          <span class="link-label">Parent:</span>
          <button class="link-btn" onclick={() => onNavigate(task.parent)}>{task.parent}</button>
        </div>
      {/if}
      {#if task.depends_on}
        <div class="link-row">
          <span class="link-label">Depends on:</span>
          {#each splitLinks(task.depends_on) as name}
            <button class="link-btn" onclick={() => onNavigate(name)}>{name}</button>
          {/each}
        </div>
      {/if}
      {#if task.related}
        <div class="link-row">
          <span class="link-label">Related:</span>
          {#each splitLinks(task.related) as name}
            <button class="link-btn" onclick={() => onNavigate(name)}>{name}</button>
          {/each}
        </div>
      {/if}
    </div>
  {/if}

  {#if task.body}
    <div class="body-section">
      <h3>Body</h3>
      <div class="markdown-body" contenteditable="false">
        {@html renderBody(task.body)}
      </div>
    </div>
  {/if}
</div>

<style>
  .detail {
    display: flex;
    flex-direction: column;
    gap: 20px;
    padding: 20px;
    height: 100%;
    overflow-y: auto;
  }

  .detail-header {
    display: flex;
    align-items: flex-start;
    justify-content: space-between;
    gap: 16px;
  }

  .title-section { flex: 1; }

  .task-name {
    margin: 0;
    font-size: 1.4rem;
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

  .links-section { display: flex; flex-direction: column; gap: 6px; }
  .links-section h3 { margin: 0; font-size: 1rem; color: #374151; }

  .link-row {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-wrap: wrap;
    font-size: 0.875rem;
  }

  .link-label { color: #6b7280; font-weight: 500; }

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
