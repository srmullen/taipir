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

    await expect(page.locator('.task-page-overlay')).toBeVisible()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
    await expect(page.locator('.task-page .task-desc')).toHaveText('In progress item')
    await expect(page.locator('.task-page .meta-table')).toContainText('bob')
    await expect(page).toHaveURL(/[?&]task=task-beta/)
  })

  test('body renders as formatted Markdown', async ({ page }) => {
    await page.goto('/?task=task-delta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-delta')
    await expect(page.locator('.task-page .markdown-body h1')).toHaveText('Task Delta')
  })

  test('loading a URL with ?task= already present deep-links directly into view mode', async ({ page }) => {
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page-overlay')).toBeVisible()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
  })

  test('closing clears ?task= from the URL', async ({ page }) => {
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page-overlay')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await expect(page).not.toHaveURL(/task=/)
  })

  test('clicking outside the overlay closes it and clears ?task=', async ({ page }) => {
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page-overlay')).toBeVisible()
    await page.locator('.task-page-overlay').click({ position: { x: 5, y: 5 } })
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await expect(page).not.toHaveURL(/task=/)
  })

  test('parent, depends-on, and related render as rows with clickable links', async ({ page }) => {
    await page.goto('/?task=task-delta')
    const parentRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Parent' }) })
    await expect(parentRow.getByRole('button', { name: 'task-alpha' })).toBeVisible()

    const dependsRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Depends On' }) })
    await expect(dependsRow.getByRole('button', { name: 'task-beta' })).toBeVisible()

    const relatedRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Related' }) })
    await expect(relatedRow.getByRole('button', { name: 'task-gamma' })).toBeVisible()
  })

  test('clicking a linked task name navigates to that task and updates the URL', async ({ page }) => {
    await page.goto('/?task=task-delta')
    const parentRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Parent' }) })
    await parentRow.getByRole('button', { name: 'task-alpha' }).click()

    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await expect(page).toHaveURL(/[?&]task=task-alpha/)
  })

  test('browser back/forward steps through opened tasks, coexisting with ?board=', async ({ page }) => {
    await page.goto('/?board=')
    await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')

    await page.goBack()
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()

    await page.goForward()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
  })

  test('delete shows an inline confirm/cancel step before deleting', async ({ page }) => {
    await page.goto('/?task=task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Delete' }).click()
    await expect(page.locator('.task-page .confirm-msg')).toBeVisible()
    await expect(page.locator('.task-page .confirm-msg')).toContainText('Are you sure')

    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.task-page .confirm-msg')).not.toBeVisible()
  })

  test('confirming delete sends a DELETE request and closes the overlay', async ({ page }) => {
    await page.goto('/?task=task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Delete' }).click()

    const deleteReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-alpha') && req.method() === 'DELETE',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Confirm' }).click()
    await deleteReq
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
  })
})
