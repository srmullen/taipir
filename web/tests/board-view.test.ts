import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  // Default view is board; wait for it to load
  await expect(page.locator('.board-view')).toBeVisible()
  // Wait until loading spinner is gone (columns render)
  await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
})

test('renders a column for each lane', async ({ page }) => {
  const expectedLanes = ['backlog', 'todo', 'in-progress', 'review', 'done', 'cancelled']
  for (const lane of expectedLanes) {
    await expect(page.locator(`[data-lane="${lane}"]`)).toBeVisible()
  }
})

test('task-alpha card is in the backlog column', async ({ page }) => {
  const backlogCol = page.locator('[data-lane="backlog"]')
  await expect(backlogCol.locator('.card-title', { hasText: 'task-alpha' })).toBeVisible()
})

test('task-beta card is in the in-progress column', async ({ page }) => {
  const inProgressCol = page.locator('[data-lane="in-progress"]')
  await expect(inProgressCol.locator('.card-title', { hasText: 'task-beta' })).toBeVisible()
})

test('clicking a task card opens the detail panel', async ({ page }) => {
  await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()
  await expect(page.locator('.panel-backdrop')).toBeVisible()
  await expect(page.locator('.detail-panel .task-name')).toHaveText('task-beta')
})

test('no error banner is shown when tasks load successfully', async ({ page }) => {
  await expect(page.locator('.error-banner')).not.toBeVisible()
})

test('each lane column shows the correct number of task cards', async ({ page }) => {
  await expect(page.locator('[data-lane="backlog"] [role="listitem"]')).toHaveCount(1)
  await expect(page.locator('[data-lane="in-progress"] [role="listitem"]')).toHaveCount(1)
  await expect(page.locator('[data-lane="done"] [role="listitem"]')).toHaveCount(1)
  await expect(page.locator('[data-lane="todo"] [role="listitem"]')).toHaveCount(0)
})

test('drag a card to a new column sends a PATCH request', async ({ page }) => {
  const card = page.locator('[data-lane="backlog"] [role="listitem"]').first()
  const todoCol = page.locator('[data-lane="todo"]')

  const patchPromise = page.waitForRequest(
    req => req.url().includes('/api/tasks/') && req.method() === 'PATCH',
  )

  await card.dragTo(todoCol)
  await patchPromise
})
