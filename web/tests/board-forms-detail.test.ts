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
    await expect(page.locator('.task-page')).toBeVisible()
    const row = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(row.locator('td')).toHaveText('proja')
  })

  test('task page shows a dash, not a default board name, for a task with no board', async ({ page }) => {
    await setupApiMocks(page, {
      boards: mockBoardsMulti,
      tasks: [...mockTasksMulti, { name: 'boardless-task', lane: '' }],
    })
    await page.goto('/tasks/boardless-task')
    await expect(page.locator('.task-page .task-name')).toHaveText('boardless-task')
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(boardRow.locator('td')).toHaveText('—')
    await expect(laneRow.locator('td')).toHaveText('—')
  })
})
