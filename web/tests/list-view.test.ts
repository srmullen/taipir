import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks } from './fixtures/tasks'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  // Switch to list view
  await page.getByRole('button', { name: 'List' }).click()
  await expect(page.locator('.list-view')).toBeVisible()
  // Wait for the loading spinner to go away
  await expect(page.locator('.list-view table tbody tr td:first-child').first()).toBeVisible()
})

test('renders all mock tasks in the table', async ({ page }) => {
  for (const task of mockTasks) {
    await expect(page.locator('tbody').getByText(task.name)).toBeVisible()
  }
})

test('lane filter shows only matching tasks', async ({ page }) => {
  // Select 'in-progress' from the lane dropdown
  await page.locator('.filter-bar select').first().selectOption('in-progress')
  // task-beta is in-progress; wait for updated results
  await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()
  await expect(page.locator('tbody').getByText('task-gamma')).not.toBeVisible()
})

test('assigned-to filter narrows results', async ({ page }) => {
  const assignedFilter = page.locator('.filter-bar .user-picker')
  await assignedFilter.locator('.picker-trigger').click()
  await assignedFilter.locator('.user-option', { hasText: 'bob' }).click()
  // Wait for the re-fetch to complete
  await page.waitForResponse(res => res.url().includes('/api/tasks') && res.request().method() === 'GET')
  await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()

  await assignedFilter.locator('.picker-trigger').click()
  await assignedFilter.locator('.clear-option').click()
  await page.waitForResponse(res => res.url().includes('/api/tasks') && res.request().method() === 'GET')
  await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
})

test('clicking a task row opens the task page', async ({ page }) => {
  await page.locator('tbody').getByText('task-alpha').click()
  await expect(page.locator('.task-page-overlay')).toBeVisible()
  await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
})

test('task page closes on Escape', async ({ page }) => {
  await page.locator('tbody').getByText('task-alpha').click()
  await expect(page.locator('.task-page-overlay')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('.task-page-overlay')).not.toBeVisible()
})
