import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'

test('switcher is hidden when only the default board is configured', async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  await expect(page.locator('.board-view')).toBeVisible()
  await expect(page.locator('.board-switcher')).not.toBeVisible()
})

test.describe('with multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto('/')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
  })

  test('switcher is visible and lists every board, default first', async ({ page }) => {
    const switcher = page.locator('.board-switcher')
    await expect(switcher).toBeVisible()
    const options = switcher.locator('option')
    await expect(options).toHaveText(['Default', 'proja'])
  })

  test('selecting a board scopes the Kanban columns to that board\'s lanes', async ({ page }) => {
    // Default board's lanes are visible initially
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
    await expect(page.locator('[data-lane="triage"]')).not.toBeVisible()

    await page.locator('.board-switcher').selectOption('proja')

    // proja's own lanes replace the default board's lanes
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    await expect(page.locator('[data-lane="shipped"]')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).not.toBeVisible()
  })

  test('selecting a board scopes the visible tasks to that board', async ({ page }) => {
    await expect(page.locator('.card-title', { hasText: 'task-alpha' })).toBeVisible()

    await page.locator('.board-switcher').selectOption('proja')

    await expect(page.locator('[data-lane="triage"] .card-title', { hasText: 'proja-task' })).toBeVisible()
    await expect(page.locator('.card-title', { hasText: 'task-alpha' })).not.toBeVisible()
  })

  test('switching boards fetches tasks scoped by the board query param', async ({ page }) => {
    const requestPromise = page.waitForRequest(
      req => req.url().includes('/api/tasks?') && req.url().includes('board=proja'),
    )
    await page.locator('.board-switcher').selectOption('proja')
    await requestPromise
  })
})
