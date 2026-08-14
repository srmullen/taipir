<script lang="ts">
  import { onMount, untrack } from 'svelte'
  import { getBoards, listTasks, listUsers, patchTask, laneObjectsForBoard, hiddenLanesForBoard } from '../lib/api'
  import type { Task, TaskListFilters, User, Lane } from '../lib/api'
  import { distinctTags } from '../lib/task-fields'
  import { BoardColumn, Spinner, TagInput, UserPicker } from '../lib/components'
  import { startPolling } from '../lib/poll'

  let { board = '', onselect, onhiddenlaneclick }: {
    board?: string
    onselect?: (task: Task) => void
    onhiddenlaneclick?: (lane: string) => void
  } = $props()

  let lanes = $state<Lane[]>([])
  let hiddenLanes = $state<string[]>([])
  let taskMap = $state(new Map<string, Task[]>())
  let loading = $state(true)
  let error = $state('')
  let toast = $state('')
  let isDragging = $state(false)

  // Deliberately no lane filter here — the board's columns already
  // partition tasks by lane, so a redundant lane filter would be
  // confusing rather than useful (ADR-0017).
  let statusFilter   = $state('')
  let assignedFilter = $state('')
  let priorityFilter = $state('')
  let tagsFilter     = $state('')

  let debounceTimer = $state<ReturnType<typeof setTimeout> | undefined>(undefined)

  // Unfiltered, fetched once, purely to derive the tag candidate list for
  // the filter's TagInput — mirrors TaskPage's own candidate derivation
  // (ADR-0017), independent of whatever filters currently narrow the board.
  let allTasksForTags = $state<Task[]>([])
  let tagCandidates = $derived(distinctTags(allTasksForTags))

  onMount(() => {
    listTasks().then(ts => { allTasksForTags = ts }).catch(() => {})
  })

  // Candidates for the "Assigned" filter's picker, fetched once the same way.
  let allUsers = $state<User[]>([])
  onMount(() => {
    listUsers().then(us => { allUsers = us }).catch(() => {})
  })

  // Hidden lanes with at least one task, in board-configured order — derived
  // from the same taskMap the columns render from (groupByLane keys every
  // lane a task actually belongs to, visible or not), so no extra fetch.
  let hiddenLaneCounts = $derived(
    hiddenLanes
      .map(lane => ({ lane, count: (taskMap.get(lane) ?? []).length }))
      .filter(({ count }) => count > 0),
  )

  // Reads `board` synchronously (before the first await) so changing the
  // prop re-triggers this effect and refetches scoped to the new board.
  // The fetch itself runs untracked so filter-state reads inside it (via
  // currentFilters) don't also become effect dependencies — filter changes
  // trigger their own explicit refetch via the controls' onchange handlers.
  $effect(() => {
    board
    untrack(() => fetchAll())
  })

  // Set up once on mount (doesn't read `board` synchronously, so it isn't
  // torn down/rebuilt on board switches — each tick just reads whatever
  // `board` is current via fetchAll's own closure).
  $effect(() => startPolling(() => fetchAll({ silent: true }), () => isDragging))

  export async function refresh() {
    await fetchAll()
  }

  function currentFilters(forBoard: string): TaskListFilters {
    const filters: TaskListFilters = { board: forBoard }
    if (statusFilter)   filters.status   = statusFilter
    if (assignedFilter) filters.assigned = assignedFilter
    if (priorityFilter) filters.priority = priorityFilter
    if (tagsFilter)     filters.tags     = tagsFilter
    return filters
  }

  async function fetchAll(opts: { silent?: boolean } = {}) {
    const silent = opts.silent ?? false
    const forBoard = board
    const filters = currentFilters(forBoard)
    if (!silent) {
      loading = true
      error = ''
    }
    try {
      const boards = await getBoards()
      const newLanes = laneObjectsForBoard(boards, forBoard).filter(l => !l.hidden)
      const newHidden = hiddenLanesForBoard(boards, forBoard)
      const tasks = await listTasks(filters)
      // The board or filters may have moved on while this was in flight (a
      // switch, an edited filter, or a slower poll tick overtaken by a
      // newer one) — a stale response landing now would clobber the
      // correct, already-loaded data.
      if (JSON.stringify(filters) !== JSON.stringify(currentFilters(board))) return
      lanes = newLanes
      hiddenLanes = newHidden
      taskMap = groupByLane(newLanes, tasks)
    } catch (e: any) {
      if (!silent) error = e.message ?? 'Failed to load board'
    } finally {
      if (!silent) loading = false
    }
  }

  function onFilterChange() {
    clearTimeout(debounceTimer)
    debounceTimer = setTimeout(() => fetchAll(), 300)
  }

  function groupByLane(lanes: Lane[], tasks: Task[]): Map<string, Task[]> {
    const map = new Map<string, Task[]>()
    for (const lane of lanes) map.set(lane.name, [])
    for (const task of tasks) {
      if (!map.has(task.lane)) map.set(task.lane, [])
      map.get(task.lane)!.push(task)
    }
    return map
  }

  async function handleCardMove(task: Task, toLane: string) {
    // Find the task's actual current lane (task.lane from drag data may be stale after optimistic updates)
    let fromLane: string | undefined
    for (const [l, tasks] of taskMap) {
      if (tasks.some(t => t.name === task.name)) {
        fromLane = l
        break
      }
    }
    if (!fromLane || fromLane === toLane) return // task not found or same-column drop

    // Optimistic update
    taskMap = moveCard(taskMap, task, fromLane, toLane)
    try {
      await patchTask(task.name, { lane: toLane })
      // Update the task's lane in the map
      const col = taskMap.get(toLane)
      if (col) {
        const idx = col.findIndex(t => t.name === task.name)
        if (idx !== -1) col[idx] = { ...task, lane: toLane }
        taskMap = new Map(taskMap)
      }
    } catch (e: any) {
      // Revert
      taskMap = moveCard(taskMap, task, toLane, fromLane)
      toast = e.message ?? 'Move failed'
      setTimeout(() => (toast = ''), 3000)
    }
  }

  function moveCard(map: Map<string, Task[]>, task: Task, from: string, to: string): Map<string, Task[]> {
    const next = new Map(map)
    const fromCol = (next.get(from) ?? []).filter(t => t.name !== task.name)
    const toCol = [...(next.get(to) ?? []), task]
    next.set(from, fromCol)
    next.set(to, toCol)
    return next
  }
