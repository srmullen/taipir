---
name: frontend-playwright-list-tests
description: Playwright tests for the ListView — task rendering, lane/priority filters, sort, and clicking a task to open the detail panel.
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

- Write Playwright tests covering `ListView.svelte` behaviour
- Tests mount the app in list view and use `setupApiMocks` from `frontend-playwright-mocks`
- Cover: task rows render, lane filter narrows results, text filter narrows results, clicking a row opens the task detail panel

# Implementation

Create `web/tests/list-view.test.ts`.

**Scenarios to cover:**

1. **Tasks render in the table** — after loading, mock tasks appear as rows (verify at least one task name is visible)
2. **Lane filter** — select a specific lane from the lane dropdown → only tasks in that lane are visible
3. **Text filter (assigned)** — type an assignee name → only rows with that assignee are shown; clear filter → all rows visible again
4. **Click a row opens detail panel** — click on a task row or card → a detail panel/sidebar appears showing the task name
5. **Detail panel closes** — click a close button or press Escape → panel is gone

```ts
import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks } from './fixtures/tasks'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  // Switch to list view
  await page.getByRole('button', { name: /list/i }).click()
})

test('renders all mock tasks in the table', async ({ page }) => {
  for (const task of mockTasks) {
    await expect(page.getByText(task.name)).toBeVisible()
  }
})

test('lane filter shows only matching tasks', async ({ page }) => {
  // Select 'in-progress' from the lane dropdown
  await page.locator('select').filter({ hasText: /lane|all/i }).selectOption('in-progress')
  // task-beta is in-progress
  await expect(page.getByText('task-beta')).toBeVisible()
  // task-alpha is backlog — should be hidden
  await expect(page.getByText('task-alpha')).not.toBeVisible()
})

test('assigned-to filter narrows results', async ({ page }) => {
  // Type the assignee for task-beta
  const assignedInput = page.getByPlaceholder(/assigned/i)
  await assignedInput.fill('bob')
  await expect(page.getByText('task-beta')).toBeVisible()
  await expect(page.getByText('task-alpha')).not.toBeVisible()

  await assignedInput.clear()
  // After clearing, task-alpha should reappear
  await expect(page.getByText('task-alpha')).toBeVisible()
})

test('clicking a task row opens the detail panel', async ({ page }) => {
  await page.getByText('task-alpha').click()
  // Detail panel should show the task name prominently
  await expect(page.locator('[data-testid="task-detail"], aside, .detail-panel')).toBeVisible()
  await expect(page.locator('[data-testid="task-detail"], aside').getByText('task-alpha')).toBeVisible()
})

test('detail panel closes on Escape', async ({ page }) => {
  await page.getByText('task-alpha').click()
  await expect(page.locator('[data-testid="task-detail"], aside, .detail-panel')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('[data-testid="task-detail"], aside, .detail-panel')).not.toBeVisible()
})
```

**Notes for implementer:**

- If `ListView.svelte` renders tasks via a `<table>`, use `page.getByRole('row')` to count rows. If it's a `<ul>` list, use `page.getByRole('listitem')`.
- The lane dropdown and assigned-to input selectors above use heuristics. Adjust to match the actual element attributes in `ListView.svelte`. Adding a `data-testid="lane-filter"` attribute to the select and `data-testid="assigned-filter"` to the text input makes these selectors stable.
- If clicking a row triggers navigation rather than opening a panel, adjust the detail panel assertion to check the new URL or page content.

# Acceptance Criteria

- `web/tests/list-view.test.ts` exists
- All 5 tests pass under `npm run test:e2e`
- No test requires a live taipir server
- Lane filter test correctly shows only `task-beta` when "in-progress" is selected
- Clicking a task row reveals a detail panel containing the task name
