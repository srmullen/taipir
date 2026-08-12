<script lang="ts">
  import { onMount } from 'svelte'
  import { getProject, getBoards, deleteTask, boardLabel } from './lib/api'
  import type { Board, Task } from './lib/api'
  import BoardView from './routes/BoardView.svelte'
  import ListView from './routes/ListView.svelte'
  import UsersView from './routes/UsersView.svelte'
  import { TaskPage, Button } from './lib/components'

  type TaskPageState = { kind: 'view'; name: string } | { kind: 'create' }

  let view = $state<'board' | 'list' | 'users'>('board')
  let taskPageState = $state<TaskPageState | null>(null)
  let boards = $state<Board[]>([])
  let projectTitle = $state('')
  let currentBoard = $state('')
  let listLaneFilter = $state('')

  let boardRef = $state<BoardView>(null!)
  let listRef = $state<ListView>(null!)

  onMount(async () => {
    try {
      projectTitle = (await getProject()).title
    } catch {}

    try {
      boards = await getBoards()
      const boardParam = getUrlParam('board')
      // An unrecognized board (renamed/removed since the link was made) is
      // treated as absent — fall back to the default board silently.
      if (boardParam !== null && boards.some(b => b.name === boardParam)) {
        currentBoard = boardParam
      } else if (boardParam !== null) {
        // Stale/invalid param — scrub it so the URL matches what's on screen.
        syncBoardToUrl(currentBoard)
      }
    } catch {}

    const taskParam = getUrlParam('task')
    if (taskParam) taskPageState = { kind: 'view', name: taskParam }
  })

  function getUrlParam(key: string): string | null {
    return new URLSearchParams(window.location.search).get(key)
  }

  // board/task both round-trip through the URL as `?<key>=<value>`, but
  // differ in one respect: board switches replace the current history entry
  // (it's a filter), while opening/closing/navigating a task pushes a new
  // entry so browser back/forward can step through them.
  function syncParamToUrl(key: string, value: string | null, push: boolean) {
    const url = new URL(window.location.href)
    if (value) url.searchParams.set(key, value)
    else url.searchParams.delete(key)
    if (push) history.pushState(history.state, '', url)
    else history.replaceState(history.state, '', url)
  }

  function syncBoardToUrl(board: string) {
    syncParamToUrl('board', board || null, false)
  }

  function onBoardChange(board: string) {
    // BoardView reacts to its `board` prop changing on its own (no refresh()
    // call needed here) — see the effect in BoardView.svelte.
    currentBoard = board
    syncBoardToUrl(board)
  }

  function openTaskView(name: string) {
    taskPageState = { kind: 'view', name }
    syncParamToUrl('task', name, true)
  }

  function closeTaskPage() {
    taskPageState = null
    syncParamToUrl('task', null, true)
  }

  $effect(() => {
    window.addEventListener('keydown', onKeydown)
    return () => window.removeEventListener('keydown', onKeydown)
  })

  $effect(() => {
    let page: string
    if (taskPageState?.kind === 'create') {
      page = 'New Task'
    } else if (taskPageState?.kind === 'view') {
      page = taskPageState.name
    } else if (view === 'users') {
      page = 'Users'
    } else if (view === 'list') {
      page = `${boardLabel(currentBoard)} List`
    } else {
      page = boardLabel(currentBoard)
    }
    document.title = projectTitle ? `${projectTitle} – ${page}` : `${page} – Taipir`
  })

  $effect(() => {
    function onPopState() {
      const taskParam = getUrlParam('task')
      taskPageState = taskParam ? { kind: 'view', name: taskParam } : null
    }
    window.addEventListener('popstate', onPopState)
    return () => window.removeEventListener('popstate', onPopState)
  })

  function openCreate() {
    taskPageState = { kind: 'create' }
  }

  async function onTaskCreated(task: Task) {
    taskPageState = { kind: 'view', name: task.name }
    syncParamToUrl('task', task.name, true)
    await refresh()
  }

  async function onDelete(task: Task) {
    try {
      await deleteTask(task.name)
    } catch {}
    closeTaskPage()
    await refresh()
  }

  function onSelect(task: Task) {
    openTaskView(task.name)
  }

  // From the board view's hidden-lane count: opens List view already
  // scoped to the current board and that specific lane.
  function onHiddenLaneClick(lane: string) {
    listLaneFilter = lane
    view = 'list'
  }

  async function refresh() {
    if (view === 'board' && boardRef) await boardRef.refresh()
    if (view === 'list' && listRef) await listRef.refresh()
  }

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') {
      if (taskPageState) closeTaskPage()
    }
  }
</script>

<header class="app-header">
  <span class="app-title">taipir</span>
  {#if boards.length > 1 && view !== 'users'}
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
    <button class:active={view === 'list'}  onclick={() => { view = 'list'; listLaneFilter = ''; refresh() }}>List</button>
    <button class:active={view === 'users'} onclick={() => { view = 'users' }}>Users</button>
  </div>
  {#if view !== 'users'}
    <Button variant="primary" onclick={openCreate}>+ New Task</Button>
  {/if}
</header>

<div class="app-body">
  <div class="main-content">
    {#if view === 'board'}
      <BoardView bind:this={boardRef} board={currentBoard} onselect={onSelect} onhiddenlaneclick={onHiddenLaneClick} />
    {:else if view === 'list'}
      <ListView
        bind:this={listRef}
        board={currentBoard}
        lane={listLaneFilter}
        onselect={onSelect}
        onboardchange={onBoardChange}
      />
    {:else}
      <UsersView />
    {/if}
  </div>

  {#if taskPageState}
    <!-- svelte-ignore a11y_click_events_have_key_events -->
    <!-- svelte-ignore a11y_no_static_element_interactions -->
    <div class="task-page-overlay" onclick={e => { if (e.target === e.currentTarget) closeTaskPage() }}>
      <div class="task-page-panel">
        <TaskPage
          name={taskPageState.kind === 'view' ? taskPageState.name : undefined}
          create={taskPageState.kind === 'create'}
          {boards}
          {currentBoard}
          onclose={closeTaskPage}
          onnavigate={openTaskView}
          ondelete={onDelete}
          oncreated={onTaskCreated}
        />
      </div>
    </div>
  {/if}
</div>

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

  .task-page-overlay {
    position: absolute;
    inset: 0;
    background: rgba(0, 0, 0, 0.35);
    display: flex;
    align-items: flex-start;
    justify-content: center;
    padding: 40px 20px;
    overflow-y: auto;
    z-index: 10;
  }

  .task-page-panel {
    background: #fff;
    border-radius: 12px;
    width: min(900px, 100%);
    max-height: calc(100% - 20px);
    overflow-y: auto;
    box-shadow: 0 20px 60px rgba(0,0,0,0.2);
  }
</style>
