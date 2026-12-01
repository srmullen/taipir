<script lang="ts">
  import { navigate } from 'svelte-routing'
  import type { Board, Task } from '../lib/api'
  import BoardView from './BoardView.svelte'
  import { NotFound } from '../lib/components'
  import { boardViewPath } from '../lib/routes'

  let { board = '', boards = [], boardsLoaded = false, onselect }: {
    board?: string
    boards?: Board[]
    boardsLoaded?: boolean
    onselect?: (task: Task) => void
  } = $props()

  let notFound = $derived(boardsLoaded && board !== '' && !boards.some(b => b.name === board))

  // A Board view needs a board to have columns, and there is no default
  // board (ADR-0028). So the board-less route ('/') lands on the first real
  // board, replacing the history entry so Back doesn't bounce straight back
  // here. With no boards at all there is nothing to land on, and an empty
  // state is shown instead.
  $effect(() => {
    if (board === '' && boardsLoaded && boards.length > 0) {
      navigate(boardViewPath(boards[0].name), { replace: true })
    }
  })
</script>

{#if board === ''}
  {#if boardsLoaded && boards.length === 0}
    <div class="no-boards" data-testid="no-boards">
      <p>No boards yet. Every subdirectory of the boards directory is a board, and every Lane file in it is a column.</p>
      <p>Tasks that are on no board are in the List view.</p>
    </div>
  {/if}
{:else if notFound}
  <NotFound message={`Board "${board}" not found.`} />
{:else}
  <BoardView {board} {onselect} />
{/if}

<style>
  .no-boards {
    display: flex;
    flex-direction: column;
    align-items: center;
    gap: 6px;
    padding: 60px 20px;
    color: #6b7280;
    font-size: 0.95rem;
    text-align: center;
  }
  .no-boards p { margin: 0; }
</style>
