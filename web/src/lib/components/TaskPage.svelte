<script lang="ts">
  import { marked } from 'marked'
  import DOMPurify from 'dompurify'
  import { untrack, onMount } from 'svelte'
  import { getTask, listTasks, listUsers, createTask, patchTask, lanesForBoard, boardLabel } from '../api'
  import type { Task, Board, User } from '../api/types'
  import { buildPatch, optStr, splitCSV, distinctTags, type EditableFields } from '../task-fields'
  import Button from './Button.svelte'
  import Spinner from './Spinner.svelte'
  import MarkdownEditor from './MarkdownEditor.svelte'
  import LinkPicker from './LinkPicker.svelte'
  import TagInput from './TagInput.svelte'
  import UserPicker from './UserPicker.svelte'

  let { name, boards = [], currentBoard = '', create = false, onclose, onnavigate, ondelete, oncreated }: {
    name?: string
    boards?: Board[]
    currentBoard?: string
    create?: boolean
    onclose?: () => void
    onnavigate?: (name: string) => void
    ondelete?: (task: Task) => void
    oncreated?: (task: Task) => void
  } = $props()

  function blankEditFields(board: string): EditableFields {
    return {
      lane: lanesForBoard(boards, board)[0] ?? '',
      description: '', status: '', priority: '', tags: '',
      assigned_to: '', estimate: '', due_date: '',
      parent: '', depends_on: '', related: '', body: '',
    }
  }

  let task = $state<Task | null>(null)
  let loading = $state(untrack(() => !create))
  let error = $state('')
  let confirmingDelete = $state(false)

  // Create mode seeds its own blank state once at mount (like TaskForm did);
  // `create`/`currentBoard`/`boards` aren't meant to be tracked afterwards.
  let pageMode = $state<'view' | 'edit'>(untrack(() => create ? 'edit' : 'view'))
  let editFields = $state<EditableFields | null>(untrack(() => create ? blankEditFields(currentBoard) : null))
  let createName = $state('')
  let createBoard = $state(untrack(() => currentBoard))
  let submitting = $state(false)
  let apiError = $state('')
  let laneError = $state('')
  let nameError = $state('')

  $effect(() => {
    const target = name
    // No name yet means we're still in create mode — nothing to fetch.
    if (!target) return
    // Already holding this task (e.g. just created it ourselves) — skip the
    // redundant re-fetch that a `name` prop change would otherwise trigger.
    if (task?.name === target) return
    loading = true
    error = ''
    confirmingDelete = false
    pageMode = 'view'
    editFields = null
    apiError = ''
    laneError = ''
    task = null
    getTask(target)
      .then(t => { if (target === name) task = t })
      .catch(() => { if (target === name) error = `Task "${target}" could not be loaded.` })
      .finally(() => { if (target === name) loading = false })
  })

  const META_FIELDS: { key: keyof Task; label: string }[] = [
    { key: 'created_at',  label: 'Created' },
    { key: 'created_by',  label: 'Created By' },
    { key: 'updated_at',  label: 'Updated' },
  ]

  function renderBody(body?: string): string {
    if (!body) return ''
    return DOMPurify.sanitize(marked.parse(body) as string)
  }

  // A task's own name should never appear among its own link fields.
  function otherLinks(val: string | undefined, selfName: string | undefined): string[] {
    return splitCSV(val).filter(n => n !== selfName)
  }

  let parentLink = $derived(task && task.parent && task.parent !== task.name ? task.parent : '')
  let dependsOnLinks = $derived(otherLinks(task?.depends_on, task?.name))
  let relatedLinks = $derived(otherLinks(task?.related, task?.name))
  let laneBoard = $derived(task ? (task.board ?? '') : createBoard)

  // Full task list for the link pickers, fetched once when TaskPage opens
  // (no filters — cross-board candidates are valid per ADR-0002). The task
  // currently open never appears in its own picker suggestions. A failed
  // fetch just leaves the pickers with no suggestions rather than blocking
  // the rest of the page, which still works off the already-loaded task.
  let allTasks = $state<Task[]>([])
  onMount(() => {
    listTasks().then(ts => { allTasks = ts }).catch(() => {})
  })
  let pickerCandidates = $derived(task ? allTasks.filter(t => t.name !== task!.name) : allTasks)

  // Candidates for the "Assigned To" picker, fetched once the same way
  // (docs/adr/0023-user-web-ui.md) — a failed fetch just leaves the picker
  // with no candidates rather than blocking the rest of the page.
  let allUsers = $state<User[]>([])
  onMount(() => {
    listUsers().then(us => { allUsers = us }).catch(() => {})
  })

  // Distinct tag values already used across the same task list, for the
  // Tags chip input's suggestions (gh-55). Unlike the link pickers this is
  // an open vocabulary — TagInput accepts free-typed values too.
  let tagCandidates = $derived(distinctTags(allTasks))

  function startEdit() {
    if (!task) return
    editFields = {
      lane: task.lane ?? '',
      description: task.description ?? '',
      status: task.status ?? '',
      priority: task.priority ?? '',
      tags: task.tags ?? '',
      assigned_to: task.assigned_to ?? '',
      estimate: task.estimate ?? '',
      due_date: task.due_date ?? '',
      parent: task.parent ?? '',
      depends_on: task.depends_on ?? '',
      related: task.related ?? '',
      body: task.body ?? '',
    }
    apiError = ''
    laneError = ''
    pageMode = 'edit'
  }

  function cancelEdit() {
    // No task loaded means we're mid-create with no prior view state to
    // revert to — close the overlay entirely instead of "reverting" to a
    // view mode that has nothing to show.
    if (!task) {
      onclose?.()
      return
    }
    pageMode = 'view'
    editFields = null
    apiError = ''
    laneError = ''
  }

  function onCreateBoardChange(e: Event) {
    createBoard = (e.target as HTMLSelectElement).value
    if (editFields) editFields.lane = lanesForBoard(boards, createBoard)[0] ?? ''
  }

  async function saveEdit() {
    if (!task || !editFields) return
    laneError = ''
    apiError = ''
    if (!editFields.lane) {
      laneError = 'Lane is required.'
      return
    }

    submitting = true
    try {
      const patch = buildPatch(task, editFields)
      task = await patchTask(task.name, patch)
      pageMode = 'view'
      editFields = null
    } catch (e: any) {
      apiError = e?.message ?? 'An error occurred'
    } finally {
      submitting = false
    }
  }

  async function saveCreate() {
    if (!editFields) return
    nameError = ''
    laneError = ''
    apiError = ''
    if (!createName.trim()) {
      nameError = 'Name is required.'
      return
    }
    if (!editFields.lane) {
      laneError = 'Lane is required.'
      return
    }

    submitting = true
    try {
      const created = await createTask({
        name: createName.trim(),
        lane: editFields.lane,
        board: createBoard,
        description: optStr(editFields.description),
        status: optStr(editFields.status),
        priority: optStr(editFields.priority),
        tags: optStr(editFields.tags),
        assigned_to: optStr(editFields.assigned_to),
        estimate: optStr(editFields.estimate),
        due_date: optStr(editFields.due_date),
        parent: optStr(editFields.parent),
        depends_on: optStr(editFields.depends_on),
        related: optStr(editFields.related),
        body: optStr(editFields.body),
      })
      task = created
      pageMode = 'view'
      editFields = null
      oncreated?.(created)
    } catch (e: any) {
      apiError = e?.message ?? 'An error occurred'
    } finally {
      submitting = false
    }
  }

  function saveCurrent() {
    return task ? saveEdit() : saveCreate()
  }

  // A first Escape in edit mode reverts to view mode (or closes the page
  // entirely, for a fresh create with nothing to revert to — cancelEdit's
  // own branch); a second Escape, now in view mode, closes the page. Both
  // are one listener rather than two nested ones (tried lifting `pageMode`
  // up to a parent instead, but reassigning it from outside caused Svelte
  // to re-run this component's `name` effect and silently revert pageMode
  // back to 'view').
  $effect(() => {
    function onKeydown(e: KeyboardEvent) {
      if (e.key === 'Escape') {
        e.stopPropagation()
        if (pageMode === 'edit') cancelEdit()
        else onclose?.()
      } else if (pageMode === 'edit' && e.key === 'Enter' && (e.metaKey || e.ctrlKey)) {
        // Must work regardless of which field has focus, hence window
        // rather than relying on bubbling from one element. Capturing here
        // (before the event reaches the CodeMirror body editor) and
        // stopping it keeps CodeMirror's own keymap from ever seeing this
        // combo, so it can't swallow the binding or insert a newline. Relies
        // on CodeMirror binding its keymap on its own contentDOM rather than
        // on window/document, so this capture-phase stop pre-empts it.
        e.preventDefault()
        e.stopPropagation()
        saveCurrent()
      }
    }

    window.addEventListener('keydown', onKeydown, true)
    return () => window.removeEventListener('keydown', onKeydown, true)
  })
