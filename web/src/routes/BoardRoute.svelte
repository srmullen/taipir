<script lang="ts">
  import type { Board, Task } from '../lib/api'
  import BoardView from './BoardView.svelte'
  import { NotFound } from '../lib/components'

  let { board = '', boards = [], boardsLoaded = false, onselect, onhiddenlaneclick }: {
    board?: string
    boards?: Board[]
    boardsLoaded?: boolean
    onselect?: (task: Task) => void
    onhiddenlaneclick?: (lane: string) => void
  } = $props()

  // Only a *named* board can be "not found" — the default board (board ===
  // '', per GLOSSARY.md's Default board entry) always exists implicitly.
  let notFound = $derived(boardsLoaded && board !== '' && !boards.some(b => b.name === board))
</script>

{#if notFound}
  <NotFound message={`Board "${board}" not found.`} />
{:else}
  <BoardView {board} {onselect} {onhiddenlaneclick} />
{/if}
