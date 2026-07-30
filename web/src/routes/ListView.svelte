<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { getBoards, listTasks, lanesForBoard, boardLabel } from '../lib/api'
  import type { Board, Task, TaskListFilters } from '../lib/api'
  import { Spinner } from '../lib/components'
  import { startPolling } from '../lib/poll'

  const ALL_BOARDS = '__all__'

  let {
    board = '',
    lane = '',
    onselect,
    onboardchange,
  }: {
    board?: string
    lane?: string
    onselect?: (task: Task) => void
    onboardchange?: (board: string) => void
  } = $props()

  let tasks = $state<Task[]>([])
  let boards = $state<Board[]>([])
  let loading = $state(true)
  let error = $state('')

  // Seeded once from the app-level current board when this view is entered
  // (this component remounts on each Board/List toggle); it's a local
  // filter thereafter, independent of the app-level board switcher.
  let boardFilter = $state(untrack(() => board))

  // Seeded once the same way, e.g. from a board-view hidden-lane count link.
  let laneFilter     = $state(untrack(() => lane))
  let statusFilter   = $state('')
  let assignedFilter = $state('')
  let priorityFilter = $state('')

  let sortCol = $state<keyof Task>('created_at')
  let sortAsc = $state(false)

  let debounceTimer = $state<ReturnType<typeof setTimeout> | undefined>(undefined)

  // "All boards" has no single lane set of its own — falls back to the
  // default board's lanes, matching the dropdown's pre-existing behavior.
  let lanes = $derived(lanesForBoard(boards, boardFilter === ALL_BOARDS ? '' : boardFilter))

  let sorted = $derived([...tasks].sort((a, b) => {
    const av = a[sortCol] ?? ''
    const bv = b[sortCol] ?? ''
    return sortAsc
      ? String(av).localeCompare(String(bv))
      : String(bv).localeCompare(String(av))
  }))

  onMount(async () => {
    try {
      boards = await getBoards()
    } catch {}
    await fetchTasks()
  })

  // Silent background polling: set up once on mount, independent of onMount
  // above (a Svelte onMount only treats a *synchronously* returned function
  // as cleanup — the async callback above always returns a Promise instead).
  $effect(() => startPolling(() => fetchTasks({ silent: true })))

  export async function refresh() {
    await fetchTasks()
  }

  function currentFilters(): TaskListFilters {
    const filters: TaskListFilters = {}
    if (laneFilter)     filters.lane     = laneFilter
    if (statusFilter)   filters.status   = statusFilter
    if (assignedFilter) filters.assigned = assignedFilter
    if (priorityFilter) filters.priority = priorityFilter
    if (boardFilter !== ALL_BOARDS) filters.board = boardFilter
    return filters
  }

  async function fetchTasks(opts: { silent?: boolean } = {}) {
    const silent = opts.silent ?? false
    const filters = currentFilters()
    if (!silent) {
      loading = true
      error = ''
    }
    try {
      const result = await listTasks(filters)
      // The active filters may have moved on while this was in flight (a
      // newer explicit fetch, or a slower poll tick overtaken by a newer
      // one) — a stale response landing now would clobber correct results.
      if (JSON.stringify(filters) !== JSON.stringify(currentFilters())) return
      tasks = result
    } catch (e: any) {
      if (!silent) error = e.message ?? 'Failed to load tasks'
    } finally {
      if (!silent) loading = false
    }
  }

  function onFilterChange() {
    clearTimeout(debounceTimer)
    debounceTimer = setTimeout(fetchTasks, 300)
  }

  function onBoardFilterChange() {
    // "All boards" has no URL representation — only a specific board
    // selection updates the app-level current board (and its query param).
    if (boardFilter !== ALL_BOARDS) onboardchange?.(boardFilter)
    fetchTasks()
  }

  function toggleSort(col: keyof Task) {
    if (sortCol === col) {
      sortAsc = !sortAsc
    } else {
      sortCol = col
      sortAsc = true
    }
  }

  const BASE_COLS: { key: keyof Task; label: string }[] = [
    { key: 'name',       label: 'Name' },
    { key: 'lane',       label: 'Lane' },
    { key: 'status',     label: 'Status' },
    { key: 'priority',   label: 'Priority' },
    { key: 'assigned_to', label: 'Assigned' },
    { key: 'created_at', label: 'Created' },
  ]

  let cols = $derived(
    boardFilter === ALL_BOARDS
      ? [BASE_COLS[0], { key: 'board' as keyof Task, label: 'Board' }, ...BASE_COLS.slice(1)]
      : BASE_COLS,
  )
