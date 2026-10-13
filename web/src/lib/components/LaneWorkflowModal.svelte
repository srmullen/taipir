<script lang="ts">
  import { onMount } from 'svelte'
  import { getLaneWorkflow } from '../api'
  import { renderMarkdown } from '../markdown'
  import Spinner from './Spinner.svelte'

  let { lane, board, onclose }: {
    lane: string
    board: string
    onclose: () => void
  } = $props()

  let loading = $state(true)
  let error = $state('')
  let content = $state('')

  // Fetches once per mount (lane/board are fixed for a given modal instance
  // — a new lane/board reopens the modal fresh rather than reusing it).
  onMount(() => {
    getLaneWorkflow(lane, board)
      .then(w => { content = w.content })
      .catch((e: any) => { error = e.message ?? 'Failed to load workflow' })
      .finally(() => { loading = false })
  })

  function onKeydown(e: KeyboardEvent) {
    if (e.key === 'Escape') onclose()
  }
</script>

<svelte:window onkeydown={onKeydown} />

<div
  class="backdrop"
  role="presentation"
  onclick={e => { if (e.target === e.currentTarget) onclose() }}
>
  <div
    class="modal"
    role="dialog"
    aria-modal="true"
    aria-label={`${lane} workflow`}
    tabindex="-1"
  >
    <div class="modal-header">
      <span class="modal-title">{lane} workflow</span>
      <button class="close-btn" onclick={onclose} aria-label="Close">&times;</button>
    </div>
    <div class="modal-body">
      {#if loading}
        <div class="center"><Spinner /></div>
      {:else if error}
        <div class="error-banner">{error}</div>
      {:else if !content.trim()}
        <p class="empty" data-testid="workflow-empty">This lane has no workflow written yet.</p>
      {:else}
        <div class="markdown-body">
          {@html renderMarkdown(content)}
        </div>
      {/if}
    </div>
  </div>
</div>

<style>
  .backdrop {
    position: fixed;
    inset: 0;
    background: rgba(17, 24, 39, 0.4);
    display: flex;
    align-items: center;
    justify-content: center;
    z-index: 200;
  }

  .modal {
    background: #fff;
    border-radius: 10px;
    width: min(640px, 90vw);
    max-height: 80vh;
    display: flex;
    flex-direction: column;
    box-shadow: 0 12px 32px rgba(0, 0, 0, 0.2);
  }

  .modal-header {
    display: flex;
    align-items: center;
    justify-content: space-between;
    padding: 14px 18px;
    border-bottom: 1px solid #e5e7eb;
    flex-shrink: 0;
  }

  .modal-title {
    font-weight: 600;
    font-size: 0.95rem;
    text-transform: capitalize;
  }

  .close-btn {
    background: none;
    border: none;
    font-size: 1.25rem;
    line-height: 1;
    color: #6b7280;
    cursor: pointer;
    padding: 2px 6px;
  }
  .close-btn:hover { color: #374151; }

  .modal-body {
    padding: 18px;
    overflow-y: auto;
  }

  .center {
    display: flex;
    justify-content: center;
    padding: 30px;
  }

  .empty {
    margin: 0;
    color: #6b7280;
    font-size: 0.9rem;
  }
</style>
