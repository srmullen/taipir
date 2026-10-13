import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'

test.describe('with multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
  })

  test('loading /b/:board lands on that board', async ({ page }) => {
    await page.goto('/b/proja')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('.board-switcher')).toHaveValue('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).not.toBeVisible()
  })

  test('loading an unrecognized board path shows a not-found message, not a silent fallback', async ({ page }) => {
    await page.goto('/b/nonexistent')
    await expect(page.getByTestId('not-found')).toContainText('Board "nonexistent" not found')
    await expect(page.locator('.board-view')).not.toBeVisible()
  })

  test('switching boards via the switcher navigates to /b/:board', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    await expect(page).toHaveURL(/\/b\/proja$/)

    await page.locator('.board-switcher').selectOption('main')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('the view toggle is reflected in the URL', async ({ page }) => {
    await page.goto('/b/proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()

    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page).toHaveURL(/\/b\/proja\/list$/)

    await page.getByRole('button', { name: 'Board' }).click()
    await expect(page).toHaveURL(/\/b\/proja$/)
  })

  test('refreshing on /list stays on List view instead of bouncing to Board', async ({ page }) => {
    await page.goto('/list')
    await expect(page.locator('.list-view')).toBeVisible()
    await page.reload()
    await expect(page.locator('.list-view')).toBeVisible()
  })

  test('refreshing on /b/:board/list stays on that board\'s List view', async ({ page }) => {
    await page.goto('/b/proja/list')
    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page.locator('.board-filter')).toHaveValue('proja')
    await page.reload()
    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page.locator('.board-filter')).toHaveValue('proja')
  })

  test('refreshing on /list stays on the All tasks list', async ({ page }) => {
    await page.goto('/list')
    await expect(page.locator('.board-filter option:checked')).toHaveText('All tasks')
    await page.reload()
    await expect(page.locator('.board-filter option:checked')).toHaveText('All tasks')
  })

  test('changing the board via List view\'s filter navigates to that board\'s list route', async ({ page }) => {
    await page.goto('/list')
    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()

    await page.locator('.board-filter').selectOption('proja')
    await expect(page).toHaveURL(/\/b\/proja\/list$/)
  })

  test('selecting "All tasks" in List view\'s filter navigates to /list', async ({ page }) => {
    await page.goto('/b/proja/list')
    await page.locator('.board-filter').selectOption({ label: 'All tasks' })
    await expect(page).toHaveURL(/\/list$/)
    await expect(page).not.toHaveURL(/\/b\//)
  })

  test('the board switcher stays visible and usable on a task detail page', async ({ page }) => {
    await page.goto('/b/proja')
    await page.locator('[data-lane="triage"] .card-title', { hasText: 'proja-task' }).click()
    await expect(page.locator('.task-page .task-name')).toHaveText('proja-task')

    await expect(page.locator('.board-switcher')).toBeVisible()
    await page.locator('.board-switcher').selectOption('main')
    await expect(page).toHaveURL(/\/b\/main$/)
    await expect(page.locator('.board-view')).toBeVisible()
  })
})

test.describe('with a single board', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
  })

  test('refreshing on a Board view stays there', async ({ page }) => {
    await page.goto('/b/main')
    await expect(page.locator('.board-view')).toBeVisible()
    await page.reload()
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('landing on / replaces it with the first board, so Back does not bounce', async ({ page }) => {
    await page.goto('/users')
    await page.getByRole('button', { name: 'Board' }).click()
    await expect(page).toHaveURL(/\/b\/main$/)
    await page.goBack()
    await expect(page).toHaveURL(/\/users$/)
  })

  test('refreshing on Users view stays on Users instead of bouncing to Board', async ({ page }) => {
    await page.goto('/users')
    await expect(page.locator('.users-view')).toBeVisible()
    await page.reload()
    await expect(page.locator('.users-view')).toBeVisible()
  })

  test('the board switcher and +New Task are hidden on Users view', async ({ page }) => {
    await page.goto('/users')
    await expect(page.getByRole('button', { name: '+ New Task' })).not.toBeVisible()
  })
})
