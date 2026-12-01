---
name: project-title
description: Add a project-wide title config field, shown as the leading segment of the browser tab title in the web UI
board: main
lane: done
tags: enhancement
created-at: "2026-08-11"
created-by: Claude
---

## What to build

Add an optional project-wide `title` field, resolved via `/grill-with-docs` (glossary entries already written to `CONTEXT.md`: **Project** now lists `title`; new **Project title** term).

- `pkg/config`: `Config.Title string \`toml:"title"\`` on the top-level struct. Zero value `""` is the correct "unset" default — no default-application logic needed.
- `pkg/server`: new `GET /api/project` handler returning `{"title": "<cfg.Title>"}` (raw value, no server-side fallback text), registered alongside the existing `/api/boards` route. `cfg.Title` comes from the startup-cached `s.cfg`, same as `Boards`/`Lanes` today — deliberately not re-read per-request; a future dynamic-config feature will make title, boards, and other fields live together in one pass, not title alone.
- Web UI: new `getProject()` in `web/src/lib/api/`; `App.svelte` fetches it in `onMount` alongside `getBoards()`. In the existing `$effect` that sets `document.title`, when title is non-empty, use `{title} – {page label}` for all five cases (New Task / task name / Users / `{board} List` / `{board}`); when empty, keep today's exact `{page label} – Taipir` format unchanged (zero behavior change for projects without a title). The in-app header `<span class="app-title">taipir</span>` is explicitly out of scope — stays hardcoded.
- `cmd/init.go`: add a commented `# title = "My Project"` line to the scaffolded `taipir.toml` template.

## Acceptance criteria

- [x] `taipir.toml` `title` field parses; `pkg/config` load test covers set and default-empty cases
- [x] `GET /api/project` returns `{"title": ...}`; `pkg/server` handler test covers set and unset cases
- [x] Web UI tab title is `{title} – {page label}` when configured, unchanged `{page label} – Taipir` otherwise, across all five title states in `App.svelte`
- [x] In-app header unaffected
- [x] `taipir init` scaffold includes commented `# title = "My Project"`
- [x] `CONTEXT.md`'s Project / Project title entries match shipped behavior

## Blocked by

None — design locked, ready to implement.

## Comments

Implemented: `Config.Title`, `GET /api/project`, `App.svelte` tab-title logic,
`taipir init` scaffold line. `go build`/`go vet`/`go test ./...` and
`svelte-check`/`vite build` all pass; smoke-tested `GET /api/project` against
a real server with `title = "Acme"` set. Left in `review` rather than `done`
because I couldn't confirm the actual browser tab visually — the Claude in
Chrome extension wasn't connected in this session, so verify the tab title
manually in a browser before moving to `done`.
