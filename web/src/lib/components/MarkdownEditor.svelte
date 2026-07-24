<script lang="ts">
  import { onMount, onDestroy } from 'svelte'
  import { basicSetup } from 'codemirror'
  import { EditorView } from '@codemirror/view'
  import { markdown } from '@codemirror/lang-markdown'

  let { value = $bindable('') }: { value?: string } = $props()

  let container: HTMLDivElement
  let view: EditorView

  onMount(() => {
    view = new EditorView({
      doc: value,
      parent: container,
      extensions: [
        basicSetup,
        markdown(),
        EditorView.lineWrapping,
        EditorView.updateListener.of(update => {
          if (update.docChanged) value = update.state.doc.toString()
        }),
      ],
    })
  })

  onDestroy(() => view?.destroy())

  // Keeps the binding two-way: pushes changes to `value` made from outside
  // this component (e.g. a caller resetting the field) into the editor.
  // Guarded by the equality check so this doesn't fight with the
  // updateListener above, which is what sets `value` on every keystroke.
  $effect(() => {
    if (view && value !== view.state.doc.toString()) {
      view.dispatch({ changes: { from: 0, to: view.state.doc.length, insert: value } })
    }
  })
</script>

<div class="markdown-editor" bind:this={container}></div>

<style>
  .markdown-editor {
    border: 1px solid #d1d5db;
    border-radius: 6px;
    overflow: hidden;
  }

  :global(.markdown-editor .cm-editor) {
    font-size: 0.875rem;
    font-family: inherit;
  }

  :global(.markdown-editor .cm-scroller) {
    min-height: 200px;
    max-height: 400px;
    font-family: ui-monospace, monospace;
  }
</style>
