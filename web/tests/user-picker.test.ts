import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

function fieldRow(page: import('@playwright/test').Page, label: string) {
  return page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: label }) })
}

test.describe('TaskPage — Assigned To picker', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
  })

  test('the Assigned To row is a button, not a free-text input', async ({ page }) => {
    const row = fieldRow(page, 'Assigned To')
    await expect(row.locator('input')).toHaveCount(0)
    await expect(row.locator('.picker-trigger')).toBeVisible()
  })

  test('opening the picker shows candidates grouped into Humans and Agents', async ({ page }) => {
    const row = fieldRow(page, 'Assigned To')
    await row.locator('.picker-trigger').click()
    const menu = row.locator('.user-menu')
    await expect(menu.getByText('Humans', { exact: true })).toBeVisible()
    await expect(menu.getByText('Agents', { exact: true })).toBeVisible()
    await expect(menu.locator('.user-option', { hasText: 'alice' })).toBeVisible()
    await expect(menu.locator('.user-option', { hasText: 'bob' })).toBeVisible()
    await expect(menu.locator('.user-option', { hasText: 'agent-1' })).toBeVisible()
  })

  test('selecting a user sets the trigger label and closes the menu', async ({ page }) => {
    const row = fieldRow(page, 'Assigned To')
    await row.locator('.picker-trigger').click()
    await row.locator('.user-option', { hasText: 'alice' }).click()

    await expect(row.locator('.picker-trigger')).toHaveText(/alice/)
    await expect(row.locator('.user-menu')).toHaveCount(0)
  })

  test('selecting "Unassigned" clears the value', async ({ page }) => {
    const row = fieldRow(page, 'Assigned To')
    await row.locator('.picker-trigger').click()
    await row.locator('.user-option', { hasText: 'alice' }).click()
    await expect(row.locator('.picker-trigger')).toHaveText(/alice/)

    await row.locator('.picker-trigger').click()
    await row.locator('.clear-option').click()
    await expect(row.locator('.trigger-label')).toHaveText('Unassigned')
  })

  test('saving a selected assignment sends assigned_to on the patch payload', async ({ page }) => {
    const row = fieldRow(page, 'Assigned To')
    await row.locator('.picker-trigger').click()
    await row.locator('.user-option', { hasText: 'bob' }).click()

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-alpha') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').assigned_to).toBe('bob')
  })

  test('an existing assignment pre-populates the trigger label', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await page.goto('/?task=task-beta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const row = fieldRow(page, 'Assigned To')
    await expect(row.locator('.picker-trigger')).toHaveText(/bob/)
  })
})

test.describe('BoardView — Assigned filter picker', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
  })

  test('selecting a user filters the board to only their tasks', async ({ page }) => {
    const filter = page.locator('.board-view .filter-bar .user-picker')
    await filter.locator('.picker-trigger').click()
    await filter.locator('.user-option', { hasText: 'bob' }).click()

    await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.url().includes('assigned=bob'))
    await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).toBeVisible()
    await expect(page.locator('[data-lane="done"] .card-title', { hasText: 'task-gamma' })).not.toBeVisible()
  })

  test('clearing the filter removes the assigned constraint', async ({ page }) => {
    const filter = page.locator('.board-view .filter-bar .user-picker')
    await filter.locator('.picker-trigger').click()
    await filter.locator('.user-option', { hasText: 'bob' }).click()
    await expect(filter.locator('.picker-trigger')).toHaveText(/bob/)
    await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.url().includes('assigned=bob'))

    await filter.locator('.picker-trigger').click()
    await filter.locator('.clear-option').click()
    await page.waitForResponse(res => res.url().includes('/api/tasks?') && !res.url().includes('assigned='))
    await expect(filter.locator('.trigger-label')).toHaveText('Assigned…')
    await expect(page.locator('[data-lane="done"] .card-title', { hasText: 'task-gamma' })).toBeVisible()
  })
})

test.describe('ListView — Assigned filter picker', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page.locator('.list-view table tbody tr td:first-child').first()).toBeVisible()
  })

  test('selecting a user filters the list to only their tasks', async ({ page }) => {
    const filter = page.locator('.filter-bar .user-picker')
    await filter.locator('.picker-trigger').click()
    await filter.locator('.user-option', { hasText: 'alice' }).click()

    await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.url().includes('assigned=alice'))
    await expect(page.locator('tbody').getByText('task-gamma')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-beta')).not.toBeVisible()
  })
})
