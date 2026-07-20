<script lang="ts">
  import { onMount } from 'svelte'
  import { getBoards, listTasks, lanesForBoard } from '../lib/api'
  import type { Task, TaskListFilters } from '../lib/api'
  import { Spinner } from '../lib/components'

  let { onselect }: { onselect?: (task: Task) => void } = $props()

  let tasks = $state<Task[]>([])
  let lanes = $state<string[]>([])
  let loading = $state(true)
  let error = $state('')

  let laneFilter     = $state('')
  let statusFilter   = $state('')
  let assignedFilter = $state('')
  let priorityFilter = $state('')

  let sortCol = $state<keyof Task>('created_at')
  let sortAsc = $state(false)

  let debounceTimer = $state<ReturnType<typeof setTimeout> | undefined>(undefined)

  let sorted = $derived([...tasks].sort((a, b) => {
    const av = a[sortCol] ?? ''
    const bv = b[sortCol] ?? ''
    return sortAsc
      ? String(av).localeCompare(String(bv))
      : String(bv).localeCompare(String(av))
  }))

  onMount(async () => {
    try {
      lanes = lanesForBoard(await getBoards(), '')
    } catch {}
    await fetchTasks()
  })

  export async function refresh() {
    await fetchTasks()
  }

  async function fetchTasks() {
    loading = true
    error = ''
    try {
      const filters: TaskListFilters = {}
      if (laneFilter)     filters.lane     = laneFilter
      if (statusFilter)   filters.status   = statusFilter
      if (assignedFilter) filters.assigned = assignedFilter
      if (priorityFilter) filters.priority = priorityFilter
      tasks = await listTasks(filters)
    } catch (e: any) {
      error = e.message ?? 'Failed to load tasks'
    } finally {
      loading = false
    }
  }

  function onFilterChange() {
    clearTimeout(debounceTimer)
    debounceTimer = setTimeout(fetchTasks, 300)
  }

  function toggleSort(col: keyof Task) {
    if (sortCol === col) {
      sortAsc = !sortAsc
    } else {
      sortCol = col
      sortAsc = true
    }
  }

  const COLS: { key: keyof Task; label: string }[] = [
    { key: 'name',       label: 'Name' },
    { key: 'lane',       label: 'Lane' },
    { key: 'status',     label: 'Status' },
    { key: 'priority',   label: 'Priority' },
    { key: 'assigned_to', label: 'Assigned' },
    { key: 'created_at', label: 'Created' },
  ]
</script>

<div class="list-view">
  <div class="filter-bar">
    <select bind:value={laneFilter} onchange={fetchTasks}>
      <option value="">All lanes</option>
      {#each lanes as lane}
        <option value={lane}>{lane}</option>
      {/each}
    </select>

    <select bind:value={priorityFilter} onchange={fetchTasks}>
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
          {#each COLS as col}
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
          <tr><td colspan={COLS.length} class="center"><Spinner /></td></tr>
        {:else if sorted.length === 0}
          <tr><td colspan={COLS.length} class="center muted">No tasks found.</td></tr>
        {:else}
          {#each sorted as task}
            <tr onclick={() => onselect?.(task)}>
              <td class="name-cell">{task.name}</td>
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
