---
name: gh-53-codemirror-body-editor
description: CodeMirror Markdown body editor for TaskPage edit mode
lane: review
tags: frontend
created-at: "2026-07-23"
created-by: Claude
priority: medium
parent: gh-49-task-detail-page
depends-on: gh-51-task-detail-edit-mode
---

Source: https://github.com/srmullen/taipir/issues/53

## What to build

Replace the plain `<textarea>` used for the `body` field in `TaskPage` edit mode (from #51) with a CodeMirror 6 editor, giving Markdown syntax highlighting while editing. This is the first frontend dependency taken on purely for text editing — see `docs/adr/0013-task-detail-page-replaces-panel-and-modal.md` for the rationale.

- Add `codemirror` and `@codemirror/lang-markdown` as new frontend dependencies.
- Build a reusable wrapper component that mounts an `EditorView` with `basicSetup` + the Markdown language extension + line wrapping, exposes a bindable string value, and tears down the view on unmount.
- Applies to the `body` field only in edit mode; `description` stays a plain single-line text input (unchanged).
- View mode is unaffected — it keeps rendering the saved body through the existing `marked` + `DOMPurify` pipeline (no live split-preview pane).
- Cmd/Ctrl+Enter must still trigger save when focus is inside the CodeMirror editor (extends #51's save shortcut to this new focus target — CodeMirror's own keymap must not swallow the binding).
- No formatting toolbar, no split-preview pane — out of scope per the PRD.
- Sanity-check the resulting bundle size and note it in the PR description (not a blocking gate).

## Acceptance criteria

- [ ] `codemirror` + `@codemirror/lang-markdown` are added to `web/package.json`
- [ ] Edit mode's `body` field renders as a CodeMirror editor with Markdown syntax highlighting and line wrapping
- [ ] Typing in the editor updates the value that gets saved as `body` on Save
- [ ] View mode (non-editing) is unchanged — body still renders via marked/DOMPurify
- [ ] `description` remains a plain text input, not CodeMirror
- [ ] Cmd/Ctrl+Enter saves the task while focus is inside the CodeMirror editor
- [ ] The editor unmounts cleanly with no leaked instances when `TaskPage` closes or switches away from edit mode
- [ ] Playwright e2e coverage: CodeMirror editor is present in edit mode, typing in it and saving persists the new `body`, Cmd/Ctrl+Enter saves from inside the editor

## Blocked by

- #51 (gh-51-task-detail-edit-mode)
