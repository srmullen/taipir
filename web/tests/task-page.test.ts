import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasksWithLinks } from './fixtures/tasks'

test.describe('TaskPage — view mode', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { tasks: mockTasksWithLinks })
  })

  test('opening a task shows its name, description, and metadata as a property list', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('[data-lane="in-progress"]')).toBeVisible()
    await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()

    await expect(page.locator('.task-page')).toBeVisible()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
    await expect(page.locator('.task-page .task-desc')).toHaveText('In progress item')
    await expect(page.locator('.task-page .meta-table')).toContainText('bob')
    await expect(page).toHaveURL(/\/tasks\/task-beta$/)
  })

  test('body renders as formatted Markdown', async ({ page }) => {
    await page.goto('/tasks/task-delta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-delta')
    await expect(page.locator('.task-page .markdown-body h1')).toHaveText('Task Delta')
  })

  test('loading /tasks/:name directly deep-links into view mode', async ({ page }) => {
    await page.goto('/tasks/task-alpha')
    await expect(page.locator('.task-page')).toBeVisible()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
  })

  test('Escape navigates back to the page the task was opened from', async ({ page }) => {
    await page.goto('/')
    await page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' }).click()
    await expect(page.locator('.task-page')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page')).not.toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('the Back link navigates back to the page the task was opened from', async ({ page }) => {
    await page.goto('/')
    await page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' }).click()
    await expect(page.locator('.task-page')).toBeVisible()
    await page.getByRole('button', { name: '← Back' }).click()
    await expect(page.locator('.task-page')).not.toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('Escape falls back to the board view when there is no prior in-app history (a direct link)', async ({ page }) => {
    await page.goto('/tasks/task-alpha')
    await expect(page.locator('.task-page')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('parent, depends-on, and related render as rows with clickable links', async ({ page }) => {
    await page.goto('/tasks/task-delta')
    const parentRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Parent' }) })
    await expect(parentRow.getByRole('button', { name: 'task-alpha' })).toBeVisible()

    const dependsRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Depends On' }) })
    await expect(dependsRow.getByRole('button', { name: 'task-beta' })).toBeVisible()

    const relatedRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Related' }) })
    await expect(relatedRow.getByRole('button', { name: 'task-gamma' })).toBeVisible()
  })

  test('clicking a linked task name navigates to that task and updates the URL', async ({ page }) => {
    await page.goto('/tasks/task-delta')
    const parentRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Parent' }) })
    await parentRow.getByRole('button', { name: 'task-alpha' }).click()

    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await expect(page).toHaveURL(/\/tasks\/task-alpha$/)
  })

  test('browser back/forward steps through opened tasks, coexisting with the board route', async ({ page }) => {
    await page.goto('/')
    await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')

    await page.goBack()
    await expect(page.locator('.task-page')).not.toBeVisible()

    await page.goForward()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
  })

  test('delete shows an inline confirm/cancel step before deleting', async ({ page }) => {
    await page.goto('/tasks/task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Delete' }).click()
    await expect(page.locator('.task-page .confirm-msg')).toBeVisible()
    await expect(page.locator('.task-page .confirm-msg')).toContainText('Are you sure')

    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.task-page .confirm-msg')).not.toBeVisible()
  })

  test('confirming delete sends a DELETE request and navigates away from the task page', async ({ page }) => {
    await page.goto('/tasks/task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Delete' }).click()

    const deleteReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-alpha') && req.method() === 'DELETE',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Confirm' }).click()
    await deleteReq
    await expect(page.locator('.task-page')).not.toBeVisible()
  })
})
