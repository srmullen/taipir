---
name: frontend-playwright-shell-tests
description: Playwright tests for the app shell — page load, board/list view toggle, Escape key, and new-task button.
board: main
lane: done
status: complete
tags: frontend, svelte, testing
created-at: 2026-02-24
created-by: Claude
parent: frontend-playwright-setup
depends-on: frontend-playwright-mocks
---

# Goals

- Write Playwright tests covering `App.svelte` behaviour at the shell level
- Tests use `setupApiMocks` from `frontend-playwright-mocks` so no live server is needed
- Cover: initial render, view toggle button, keyboard shortcut (Escape closes panel), new-task button opens form

# Implementation

Create `web/tests/shell.test.ts`.

**Scenarios to cover:**

1. **Page load** — navigate to `/`, header is visible, either BoardView or ListView is rendered (whichever is default), no console errors from missing API responses
2. **View toggle** — click the "List" toggle button → ListView appears; click "Board" → BoardView appears
3. **New task button** — click "+ New Task" button → the create-task form modal is visible
4. **Escape closes form** — open the create-task form, press Escape → form is no longer visible
5. **Escape closes detail panel** — if a detail panel is open (simulate by clicking a task card), press Escape → panel is no longer visible

```ts
import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
})

test('renders the app header', async ({ page }) => {
  await expect(page.locator('header')).toBeVisible()
})

test('toggles between board and list view', async ({ page }) => {
  // Default should be board view — adjust selector to match App.svelte's actual structure
  const listButton = page.getByRole('button', { name: /list/i })
  await listButton.click()
  // ListView renders a table or a list element
  await expect(page.locator('table, [data-testid="list-view"]')).toBeVisible()

  const boardButton = page.getByRole('button', { name: /board/i })
  await boardButton.click()
  // BoardView renders column headers matching lane names
  await expect(page.locator('[data-testid="board-view"], .board-columns')).toBeVisible()
})

test('new task button opens the create form', async ({ page }) => {
  await page.getByRole('button', { name: /new task/i }).click()
  // TaskForm should be visible — look for a form element or a named input
  await expect(page.locator('form')).toBeVisible()
  await expect(page.getByLabel(/name/i)).toBeVisible()
})

test('Escape closes the create form', async ({ page }) => {
  await page.getByRole('button', { name: /new task/i }).click()
  await expect(page.locator('form')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('form')).not.toBeVisible()
})
```

**Selector strategy**: Prefer `getByRole`, `getByLabel`, and `getByText` over CSS selectors. If the existing Svelte components lack ARIA roles or `data-testid` attributes, add minimal `data-testid` attributes to the relevant elements in `App.svelte`, `BoardView.svelte`, and `ListView.svelte` as needed — keep the changes minimal (one attribute per container).

If the default view is list rather than board, adjust the toggle test accordingly after observing the actual rendered output.

# Acceptance Criteria

- `web/tests/shell.test.ts` exists
- All tests in this file pass under `npm run test:e2e`
- No test relies on a live taipir server (all API routes are intercepted)
- `Escape closes the create form` test passes (verifying the keyboard handler in `App.svelte`)
- `toggles between board and list view` test passes, confirming both views mount without error
