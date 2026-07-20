<script lang="ts">
  import { onMount } from 'svelte'
  import { getBoards, getTask, deleteTask, lanesForBoard, boardLabel } from './lib/api'
  import type { Board, Task } from './lib/api'
  import BoardView from './routes/BoardView.svelte'
  import ListView from './routes/ListView.svelte'
  import { TaskDetail, TaskForm, Button } from './lib/components'

  let view = $state<'board' | 'list'>('board')
  let selectedTask = $state<Task | null>(null)
  let editingTask = $state<Task | null>(null)
  let showForm = $state(false)
  let lanes = $state<string[]>([])
  let boards = $state<Board[]>([])
  let currentBoard = $state('')

  let boardRef = $state<BoardView>(null!)
  let listRef = $state<ListView>(null!)

  onMount(async () => {
    try {
      boards = await getBoards()
      const boardParam = new URLSearchParams(window.location.search).get('board')
      // An unrecognized board (renamed/removed since the link was made) is
      // treated as absent — fall back to the default board silently.
      if (boardParam !== null && boards.some(b => b.name === boardParam)) {
        currentBoard = boardParam
      } else if (boardParam !== null) {
        // Stale/invalid param — scrub it so the URL matches what's on screen.
        syncBoardToUrl(currentBoard)
      }
      lanes = lanesForBoard(boards, currentBoard)
    } catch {}
  })

  function syncBoardToUrl(board: string) {
    const url = new URL(window.location.href)
    if (board) url.searchParams.set('board', board)
    else url.searchParams.delete('board')
    history.replaceState(history.state, '', url)
  }

  function onBoardChange(board: string) {
    // BoardView reacts to its `board` prop changing on its own (no refresh()
    // call needed here) — see the effect in BoardView.svelte.
    currentBoard = board
    syncBoardToUrl(board)
  }

  $effect(() => {
    window.addEventListener('keydown', onKeydown)
    return () => window.removeEventListener('keydown', onKeydown)
  })

  function openCreate() {
    editingTask = null
    showForm = true
  }

  function closeModal() {
    showForm = false
    editingTask = null
  }

  async function onFormSaved(saved: Task) {
    showForm = false
    editingTask = null
    selectedTask = saved
    await refresh()
  }

  async function onEdit(task: Task) {
    editingTask = task
    showForm = true
  }

  async function onDelete(task: Task) {
    try {
      await deleteTask(task.name)
    } catch {}
    selectedTask = null
    await refresh()
  }

  async function onNavigate(name: string) {
    try {
      selectedTask = await getTask(name)
    } catch {}
  }

  function onSelect(task: Task) {
    selectedTask = task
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

<header class="app-header">
  <span class="app-title">taipir</span>
  {#if boards.length > 1}
    <select
      class="board-switcher"
      aria-label="Board"
      value={currentBoard}
      onchange={e => onBoardChange((e.target as HTMLSelectElement).value)}
    >
      {#each boards as b (b.name)}
        <option value={b.name}>{boardLabel(b.name)}</option>
      {/each}
    </select>
  {/if}
  <div class="view-toggle">
    <button class:active={view === 'board'} onclick={() => { view = 'board'; refresh() }}>Board</button>
    <button class:active={view === 'list'}  onclick={() => { view = 'list';  refresh() }}>List</button>
  </div>
  <Button variant="primary" onclick={openCreate}>+ New Task</Button>
</header>

<div class="app-body">
  <div class="main-content">
    {#if view === 'board'}
      <BoardView bind:this={boardRef} board={currentBoard} onselect={onSelect} />
    {:else}
      <ListView bind:this={listRef} board={currentBoard} onselect={onSelect} onboardchange={onBoardChange} />
    {/if}
  </div>

  {#if selectedTask}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="panel-backdrop" onclick={e => { if (e.target === e.currentTarget) selectedTask = null }}>
      <aside class="detail-panel">
        <TaskDetail
          task={selectedTask}
          onedit={onEdit}
          ondelete={onDelete}
          onnavigate={onNavigate}
        />
      </aside>
    </div>
  {/if}
</div>

{#if showForm}
  <!-- svelte-ignore a11y_click_events_have_key_events -->
  <!-- svelte-ignore a11y_no_static_element_interactions -->
  <div class="modal-overlay" onclick={e => { if (e.target === e.currentTarget) closeModal() }}>
    <div class="modal">
      <h2 class="modal-title">{editingTask ? 'Edit Task' : 'New Task'}</h2>
      <TaskForm
        initial={editingTask ?? {}}
        {lanes}
        mode={editingTask ? 'edit' : 'create'}
        onsaved={onFormSaved}
        oncancel={closeModal}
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

  .board-switcher {
    padding: 5px 10px;
    font-size: 0.875rem;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    background: #fff;
    color: #374151;
    font-weight: 500;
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
