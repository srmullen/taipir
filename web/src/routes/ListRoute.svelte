<script lang="ts">
  import { navigate, useLocation } from 'svelte-routing'
  import { untrack } from 'svelte'
  import type { Board, Task, TaskListFilters } from '../lib/api'
  import ListView from './ListView.svelte'
  import { NotFound } from '../lib/components'
  import { listViewPath, buildListQuery, parseListQuery, type SortState } from '../lib/routes'

  let { board = '', boards = [], boardsLoaded = false, onselect }: {
    board?: string
    boards?: Board[]
    boardsLoaded?: boolean
    onselect?: (task: Task) => void
  } = $props()

  const location = useLocation()

  // Seeded once from the URL on mount — this component remounts whenever
  // the matched route changes (/b/:board/list <-> /list), the same way ListView's own local filter state is seeded once from props.
  const initialQuery = untrack(() => parseListQuery($location.search))

  // No board in the URL ('/list') is the "All tasks" scope.
  let notFound = $derived(boardsLoaded && board !== '' && !boards.some(b => b.name === board))

  function onBoardChange(newBoard: string) {
    navigate(listViewPath(newBoard))
  }

  // Filter/sort tweaks replace the current history entry so repeatedly
  // adjusting them doesn't flood Back with intermediate states (ADR-0024).
  function onStateChange(filters: TaskListFilters, sort: SortState) {
    const query = buildListQuery({
      lane: filters.lane,
      status: filters.status,
      assigned: filters.assigned,
      priority: filters.priority,
      tags: filters.tags,
      unassigned: filters.unassigned,
      sort: sort.col,
      dir: sort.asc ? 'asc' : 'desc',
    })
    navigate(`${listViewPath(board)}${query}`, { replace: true })
  }
</script>

{#if notFound}
  <NotFound message={`Board "${board}" not found.`} />
{:else}
  <ListView
    {board}
    initial={initialQuery}
    {onselect}
    onboardchange={onBoardChange}
    onstatechange={onStateChange}
  />
{/if}
