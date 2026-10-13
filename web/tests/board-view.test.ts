import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { lane, mockBoards, mockTasks } from './fixtures/tasks'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  // The landing view is the first board; wait for it to load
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

test('clicking a task card opens the task page', async ({ page }) => {
  await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()
  await expect(page.locator('.task-page')).toBeVisible()
  await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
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

test('columns appear in the order GET /api/boards returns the lanes', async ({ page }) => {
  // Deliberately neither alphabetical nor sorted by `order`: the server has
  // already put lanes in display order, and the UI must not re-sort them.
  const boards = [
    { name: 'main', prefix: 'MAIN', description: '', lanes: [lane('zeta', 2), lane('alpha', 1), lane('mid'), lane('beta')] },
  ]
  await setupApiMocks(page, { boards, tasks: [] })
  await page.goto('/b/main')
  const columns = page.locator('.board [data-lane]')
  await expect(columns).toHaveCount(4)
  expect(await columns.evaluateAll(els => els.map(el => el.getAttribute('data-lane')))).toEqual(['zeta', 'alpha', 'mid', 'beta'])
})

test('a task with no lane, or a lane its board does not have, appears in no column and causes no error', async ({ page }) => {
  const pageErrors: Error[] = []
  page.on('pageerror', e => pageErrors.push(e))
  await setupApiMocks(page, {
    boards: mockBoards,
    tasks: [
      ...mockTasks,
      { name: 'no-lane-task', board: 'main', lane: '' },
      { name: 'dangling-lane-task', board: 'main', lane: 'nonexistent' },
    ],
  })
  await page.goto('/b/main')
  await expect(page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' })).toBeVisible()

  // Only the board's own lanes are columns — no column is invented for a
  // lane value the board doesn't have, and none for "no lane".
  await expect(page.locator('.board [data-lane]')).toHaveCount(mockBoards[0].lanes.length)
  await expect(page.locator('.card-title', { hasText: 'no-lane-task' })).toHaveCount(0)
  await expect(page.locator('.card-title', { hasText: 'dangling-lane-task' })).toHaveCount(0)
  await expect(page.locator('.error-banner')).not.toBeVisible()
  expect(pageErrors).toEqual([])
})
