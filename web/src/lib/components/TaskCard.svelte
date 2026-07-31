<script lang="ts">
  import type { Task } from '../api/types'
  import { splitCSV } from '../task-fields'
  import Badge from './Badge.svelte'

  let { task, onClick = () => {} }: {
    task: Task
    onClick?: () => void
  } = $props()

  function priorityColor(p?: string): 'red' | 'yellow' | 'green' | 'default' {
    if (p === 'high')   return 'red'
    if (p === 'medium') return 'yellow'
    if (p === 'low')    return 'green'
    return 'default'
  }
</script>

<div class="card" role="button" tabindex="0" onclick={onClick} onkeydown={e => e.key === 'Enter' && onClick()}>
  <div class="card-header">
    <span class="card-title">{task.name}</span>
    <Badge label={task.lane} color="blue" />
  </div>
  {#if task.description}
    <p class="card-desc">{task.description}</p>
  {/if}
  <div class="card-badges">
    {#if task.priority}
      <Badge label={task.priority} color={priorityColor(task.priority)} />
    {/if}
    {#if task.status}
      <Badge label={task.status} />
    {/if}
    {#each splitCSV(task.tags) as tag (tag)}
      <Badge label={tag} />
    {/each}
  </div>
  {#if task.assigned_to}
    <span class="card-assignee">{task.assigned_to}</span>
  {/if}
</div>

<style>
  .card {
    background: #fff;
    border: 1px solid #e5e7eb;
    border-radius: 8px;
    padding: 12px;
    cursor: pointer;
    transition: box-shadow 0.15s;
    display: flex;
    flex-direction: column;
    gap: 6px;
  }
  .card:hover { box-shadow: 0 2px 8px rgba(0,0,0,0.08); }
  .card-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    gap: 8px;
  }
  .card-title {
    font-weight: 600;
    font-size: 0.9rem;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .card-desc {
    font-size: 0.8rem;
    color: #6b7280;
    margin: 0;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .card-badges {
    display: flex;
    gap: 4px;
    flex-wrap: wrap;
  }
  .card-assignee {
    font-size: 0.75rem;
    color: #9ca3af;
  }
</style>
