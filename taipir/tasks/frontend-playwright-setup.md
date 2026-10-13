---
name: frontend-playwright-setup
description: Setup playwright for browser automation
board: main
lane: done
status: complete
tags: frontend, svelte, testing
created-at: 2026-02-24
created-by: srmullen
---

# Task

AI coding agents need to be able to interact and debug the frontend. Need to have frontend integration tests. May want to have playwright tests integrated into the cicd pipeline (backlog task).

# Goals

- Initial setup of playwright.
- Write tests for frontend as it is currently.
- If tests uncover errors then create tasks to fix the errors.

# Child Tasks

| Task name                              | Description                                                      |
|----------------------------------------|------------------------------------------------------------------|
| `frontend-playwright-install`          | Install @playwright/test, write config, add npm scripts, smoke test |
| `frontend-playwright-mocks`            | Shared mock data fixtures and API route-interception helpers     |
| `frontend-playwright-shell-tests`      | App shell tests: page load, view toggle, Escape key, new-task button |
| `frontend-playwright-list-tests`       | ListView tests: task rows, lane/text filters, detail panel open  |
| `frontend-playwright-board-tests`      | BoardView tests: columns, card placement, drag-and-drop PATCH    |
| `frontend-playwright-form-tests`       | TaskDetail + TaskForm tests: detail data, edit, delete, validation |

---

## Execution Report

**Date:** 2026-02-24

### Changes

- `web/package.json`: Added `test:e2e` (`playwright test`) and `test:e2e:ui` (`playwright test --ui`) scripts; `@playwright/test` added as devDependency
- `web/playwright.config.ts`: New config file — Chromium-only, port 5174 (avoids conflict with any existing dev server on 5173), `webServer` auto-starts `vite dev`, `reuseExistingServer` in non-CI mode
- `web/.gitignore`: Added `test-results/` and `playwright-report/` entries
- `web/src/lib/components/BoardColumn.svelte`: Added `data-lane={lane}` attribute to the column root `<div>` for stable Playwright selectors
- `web/tests/fixtures/tasks.ts`: Three mock `Task` objects covering backlog, in-progress, and done lanes; `mockLanes` array matching the default taipir config
- `web/tests/helpers/api.ts`: `setupApiMocks(page, opts?)` — single `page.route(/\/api\//)` handler that inspects URL + method and returns appropriate mock responses; filters by `lane`, `assigned`, `priority`, and `status` query params
- `web/tests/helpers/index.ts`: Barrel re-export of `setupApiMocks`
- `web/tests/smoke.test.ts`: App loads, header is visible, title reads "taipir"
- `web/tests/shell.test.ts`: 6 tests — default board view, view toggle, new-task button, Escape closes form, Escape closes detail panel
- `web/tests/list-view.test.ts`: 5 tests — all tasks render, lane filter, assigned-to filter (with debounce wait), click-to-detail, Escape closes panel
- `web/tests/board-view.test.ts`: 5 tests — all lane columns render, task-alpha in backlog, task-beta in in-progress, card click opens detail, drag-to-column sends PATCH
- `web/tests/forms.test.ts`: 9 tests — detail shows name/description/assignee, Edit opens pre-filled form, Save sends PATCH, delete shows confirmation, Confirm sends DELETE; create modal title, empty-name validation error, Create sends POST, Cancel closes modal

### Decisions & Trade-offs

- Used port 5174 for the Playwright webServer to avoid collisions with any existing Vite dev server on the default port 5173 — discovered during initial test run which was silently hitting a different app
- All tests use `page.route()` interception instead of a live taipir server; the single regex handler `/\/api\//` covers all API paths and filters by query params to support lane/assigned/priority/status filters
- Added `data-lane={lane}` to `BoardColumn.svelte` — the only component change, one attribute, no visual or behavioral impact; makes column selectors in board tests stable
- `TaskForm` uses custom JS validation (not native HTML `required`), so validation tests assert `.field-error` text rather than `validationMessage`
- `assigned-to` filter test uses `page.waitForResponse()` to handle the 300ms debounce in ListView rather than `page.waitForTimeout()`

### Follow-up Tasks

- `frontend-playwright-cicd`: Add Playwright test step to the CI workflow (see `cicd-ci-workflow` task backlog)
