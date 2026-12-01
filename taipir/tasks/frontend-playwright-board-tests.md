---
name: frontend-playwright-board-tests
description: Playwright tests for the BoardView — column rendering, task cards, and drag-to-move lane change.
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

- Write Playwright tests covering `BoardView.svelte` and `BoardColumn.svelte`
- Tests default to board view and use `setupApiMocks`
- Cover: lane columns render, task cards appear in the correct column, clicking a card opens the detail panel, drag-and-drop triggers a PATCH request

# Implementation

Create `web/tests/board-view.test.ts`.

**Scenarios to cover:**

1. **Lane columns render** — board view shows a column for at least the lanes represented in mock data (backlog, in-progress, done)
2. **Tasks appear in the correct column** — `task-alpha` (backlog) appears in the backlog column; `task-beta` (in-progress) appears in the in-progress column
3. **Click a card opens detail panel** — click the `task-beta` card → detail panel appears with that task's name
4. **Drag-and-drop triggers a PATCH request** — drag `task-alpha` from backlog to the todo column; verify the app sends a PATCH request to `/api/tasks/task-alpha` (use `page.waitForRequest`)

```ts
import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  // Default should be board view; if not, click the board toggle
  const boardBtn = page.getByRole('button', { name: /board/i })
  if (await boardBtn.isVisible()) {
    await boardBtn.click()
  }
})

test('renders a column for each lane with tasks', async ({ page }) => {
  // BoardColumn renders a heading or label per lane
  await expect(page.getByText(/backlog/i)).toBeVisible()
  await expect(page.getByText(/in-progress/i)).toBeVisible()
})

test('task-alpha card is in the backlog column', async ({ page }) => {
  // Find the backlog column and verify task-alpha is inside it
  const backlogCol = page.locator('[data-lane="backlog"], [data-testid="column-backlog"]')
  await expect(backlogCol).toBeVisible()
  await expect(backlogCol.getByText('task-alpha')).toBeVisible()
})

test('task-beta card is in the in-progress column', async ({ page }) => {
  const inProgressCol = page.locator('[data-lane="in-progress"], [data-testid="column-in-progress"]')
  await expect(inProgressCol).toBeVisible()
  await expect(inProgressCol.getByText('task-beta')).toBeVisible()
})

test('clicking a task card opens the detail panel', async ({ page }) => {
  await page.getByText('task-beta').click()
  await expect(page.locator('[data-testid="task-detail"], aside, .detail-panel')).toBeVisible()
})

test('drag a card to a new column sends a PATCH request', async ({ page }) => {
  const card = page.locator('[data-lane="backlog"]').getByText('task-alpha')
  const todoCol = page.locator('[data-lane="todo"], [data-testid="column-todo"]')

  const patchRequest = page.waitForRequest(req =>
    req.url().includes('/api/tasks/task-alpha') && req.method() === 'PATCH',
  )

  // HTML5 drag-and-drop simulation
  await card.dragTo(todoCol)

  // If dragTo doesn't trigger HTML5 DnD events, use manual dispatchEvent approach:
  // const cardBox = await card.boundingBox()
  // const todoBox = await todoCol.boundingBox()
  // await page.mouse.move(cardBox!.x + cardBox!.width / 2, cardBox!.y + cardBox!.height / 2)
  // await page.mouse.down()
  // await page.mouse.move(todoBox!.x + todoBox!.width / 2, todoBox!.y + todoBox!.height / 2)
  // await page.mouse.up()

  await patchRequest
})
```

**Notes for implementer:**

- `BoardColumn.svelte` uses HTML5 native drag-and-drop (`draggable`, `ondragstart`, `ondrop`). Playwright's `dragTo` works for HTML5 DnD in Chromium. If it does not trigger the drop handler, use the manual `page.dispatchEvent` approach shown in the comment above.
- The `data-lane` attribute is the cleanest way to select specific columns. If `BoardColumn.svelte` does not already have `data-lane="{lane}"` on its root element, add it — it's a one-line change and makes selectors stable.
- If the PATCH request test is flaky due to optimistic update timing, add a `await page.waitForLoadState('networkidle')` before asserting.

# Acceptance Criteria

- `web/tests/board-view.test.ts` exists
- All 5 tests pass under `npm run test:e2e`
- No test requires a live taipir server
- `task-alpha card is in the backlog column` confirms correct lane grouping
- `drag a card to a new column sends a PATCH request` confirms the drag-and-drop handler fires a network request
