# A single task detail page replaces the slide-out panel and create/edit modal

Viewing and editing a task previously required two separate UIs: a read-only
420px slide-out panel (`TaskDetail.svelte`) for viewing, and a modal form
(`TaskForm.svelte`) for creating or editing, opened via its own "Edit"
button. Neither gave the Markdown `body` field more than a plain
`<textarea>`, and the eleven frontmatter fields in the modal were laid out
as stacked label-above-input blocks, consuming more vertical space than
their content warranted.

We replaced both with a single `TaskPage` component that handles view,
edit, and create in one place, as a wide overlay/drawer (not a full page
navigation — the board stays mounted underneath) addressable via a
`?task=<name>` query param, following the same pattern as the existing
`?board=` param rather than introducing a router library for one route. The
component toggles between an explicit view mode and edit mode (not
inline-everywhere editing), and lays out metadata as a dense property
list — one row per field, label-left/control-right — instead of the
modal's stacked blocks. "+ New Task" now opens the same component directly
in blank edit mode instead of a separate quick-create modal.

The Markdown `body` field gets a CodeMirror 6 editor
(`@codemirror/lang-markdown`) for syntax highlighting, in edit mode only —
view mode keeps rendering via the existing `marked` pipeline, so there's no
live split-preview pane to keep in sync. `description` stays a plain text
input; it's a short one-line summary field, not prose. This is the first
JS dependency taipir's web UI has taken on purely for text editing.

`parent`, `depends-on`, `related`, and `tags` move from raw comma-separated
text inputs to picker/chip inputs, backed by a single client-side fetch of
the full task list (`listTasks()` with no filters) rather than a new
backend search endpoint — task counts here don't warrant one. Candidates
are filtered by substring match as the user types and searched across all
boards, since task names are globally unique (ADR-0002) and cross-board
links are valid. `parent` is single-select (the frontmatter field holds one
name); `depends-on` and `related` are multi-select. `tags` suggests values
seen on other tasks but always accepts free-typed entries, since tags are
an open vocabulary and not references to other tasks.

## Considered Options

- Keep the panel and modal, just widen the modal / add CodeMirror to it — rejected: doesn't fix the underlying view/edit split, and the create-time-only modal still wouldn't have room for a proper editor.
- Full page navigation (`/tasks/:name`) instead of an overlay — rejected: loses board context on every click, and the server's static file handler has no SPA fallback (ADR-0009), so a path-based route would need history-fallback support the server doesn't have.
- Inline-everywhere editing (no view/edit mode toggle) — rejected: bigger interaction-design scope (per-field dirty tracking, autosave/blur-save semantics) than this change calls for.
- Server-side search endpoint for the link/tag pickers — deferred: client-side filtering of the full task list is simpler and sufficient at current scale; revisit if task counts grow large enough to make shipping the whole list wasteful.
- CodeMirror with a formatting toolbar and live split-preview — rejected for now: more UI surface and bundle size than "syntax-highlighted Markdown editing" requires, given view mode already provides a rendered preview.

## Status

accepted — the overlay-vs-path-routing rationale (including the "Full page
navigation" rejected option above) is superseded by ADR-0024, which moves
the task detail page to a full-page route. The view/edit-mode split,
CodeMirror editor, and link/tag pickers described here are unaffected.
