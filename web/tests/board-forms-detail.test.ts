import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'

test.describe('with multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto('/')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
  })

  test('create form has a board dropdown defaulting to the current app-level board', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    await expect(page.locator('form.task-form')).toBeVisible()
    await expect(page.locator('#f-board')).toHaveValue('')
  })

  test('changing the board dropdown swaps the lane options and resets the selected lane', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    await expect(page.locator('#f-lane option')).toHaveText(mockBoardsMulti[0].lanes)

    await page.locator('#f-board').selectOption('proja')

    await expect(page.locator('#f-lane option')).toHaveText(mockBoardsMulti[1].lanes)
    await expect(page.locator('#f-lane')).toHaveValue(mockBoardsMulti[1].lanes[0])
  })

  test('create form defaults the board dropdown to the currently selected app-level board', async ({ page }) => {
    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()

    await page.getByRole('button', { name: '+ New Task' }).click()
    await expect(page.locator('#f-board')).toHaveValue('proja')
    await expect(page.locator('#f-lane option')).toHaveText(mockBoardsMulti[1].lanes)
  })

  test('submitting the create form includes the selected board', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    await page.locator('#f-name').fill('new-test-task')
    await page.locator('#f-board').selectOption('proja')

    const postReq = page.waitForRequest(
      req => req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.locator('form.task-form').getByRole('button', { name: 'Create' }).click()
    const req = await postReq
    expect(JSON.parse(req.postData() ?? '{}').board).toBe('proja')
  })

  test('task page shows a Board row for a named board', async ({ page }) => {
    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    await page.locator('.card-title', { hasText: 'proja-task' }).click()
    await expect(page.locator('.task-page-overlay')).toBeVisible()
    const row = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(row.locator('td')).toHaveText('proja')
  })

  test('task page shows "Default" for a task on the default board', async ({ page }) => {
    await page.locator('.card-title', { hasText: 'task-alpha' }).click()
    await expect(page.locator('.task-page-overlay')).toBeVisible()
    const row = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(row.locator('td')).toHaveText('Default')
  })
})