</script>

<div class="list-view">
  <div class="filter-bar">
    {#if boards.length > 1}
      <select class="board-filter" aria-label="Filter by board" bind:value={boardFilter} onchange={onBoardFilterChange}>
        {#each boards as b (b.name)}
          <option value={b.name}>{boardLabel(b.name)}</option>
        {/each}
        <option value={ALL_BOARDS}>All boards</option>
      </select>
    {/if}

    <select class="lane-filter" aria-label="Filter by lane" bind:value={laneFilter} onchange={() => fetchTasks()}>
      <option value="">All lanes</option>
      {#each lanes as lane}
        <option value={lane}>{lane}</option>
      {/each}
    </select>

    <select bind:value={priorityFilter} onchange={() => fetchTasks()}>
      <option value="">All priorities</option>
      <option value="high">high</option>
      <option value="medium">medium</option>
      <option value="low">low</option>
    </select>

    <input
      type="text"
      placeholder="Status…"
      bind:value={statusFilter}
      oninput={onFilterChange}
    />

    <input
      type="text"
      placeholder="Assigned…"
      bind:value={assignedFilter}
      oninput={onFilterChange}
    />
  </div>

  {#if error}
    <div class="error-banner">{error}</div>
  {/if}

  <div class="table-wrap">
    <table>
      <thead>
        <tr>
          {#each cols as col}
            <th
              class:sorted={sortCol === col.key}
              onclick={() => toggleSort(col.key)}
            >
              {col.label}
              {#if sortCol === col.key}
                {sortAsc ? '▲' : '▼'}
              {/if}
            </th>
          {/each}
        </tr>
      </thead>
      <tbody>
        {#if loading}
          <tr><td colspan={cols.length} class="center"><Spinner /></td></tr>
        {:else if sorted.length === 0}
          <tr><td colspan={cols.length} class="center muted">No tasks found.</td></tr>
        {:else}
          {#each sorted as task}
            <tr onclick={() => onselect?.(task)}>
              <td class="name-cell">{task.name}</td>
              {#if boardFilter === ALL_BOARDS}
                <td>{boardLabel(task.board ?? '')}</td>
              {/if}
              <td>{task.lane}</td>
              <td>{task.status ?? ''}</td>
              <td>{task.priority ?? ''}</td>
              <td>{task.assigned_to ?? ''}</td>
              <td>{task.created_at ?? ''}</td>
            </tr>
          {/each}
        {/if}
      </tbody>
    </table>
  </div>
</div>

<style>
  .list-view { display: flex; flex-direction: column; gap: 12px; height: 100%; }

  .filter-bar {
    display: flex;
    gap: 8px;
    flex-wrap: wrap;
  }
  .filter-bar select,
  .filter-bar input {
    padding: 6px 10px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    background: #fff;
  }

  .error-banner {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
  }

  .table-wrap {
    overflow-x: auto;
    flex: 1;
  }

  table {
    width: 100%;
    border-collapse: collapse;
    font-size: 0.875rem;
  }

  th {
    text-align: left;
    padding: 8px 12px;
    background: #f9fafb;
    border-bottom: 2px solid #e5e7eb;
    cursor: pointer;
    user-select: none;
    white-space: nowrap;
  }
  th:hover { background: #f3f4f6; }
  th.sorted { color: #2563eb; }

  td {
    padding: 8px 12px;
    border-bottom: 1px solid #f3f4f6;
    vertical-align: top;
  }
  td.name-cell { font-weight: 500; }

  tr:hover td { background: #f9fafb; cursor: pointer; }

  .center { text-align: center; padding: 24px; }
  .muted  { color: #9ca3af; }
</style>
