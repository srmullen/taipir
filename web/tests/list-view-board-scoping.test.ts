import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'

async function openListView(page: import('@playwright/test').Page) {
  await page.getByRole('button', { name: 'List' }).click()
  await expect(page.locator('.list-view')).toBeVisible()
  // Wait for the loading spinner to go away
  await expect(page.locator('.list-view table tbody tr td:first-child').first()).toBeVisible()
}

test.describe('with multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto('/')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
  })

  test('entering List view defaults its board filter to the app-level current board', async ({ page }) => {
    await openListView(page)
    await expect(page.locator('.board-filter')).toHaveValue('main')
    // The current board's tasks only, no Board column
    await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
    await expect(page.locator('tbody').getByText('proja-task')).not.toBeVisible()
    await expect(page.getByRole('columnheader', { name: 'Board' })).not.toBeVisible()
  })

  test('switching from Board view to List view preserves the selected board', async ({ page }) => {
    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()

    await openListView(page)
    await expect(page.locator('.board-filter')).toHaveValue('proja')
    await expect(page.locator('tbody').getByText('proja-task')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()
  })

  test('selecting "All tasks" shows cross-board tasks and a Board column', async ({ page }) => {
    await openListView(page)

    await page.locator('.board-filter').selectOption({ label: 'All tasks' })

    await expect(page.getByRole('columnheader', { name: 'Board' })).toBeVisible()
    await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
    await expect(page.locator('tbody').getByText('proja-task')).toBeVisible()
  })

  test('selecting a specific board hides the Board column and scopes tasks', async ({ page }) => {
    await openListView(page)

    await page.locator('.board-filter').selectOption({ label: 'All tasks' })
    await expect(page.getByRole('columnheader', { name: 'Board' })).toBeVisible()

    await page.locator('.board-filter').selectOption('proja')

    await expect(page.getByRole('columnheader', { name: 'Board' })).not.toBeVisible()
    await expect(page.locator('tbody').getByText('proja-task')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()
  })
})

test('the board filter lists only "All tasks" plus real boards, with no default entry', async ({ page }) => {
  await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
  await page.goto('/b/main/list')
  await expect(page.locator('.board-filter option')).toHaveText(['All tasks', 'main', 'proja'])
})

test('the list view with no board in the URL shows every board\'s tasks', async ({ page }) => {
  await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
  await page.goto('/list')
  await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
  await expect(page.locator('tbody').getByText('proja-task')).toBeVisible()
})

test('board filter is absent from List view when there are no boards', async ({ page }) => {
  await setupApiMocks(page, { boards: [] })
  await page.goto('/list')
  await expect(page.locator('.list-view table tbody tr td:first-child').first()).toBeVisible()
  await expect(page.locator('.board-filter')).not.toBeVisible()
})
