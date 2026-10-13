<script lang="ts">
  import { navigate, useLocation } from 'svelte-routing'
  import { deleteTask } from '../lib/api'
  import type { Board, Task } from '../lib/api'
  import { TaskPage } from '../lib/components'
  import { boardViewPath, taskPath, hasNavigatedWithinApp } from '../lib/routes'

  let { name, create = false, boards = [] }: {
    name?: string
    create?: boolean
    boards?: Board[]
  } = $props()

  // /tasks/new carries the board the user was on as a `?board=` query param
  // (set by the header's "+ New Task" link) purely to prefill the create
  // form's board field — board isn't part of the create route's path since
  // a new task isn't "at" a board until it's created.
  const location = useLocation()
  let createBoard = $derived($location.search ? new URLSearchParams($location.search).get('board') ?? '' : '')

  // Closing goes back to wherever the task was opened from. A fresh tab, a
  // deep link, or a hard refresh landing directly on this page has nothing
  // in this tab's history worth going back to, so those fall back to the
  // Board view instead of leaving the app or doing nothing (ADR-0024).
  function close() {
    if (hasNavigatedWithinApp()) window.history.back()
    else navigate('/')
  }

  function onNavigate(taskName: string) {
    navigate(taskPath(taskName))
  }

  async function onDelete(task: Task) {
    try {
      await deleteTask(task.name)
    } catch {}
    // A board-less task goes back to '/'; so does one whose board matches
    // no real board, rather than landing on a "board not found" page.
    const board = task.board ?? ''
    navigate(boardViewPath(boards.some(b => b.name === board) ? board : ''))
  }

  function onCreated(task: Task) {
    navigate(taskPath(task.name))
  }
</script>

<TaskPage
  {name}
  {create}
  {boards}
  currentBoard={createBoard}
  onclose={close}
  onnavigate={onNavigate}
  ondelete={onDelete}
  oncreated={onCreated}
/>
