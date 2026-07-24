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

  // Create-mode board/lane behavior lives in task-page-create.test.ts.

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
