<script lang="ts">
  import { getBoards, listTasks, patchTask, visibleLanesForBoard, hiddenLanesForBoard } from '../lib/api'
  import type { Task } from '../lib/api'
  import { BoardColumn, Spinner } from '../lib/components'
  import { startPolling } from '../lib/poll'

  let { board = '', onselect, onhiddenlaneclick }: {
    board?: string
    onselect?: (task: Task) => void
    onhiddenlaneclick?: (lane: string) => void
  } = $props()

  let lanes = $state<string[]>([])
  let hiddenLanes = $state<string[]>([])
  let taskMap = $state(new Map<string, Task[]>())
  let loading = $state(true)
  let error = $state('')
  let toast = $state('')
  let isDragging = $state(false)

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
  $effect(() => {
    fetchAll()
  })

  // Set up once on mount (doesn't read `board` synchronously, so it isn't
  // torn down/rebuilt on board switches — each tick just reads whatever
  // `board` is current via fetchAll's own closure).
  $effect(() => startPolling(() => fetchAll({ silent: true }), () => isDragging))

  export async function refresh() {
    await fetchAll()
  }

  async function fetchAll(opts: { silent?: boolean } = {}) {
    const silent = opts.silent ?? false
    const forBoard = board
    if (!silent) {
      loading = true
      error = ''
    }
    try {
      const boards = await getBoards()
      const newLanes = visibleLanesForBoard(boards, forBoard)
      const newHidden = hiddenLanesForBoard(boards, forBoard)
      const tasks = await listTasks({ board: forBoard })
      // The board prop may have moved on while this was in flight (a
      // switch, or a slower poll tick overtaken by a newer one) — a stale
      // response landing now would clobber the correct, already-loaded data.
      if (forBoard !== board) return
      lanes = newLanes
      hiddenLanes = newHidden
      taskMap = groupByLane(newLanes, tasks)
    } catch (e: any) {
      if (!silent) error = e.message ?? 'Failed to load board'
    } finally {
      if (!silent) loading = false
    }
  }

  function groupByLane(lanes: string[], tasks: Task[]): Map<string, Task[]> {
    const map = new Map<string, Task[]>()
    for (const lane of lanes) map.set(lane, [])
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

  {#if error}
    <div class="error-banner">{error}</div>
  {/if}

  {#if loading}
    <div class="center"><Spinner /></div>
  {:else}
    <div class="board">
      {#each lanes as lane (lane)}
        <BoardColumn
          {lane}
          tasks={taskMap.get(lane) ?? []}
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
