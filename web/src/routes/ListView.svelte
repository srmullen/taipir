<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { getBoards, listTasks, listUsers, lanesForBoard } from '../lib/api'
  import type { Board, Task, TaskListFilters, User } from '../lib/api'
  import { splitCSV, distinctTags } from '../lib/task-fields'
  import { Badge, Spinner, TagInput, UserPicker } from '../lib/components'
  import { startPolling } from '../lib/poll'
  import type { ListQuery, SortState } from '../lib/routes'

  // board is the scope: a board's name, or '' for "All tasks" — every task,
  // whether or not it is on a board.
  let {
    board = '',
    initial = {},
    onselect,
    onboardchange,
    onstatechange,
  }: {
    board?: string
    initial?: ListQuery
    onselect?: (task: Task) => void
    onboardchange?: (board: string) => void
    onstatechange?: (filters: TaskListFilters, sort: SortState) => void
  } = $props()

  let tasks = $state<Task[]>([])
  let boards = $state<Board[]>([])
  let loading = $state(true)
  let error = $state('')

  // Seeded once from the app-level current board when this view is entered
  // (this component remounts on each Board/List toggle); it's a local
  // filter thereafter, independent of the app-level board switcher.
  let boardFilter = $state(untrack(() => board))

  // Seeded once the same way, from the route (the URL's own query params on
  // a direct load/refresh — ADR-0024).
  let laneFilter     = $state(untrack(() => initial.lane ?? ''))
  let statusFilter   = $state(untrack(() => initial.status ?? ''))
  let assignedFilter = $state(untrack(() => initial.assigned ?? ''))
  let priorityFilter = $state(untrack(() => initial.priority ?? ''))
  let tagsFilter     = $state(untrack(() => initial.tags ?? ''))
  let unassignedFilter = $state(untrack(() => initial.unassigned ?? false))

  let sortCol = $state<keyof Task>(untrack(() => (initial.sort as keyof Task) ?? 'created_at'))
  let sortAsc = $state(untrack(() => initial.dir === 'asc'))

  let debounceTimer = $state<ReturnType<typeof setTimeout> | undefined>(undefined)

  // Unfiltered, fetched once, purely to derive the tag candidate list for
  // the filter's TagInput — mirrors TaskPage's own candidate derivation
  // (ADR-0017), independent of whatever filters currently narrow the table.
  let allTasksForTags = $state<Task[]>([])
  let tagCandidates = $derived(distinctTags(allTasksForTags))

  // "All tasks" has no single lane set of its own, so it offers every
  // board's lane names (each once, in first-seen order).
  let lanes = $derived(
    boardFilter === ''
      ? Array.from(new Set(boards.flatMap(b => b.lanes.map(l => l.name))))
      : lanesForBoard(boards, boardFilter),
  )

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

  onMount(() => {
    listTasks().then(ts => { allTasksForTags = ts }).catch(() => {})
  })

  // Candidates for the "Assigned" filter's picker, fetched once the same way.
  let allUsers = $state<User[]>([])
  onMount(() => {
    listUsers().then(us => { allUsers = us }).catch(() => {})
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
    if (tagsFilter)     filters.tags     = tagsFilter
    if (unassignedFilter) filters.unassigned = true
    if (boardFilter)    filters.board    = boardFilter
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

  // Notifies the route of a filter/sort change so it can reflect it in the
  // URL (as a history-replacing navigation — ADR-0024). Board is excluded:
  // it's handled separately via onboardchange, which is a full navigation.
  function notifyState() {
    onstatechange?.(currentFilters(), { col: sortCol, asc: sortAsc })
  }

  function onFilterChange() {
    clearTimeout(debounceTimer)
    debounceTimer = setTimeout(() => { fetchTasks(); notifyState() }, 300)
  }

  function onBoardFilterChange() {
    // Unlike the other filters, a board change is a full navigation (to
    // that board's list route, or /list for "All tasks") rather than a
    // query-param replace.
    onboardchange?.(boardFilter)
    fetchTasks()
  }

  function toggleSort(col: keyof Task) {
    if (sortCol === col) {
      sortAsc = !sortAsc
    } else {
      sortCol = col
      sortAsc = true
    }
    notifyState()
  }

  const BASE_COLS: { key: keyof Task; label: string }[] = [
    { key: 'name',       label: 'Name' },
    { key: 'lane',       label: 'Lane' },
    { key: 'status',     label: 'Status' },
    { key: 'priority',   label: 'Priority' },
    { key: 'tags',       label: 'Tags' },
    { key: 'assigned_to', label: 'Assigned' },
    { key: 'created_at', label: 'Created' },
  ]

  let cols = $derived(
    boardFilter === ''
      ? [BASE_COLS[0], { key: 'board' as keyof Task, label: 'Board' }, ...BASE_COLS.slice(1)]
      : BASE_COLS,
  )
</script>

<div class="list-view">
  <div class="filter-bar">
    {#if boards.length > 0}
      <select class="board-filter" aria-label="Filter by board" bind:value={boardFilter} onchange={onBoardFilterChange}>
        <option value="">All tasks</option>
        {#each boards as b (b.name)}
          <option value={b.name}>{b.name}</option>
        {/each}
      </select>
    {/if}

    <select class="lane-filter" aria-label="Filter by lane" bind:value={laneFilter} onchange={() => { fetchTasks(); notifyState() }}>
      <option value="">All lanes</option>
      {#each lanes as lane}
        <option value={lane}>{lane}</option>
      {/each}
    </select>

    <select bind:value={priorityFilter} onchange={() => { fetchTasks(); notifyState() }}>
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

    <UserPicker
      compact
      bind:value={assignedFilter}
      users={allUsers}
      placeholder="Assigned…"
      clearLabel="All assigned"
      onchange={() => { fetchTasks(); notifyState() }}
    />

    <TagInput bind:value={tagsFilter} candidates={tagCandidates} placeholder="Filter by tag…" onchange={() => { fetchTasks(); notifyState() }} />

    <label class="unassigned-filter" title="Tasks on no column: no board, no lane, or a board or lane that does not exist">
      <input type="checkbox" bind:checked={unassignedFilter} onchange={() => { fetchTasks(); notifyState() }} />
      Unassigned
    </label>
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
              {#if boardFilter === ''}
                <td>{task.board ?? ''}</td>
              {/if}
              <td>{task.lane ?? ''}</td>
              <td>{task.status ?? ''}</td>
              <td>{task.priority ?? ''}</td>
              <td class="tags-cell">
                {#each splitCSV(task.tags) as tag (tag)}
                  <Badge label={tag} />
                {/each}
              </td>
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
    align-items: flex-start;
  }
  .filter-bar select,
  .filter-bar input {
    padding: 6px 10px;
    border: 1px solid #d1d5db;
    border-radius: 6px;
    font-size: 0.875rem;
    background: #fff;
  }

  .filter-bar .unassigned-filter {
    display: flex;
    align-items: center;
    gap: 6px;
    padding: 6px 4px;
    font-size: 0.875rem;
    color: #374151;
    cursor: pointer;
    white-space: nowrap;
  }
  .filter-bar .unassigned-filter input {
    padding: 0;
    margin: 0;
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
  td.tags-cell {
    display: flex;
    flex-wrap: wrap;
    gap: 4px;
  }

  tr:hover td { background: #f9fafb; cursor: pointer; }

  .center { text-align: center; padding: 24px; }
  .muted  { color: #9ca3af; }
</style>
