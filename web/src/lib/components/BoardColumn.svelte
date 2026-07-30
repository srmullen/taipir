<script lang="ts">
  import type { Task } from '../api/types'
  import TaskCard from './TaskCard.svelte'

  let { lane, tasks, oncardclick, oncardmove, ondragstart, ondragend }: {
    lane: string
    tasks: Task[]
    oncardclick?: (task: Task) => void
    oncardmove?: (payload: { task: Task; toLane: string }) => void
    ondragstart?: () => void
    ondragend?: () => void
  } = $props()

  let dragOver = $state(false)

  function onDragStart(e: DragEvent, task: Task) {
    e.dataTransfer?.setData('text/plain', task.name)
    e.dataTransfer?.setData('application/taipir-task', JSON.stringify(task))
    ondragstart?.()
  }

  function onDragOver(e: DragEvent) {
    e.preventDefault()
    dragOver = true
  }

  function onDragLeave() {
    dragOver = false
  }

  function onDrop(e: DragEvent) {
    e.preventDefault()
    dragOver = false
    const raw = e.dataTransfer?.getData('application/taipir-task')
    if (!raw) return
    const task: Task = JSON.parse(raw)
    oncardmove?.({ task, toLane: lane })
  }
</script>

<div
  class="column"
  class:drag-over={dragOver}
  role="list"
  data-lane={lane}
  ondragover={onDragOver}
  ondragleave={onDragLeave}
  ondrop={onDrop}
>
  <div class="column-header">
    <span class="lane-name">{lane}</span>
    <span class="count">{tasks.length}</span>
  </div>
  <div class="cards">
    {#each tasks as task (task.name)}
      <div
        role="listitem"
        draggable="true"
        ondragstart={e => onDragStart(e, task)}
        ondragend={() => ondragend?.()}
      >
        <TaskCard {task} onClick={() => oncardclick?.(task)} />
      </div>
    {/each}
  </div>
</div>

<style>
  .column {
    display: flex;
    flex-direction: column;
    background: #f9fafb;
    border: 1px solid #e5e7eb;
    border-radius: 10px;
    min-width: 220px;
    max-width: 280px;
    flex: 1;
    transition: background 0.15s, border-color 0.15s;
  }
  .column.drag-over {
    background: #eff6ff;
    border-color: #2563eb;
  }
  .column-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 10px 14px;
    border-bottom: 1px solid #e5e7eb;
  }
  .lane-name {
    font-weight: 600;
    font-size: 0.875rem;
    text-transform: capitalize;
  }
  .count {
    background: #e5e7eb;
    color: #374151;
    font-size: 0.75rem;
    font-weight: 600;
    padding: 2px 8px;
    border-radius: 9999px;
  }
  .cards {
    display: flex;
    flex-direction: column;
    gap: 8px;
    padding: 10px;
    flex: 1;
    overflow-y: auto;
  }
</style>