</script>

<div class="board-view">
  {#if toast}
    <div class="toast">{toast}</div>
  {/if}

  <div class="filter-bar">
    <select aria-label="Filter by priority" bind:value={priorityFilter} onchange={() => fetchAll()}>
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
      onchange={() => fetchAll()}
    />

    <TagInput bind:value={tagsFilter} candidates={tagCandidates} placeholder="Filter by tag…" onchange={() => fetchAll()} />
  </div>

  {#if error}
    <div class="error-banner">{error}</div>
  {/if}

  {#if loading}
    <div class="center"><Spinner /></div>
  {:else}
    <div class="board">
      {#each lanes as l (l.name)}
        <BoardColumn
          lane={l.name}
          {board}
          hasWorkflow={l.has_workflow ?? false}
          tasks={taskMap.get(l.name) ?? []}
          oncardclick={task => onselect?.(task)}
          oncardmove={e => handleCardMove(e.task, e.toLane)}
          ondragstart={() => (isDragging = true)}
          ondragend={() => (isDragging = false)}
        />
      {/each}
    </div>

    {#if hiddenLaneCounts.length}
      <div class="hidden-lanes">
        {#each hiddenLaneCounts as { lane, count }, i (lane)}
          {#if i > 0}<span class="hidden-lanes-sep">·</span>{/if}
          <button
            class="hidden-lane-link"
            onclick={() => onhiddenlaneclick?.(lane)}
          >{lane} ({count})</button>
        {/each}
      </div>
    {/if}
  {/if}
</div>

<style>
  .board-view {
    display: flex;
    flex-direction: column;
    height: 100%;
    gap: 8px;
  }

  .board {
    display: flex;
    gap: 12px;
    overflow-x: auto;
    flex: 1;
    padding-bottom: 8px;
  }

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

  .center {
    display: flex;
    justify-content: center;
    padding: 40px;
  }

  .error-banner {
    background: #fee2e2;
    color: #991b1b;
    padding: 10px 14px;
    border-radius: 6px;
    font-size: 0.875rem;
  }

  .hidden-lanes {
    display: flex;
    align-items: center;
    gap: 8px;
    flex-shrink: 0;
    font-size: 0.8rem;
    color: #6b7280;
  }

  .hidden-lanes-sep { color: #d1d5db; }

  .hidden-lane-link {
    background: none;
    border: none;
    padding: 0;
    color: #2563eb;
    font-size: inherit;
    cursor: pointer;
    text-decoration: underline;
  }
  .hidden-lane-link:hover { color: #1d4ed8; }

  .toast {
    position: fixed;
    bottom: 20px;
    right: 20px;
    background: #dc2626;
    color: #fff;
    padding: 10px 16px;
    border-radius: 8px;
    font-size: 0.875rem;
    z-index: 100;
    box-shadow: 0 4px 12px rgba(0,0,0,0.15);
  }
</style>