</script>

<div class="task-page">
  <div class="task-page-topbar">
    <button type="button" class="back-link" onclick={() => onclose?.()}>← Back</button>
  </div>
  {#if loading}
    <div class="task-page-status"><Spinner /></div>
  {:else if error}
    <div class="task-page-status task-page-error">{error}</div>
  {:else if task || pageMode === 'edit'}
    <div class="task-page-header">
      <div class="title-section">
        {#if task}
          <h1 class="task-name">{task.name}</h1>
        {:else}
          <input class="task-name-input" type="text" bind:value={createName} placeholder="Task name" />
          {#if nameError}<span class="field-error">{nameError}</span>{/if}
        {/if}
        {#if pageMode === 'edit'}
          <input class="task-desc-input" type="text" bind:value={editFields!.description} placeholder="Description" />
        {:else if task && task.description}
          <p class="task-desc">{task.description}</p>
        {/if}
      </div>
      <div class="header-actions">
        {#if pageMode === 'edit'}
          <Button variant="primary" onclick={saveCurrent} disabled={submitting}>
            {#if submitting}<Spinner />{/if} {task ? 'Save' : 'Create'}
          </Button>
          <Button variant="secondary" onclick={cancelEdit}>Cancel</Button>
        {:else}
          <Button variant="secondary" onclick={startEdit}>Edit</Button>
          {#if !confirmingDelete}
            <Button variant="danger" onclick={() => (confirmingDelete = true)}>Delete</Button>
          {:else}
            <span class="confirm-msg">Are you sure? This cannot be undone.</span>
            <Button variant="danger" onclick={() => { confirmingDelete = false; ondelete?.(task!) }}>Confirm</Button>
            <Button variant="secondary" onclick={() => (confirmingDelete = false)}>Cancel</Button>
          {/if}
        {/if}
      </div>
    </div>

    {#if apiError}
      <div class="error-banner">{apiError}</div>
    {/if}

    <table class="meta-table">
      <tbody>
        <tr>
          <th>Board</th>
          <td>
            {#if !task}
              <select value={createBoard} onchange={onCreateBoardChange}>
                {#each boards as b (b.name)}
                  <option value={b.name}>{boardLabel(b.name)}</option>
                {/each}
              </select>
            {:else}
              {boardLabel(task.board ?? '')}
            {/if}
          </td>
        </tr>

        <tr>
          <th>Lane</th>
          <td>
            {#if pageMode === 'edit'}
              <select bind:value={editFields!.lane}>
                {#each lanesForBoard(boards, laneBoard) as l}
                  <option value={l}>{l}</option>
                {/each}
              </select>
              {#if laneError}<span class="field-error">{laneError}</span>{/if}
            {:else}
              {task?.lane}
            {/if}
          </td>
        </tr>

        {#if pageMode === 'edit' || task?.status}
          <tr>
            <th>Status</th>
            <td>
              {#if pageMode === 'edit'}
                <input type="text" bind:value={editFields!.status} />
              {:else}
                {task?.status}
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || task?.priority}
          <tr>
            <th>Priority</th>
            <td>
              {#if pageMode === 'edit'}
                <select bind:value={editFields!.priority}>
                  <option value="">—</option>
                  <option value="high">high</option>
                  <option value="medium">medium</option>
                  <option value="low">low</option>
                </select>
              {:else}
                {task?.priority}
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || task?.tags}
          <tr>
            <th>Tags</th>
            <td>
              {#if pageMode === 'edit'}
                <TagInput bind:value={editFields!.tags} candidates={tagCandidates} placeholder="Add tag…" />
              {:else}
                {task?.tags}
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || task?.assigned_to}
          <tr>
            <th>Assigned To</th>
            <td>
              {#if pageMode === 'edit'}
                <UserPicker bind:value={editFields!.assigned_to} users={allUsers} />
              {:else}
                {task?.assigned_to}
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || task?.estimate}
          <tr>
            <th>Estimate</th>
            <td>
              {#if pageMode === 'edit'}
                <input type="text" bind:value={editFields!.estimate} />
              {:else}
                {task?.estimate}
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || task?.due_date}
          <tr>
            <th>Due Date</th>
            <td>
              {#if pageMode === 'edit'}
                <input type="date" bind:value={editFields!.due_date} />
              {:else}
                {task?.due_date}
              {/if}
            </td>
          </tr>
        {/if}

        {#each META_FIELDS as f}
          {#if task && task[f.key]}
            <tr>
              <th>{f.label}</th>
              <td>{task[f.key]}</td>
            </tr>
          {/if}
        {/each}

        {#if pageMode === 'edit' || parentLink}
          <tr>
            <th>Parent</th>
            <td>
              {#if pageMode === 'edit'}
                <LinkPicker bind:value={editFields!.parent} mode="single" candidates={pickerCandidates} placeholder="Search tasks…" />
              {:else}
                <button class="link-btn" onclick={() => onnavigate?.(parentLink)}>{parentLink}</button>
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || dependsOnLinks.length}
          <tr>
            <th>Depends On</th>
            <td class:link-cell={pageMode !== 'edit'}>
              {#if pageMode === 'edit'}
                <LinkPicker bind:value={editFields!.depends_on} mode="multi" candidates={pickerCandidates} placeholder="Search tasks…" />
              {:else}
                {#each dependsOnLinks as n}
                  <button class="link-btn" onclick={() => onnavigate?.(n)}>{n}</button>
                {/each}
              {/if}
            </td>
          </tr>
        {/if}

        {#if pageMode === 'edit' || relatedLinks.length}
          <tr>
            <th>Related</th>
            <td class:link-cell={pageMode !== 'edit'}>
              {#if pageMode === 'edit'}
                <LinkPicker bind:value={editFields!.related} mode="multi" candidates={pickerCandidates} placeholder="Search tasks…" />
              {:else}
                {#each relatedLinks as n}
                  <button class="link-btn" onclick={() => onnavigate?.(n)}>{n}</button>
                {/each}
              {/if}
            </td>
          </tr>
        {/if}
      </tbody>
    </table>

    {#if pageMode === 'edit'}
      <div class="body-section">
        <h3>Body</h3>
        <MarkdownEditor bind:value={editFields!.body} />
      </div>
    {:else if task && task.body}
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
    max-width: 900px;
    width: 100%;
    margin: 0 auto;
  }

  .task-page-topbar {
    display: flex;
  }

  .back-link {
    background: none;
    border: none;
    padding: 0;
    color: #2563eb;
    font-size: 0.875rem;
    cursor: pointer;
  }
  .back-link:hover { color: #1d4ed8; }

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

  .task-desc-input {
    margin: 6px 0 0;
    width: 100%;
    max-width: 420px;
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

  .error-banner {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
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

  .field-error {
    display: block;
    font-size: 0.8rem;
    color: #dc2626;
    margin-top: 2px;
  }

  .task-desc-input,
  .task-name-input,
  .meta-table input[type="text"],
  .meta-table input[type="date"],
  .meta-table select {
    padding: 6px 9px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    font-family: inherit;
    background: #fff;
    color: #111827;
    width: 100%;
    max-width: 320px;
  }

  .task-name-input {
    font-size: 1.5rem;
    font-weight: 700;
    max-width: 420px;
  }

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
