---
name: lane-workflow-web-ui
description: Board view affordance to view a lane's workflow, rendered read-only
board: main
lane: done
status: complete
tags: ready-for-agent
created-at: "2026-08-14"
created-by: Claude (grilling session)
parent: lane-workflow-docs
depends-on: lane-workflow-read-path
---

## Parent

lane-workflow-docs

## What to build

Board view gains a per-lane/column affordance (e.g. a small icon or "View workflow" link) shown only when that lane's `has_workflow` is `true` (from `GET /api/boards`). Selecting it fetches `GET /api/lanes/{name}/workflow?board=` and renders the content read-only, reusing the existing `marked` + `DOMPurify` markdown-rendering pipeline already used for task bodies on `TaskPage.svelte` — no new rendering dependency. This is a view-only surface: no editor, no write path, matching the filesystem-only editing decision in docs/adr/0026.

## Acceptance criteria

- [x] A lane/column with `has_workflow: true` shows a visible affordance to view its workflow; a lane with `has_workflow: false` shows nothing
- [x] Selecting the affordance fetches and renders the workflow content as formatted markdown, matching how task bodies are already rendered
- [x] No editing UI is present — the surface is read-only
- [x] Verified live against a running `taipir server` in a browser (per this repo's guidance to test UI changes live before calling them done), since no new automated UI test harness is being introduced for this slice

## Blocked by

- lane-workflow-read-path — needs the `GET /api/lanes/{name}/workflow` endpoint and the `has_workflow` flag on `GET /api/boards`
