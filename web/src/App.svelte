<script lang="ts">
  import { onMount } from 'svelte'
  import { getLanes, getTask, deleteTask } from './lib/api'
  import type { Task } from './lib/api'
  import BoardView from './routes/BoardView.svelte'
  import ListView from './routes/ListView.svelte'
  import { TaskDetail, TaskForm, Button } from './lib/components'

  let view: 'board' | 'list' = 'board'
  let selectedTask: Task | null = null
  let editingTask: Task | null = null
  let showForm = false
  let lanes: string[] = []

  let boardRef: BoardView
  let listRef: ListView

  onMount(async () => {
    try {
      lanes = await getLanes()
    } catch {}
  })

  function openCreate() {
    editingTask = null
    showForm = true
  }

  function closeModal() {
    showForm = false
    editingTask = null
  }

  async function onFormSaved(e: CustomEvent<Task>) {
    const saved = e.detail
    showForm = false
    editingTask = null
    selectedTask = saved
    await refresh()
  }

  async function onEdit(e: CustomEvent<Task>) {
    editingTask = e.detail
    showForm = true
  }

  async function onDelete(e: CustomEvent<Task>) {
    const task = e.detail
    try {
      await deleteTask(task.name)
    } catch {}
    selectedTask = null
    await refresh()
  }

  async function onNavigate(e: CustomEvent<string>) {
    try {
      selectedTask = await getTask(e.detail)
    } catch {}
  }

  function onSelect(e: CustomEvent<Task>) {
    selectedTask = e.detail
  }

  async function refresh() {
    if (view === 'board' && boardRef) await boardRef.refresh()
    if (view === 'list' && listRef) await listRef.refresh()
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      if (showForm) closeModal()
      else selectedTask = null
    }
  }
</script>

<svelte:window on:keydown={onKeydown} />

<header class="app-header">
  <span class="app-title">taipir</span>
  <div class="view-toggle">
    <button class:active={view === 'board'} on:click={() => { view = 'board'; refresh() }}>Board</button>
    <button class:active={view === 'list'}  on:click={() => { view = 'list';  refresh() }}>List</button>
  </div>
  <Button variant="primary" on:click={openCreate}>+ New Task</Button>
</header>

<div class="app-body">
  <div class="main-content">
    {#if view === 'board'}
      <BoardView bind:this={boardRef} on:select={onSelect} />
    {:else}
      <ListView bind:this={listRef} on:select={onSelect} />
    {/if}
  </div>

  {#if selectedTask}
    <!-- svelte-ignore a11y-click-events-have-key-events -->
    <!-- svelte-ignore a11y-no-static-element-interactions -->
    <div class="panel-backdrop" on:click|self={() => (selectedTask = null)}>
      <aside class="detail-panel">
        <TaskDetail
          task={selectedTask}
          on:edit={onEdit}
          on:delete={onDelete}
          on:navigate={onNavigate}
        />
      </aside>
    </div>
  {/if}
</div>

{#if showForm}
  <!-- svelte-ignore a11y-click-events-have-key-events -->
  <!-- svelte-ignore a11y-no-static-element-interactions -->
  <div class="modal-overlay" on:click|self={closeModal}>
    <div class="modal">
      <h2 class="modal-title">{editingTask ? 'Edit Task' : 'New Task'}</h2>
      <TaskForm
        initial={editingTask ?? {}}
        {lanes}
        mode={editingTask ? 'edit' : 'create'}
        on:saved={onFormSaved}
        on:cancel={closeModal}
      />
    </div>
  </div>
{/if}

<style>
  .app-header {
    display: flex;
    align-items: center;
    gap: 12px;
    padding: 0 20px;
    height: 52px;
    background: #fff;
    border-bottom: 1px solid #e5e7eb;
    flex-shrink: 0;
  }

  .app-title {
    font-size: 1.1rem;
    font-weight: 700;
    color: #2563eb;
    margin-right: auto;
  }

  .view-toggle {
    display: flex;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    overflow: hidden;
  }

  .view-toggle button {
    padding: 5px 14px;
    font-size: 0.875rem;
    background: #fff;
    border: none;
    cursor: pointer;
    color: #374151;
    font-weight: 500;
  }

  .view-toggle button + button {
    border-left: 1px solid #d1d5db;
  }

  .view-toggle button.active {
    background: #2563eb;
    color: #fff;
  }

  .app-body {
    display: flex;
    flex: 1;
    overflow: hidden;
    position: relative;
  }

  .main-content {
    flex: 1;
    padding: 16px;
    overflow: hidden;
    display: flex;
    flex-direction: column;
  }

  .panel-backdrop {
    position: absolute;
    inset: 0;
    background: rgba(0, 0, 0, 0.15);
    display: flex;
    justify-content: flex-end;
    z-index: 10;
  }

  .detail-panel {
    width: 420px;
    max-width: 90vw;
    background: #fff;
    border-left: 1px solid #e5e7eb;
    height: 100%;
    overflow-y: auto;
    box-shadow: -4px 0 16px rgba(0,0,0,0.06);
  }

  .modal-overlay {
    position: fixed;
    inset: 0;
    background: rgba(0, 0, 0, 0.4);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 50;
  }

  .modal {
    background: #fff;
    border-radius: 12px;
    padding: 24px;
    width: 560px;
    max-width: 95vw;
    max-height: 90vh;
    overflow-y: auto;
    box-shadow: 0 20px 60px rgba(0,0,0,0.2);
    display: flex;
    flex-direction: column;
    gap: 16px;
  }

  .modal-title {
    font-size: 1.1rem;
    font-weight: 700;
    color: #111827;
  }
</style>
