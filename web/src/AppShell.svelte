<script lang="ts">
  import { onMount } from 'svelte'
  import { Route, navigate, useLocation } from 'svelte-routing'
  import { getProject, getBoards, boardLabel } from './lib/api'
  import type { Board, Task } from './lib/api'
  import BoardRoute from './routes/BoardRoute.svelte'
  import ListRoute from './routes/ListRoute.svelte'
  import TaskRoute from './routes/TaskRoute.svelte'
  import UsersView from './routes/UsersView.svelte'
  import { Button } from './lib/components'
  import {
    ALL_BOARDS,
    boardViewPath,
    listViewPath,
    taskPath,
    TASK_CREATE_PATH,
    USERS_PATH,
    buildListQuery,
    noteLocationForHistoryTracking,
  } from './lib/routes'

  let boards = $state<Board[]>([])
  let boardsLoaded = $state(false)
  let projectTitle = $state('')

  onMount(async () => {
    try {
      projectTitle = (await getProject()).title
    } catch {}
    try {
      boards = await getBoards()
    } catch {}
    boardsLoaded = true
  })

  const location = useLocation()

  $effect(() => {
    $location
    noteLocationForHistoryTracking()
  })

  function boardFromPath(pathname: string): string {
    const m = pathname.match(/^\/b\/([^/]+)/)
    return m ? decodeURIComponent(m[1]) : ''
  }

  // Whether the current route has a board of its own in the path — used to
  // decide which board Board/List/+New Task should carry forward if
  // clicked from here. /users* and /tasks/* have no board in their path,
  // but the board switcher itself still shows and works from those routes
  // (it's part of the persistent header, not scoped to any one view) —
  // picking a board there is a full navigation to that board's Board view.
  let isBoardScoped = $derived(!$location.pathname.startsWith('/users') && !$location.pathname.startsWith('/tasks/'))
  let isUsersPath = $derived($location.pathname.startsWith('/users'))
  let isListPath = $derived($location.pathname === '/all/list' || $location.pathname.endsWith('/list'))
  let currentBoard = $derived(boardFromPath($location.pathname))
  let currentBoardOrAll = $derived($location.pathname === '/all/list' ? ALL_BOARDS : currentBoard)

  let activeView: 'board' | 'list' | 'users' = $derived(
    $location.pathname.startsWith('/users') ? 'users' : isListPath ? 'list' : 'board',
  )

  function onSelect(task: Task) {
    navigate(taskPath(task.name))
  }

  function onHiddenLaneClick(board: string, lane: string) {
    navigate(`${listViewPath(board)}${buildListQuery({ lane })}`)
  }

  function goBoard() {
    navigate(boardViewPath(isBoardScoped && currentBoardOrAll !== ALL_BOARDS ? currentBoard : ''))
  }

  function goList() {
    navigate(listViewPath(isBoardScoped ? currentBoardOrAll : ''))
  }

  function goUsers() {
    navigate(USERS_PATH)
  }

  function onBoardSwitcherChange(newBoard: string) {
    navigate(isListPath ? listViewPath(newBoard) : boardViewPath(newBoard))
  }

  function newTaskPath(): string {
    const board = isBoardScoped && currentBoardOrAll !== ALL_BOARDS ? currentBoard : ''
    return board ? `${TASK_CREATE_PATH}?board=${encodeURIComponent(board)}` : TASK_CREATE_PATH
  }

  function pageTitleFor(pathname: string): string {
    if (pathname === '/tasks/new') return 'New Task'
    if (pathname.startsWith('/tasks/')) return decodeURIComponent(pathname.slice('/tasks/'.length))
    if (pathname.startsWith('/users')) return 'Users'
    if (pathname === '/all/list') return 'All Boards List'
    if (pathname.endsWith('/list')) return `${boardLabel(boardFromPath(pathname))} List`
    return boardLabel(boardFromPath(pathname))
  }

  $effect(() => {
    const page = pageTitleFor($location.pathname)
    document.title = projectTitle ? `${projectTitle} – ${page}` : `${page} – Taipir`
  })
</script>

  <header class="app-header">
    <span class="app-title">taipir</span>
    {#if boards.length > 1 && !isUsersPath}
      <select
        class="board-switcher"
        aria-label="Board"
        value={currentBoardOrAll === ALL_BOARDS ? '' : currentBoard}
        onchange={e => onBoardSwitcherChange((e.target as HTMLSelectElement).value)}
      >
        {#each boards as b (b.name)}
          <option value={b.name}>{boardLabel(b.name)}</option>
        {/each}
      </select>
    {/if}
    <div class="view-toggle">
      <button class:active={activeView === 'board'} onclick={goBoard}>Board</button>
      <button class:active={activeView === 'list'}  onclick={goList}>List</button>
      <button class:active={activeView === 'users'} onclick={goUsers}>Users</button>
    </div>
    {#if activeView !== 'users'}
      <Button variant="primary" onclick={() => navigate(newTaskPath())}>+ New Task</Button>
    {/if}
  </header>

  <div class="app-body">
    <div class="main-content">
      <Route path="/">
        <BoardRoute board="" {boards} {boardsLoaded} onselect={onSelect} onhiddenlaneclick={lane => onHiddenLaneClick('', lane)} />
      </Route>
      <Route path="/b/:board" let:params>
        <BoardRoute board={params.board} {boards} {boardsLoaded} onselect={onSelect} onhiddenlaneclick={lane => onHiddenLaneClick(params.board, lane)} />
      </Route>
      <Route path="/list">
        <ListRoute board="" {boards} {boardsLoaded} onselect={onSelect} />
      </Route>
      <Route path="/b/:board/list" let:params>
        <ListRoute board={params.board} {boards} {boardsLoaded} onselect={onSelect} />
      </Route>
      <Route path="/all/list">
        <ListRoute board={ALL_BOARDS} {boards} {boardsLoaded} onselect={onSelect} />
      </Route>
      <Route path="/users">
        <UsersView />
      </Route>
      <Route path="/users/new">
        <UsersView routeMode="create" />
      </Route>
      <Route path="/users/:name" let:params>
        <UsersView routeName={params.name} routeMode="view" />
      </Route>
      <Route path="/users/:name/edit" let:params>
        <UsersView routeName={params.name} routeMode="edit" />
      </Route>
      <Route path="/tasks/new">
        <TaskRoute create {boards} />
      </Route>
      <Route path="/tasks/:name" let:params>
        <TaskRoute name={params.name} {boards} />
      </Route>
    </div>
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
    overflow-y: auto;
    display: flex;
    flex-direction: column;
  }
</style>
