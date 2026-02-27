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
  const assignedInput = page.locator('input[placeholder="Assigned…"]')
  await assignedInput.fill('bob')
  // Wait for debounced re-fetch to complete
  await page.waitForResponse(res => res.url().includes('/api/tasks') && res.request().method() === 'GET')
  await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()

  await assignedInput.clear()
  await page.waitForResponse(res => res.url().includes('/api/tasks') && res.request().method() === 'GET')
  await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
})

test('clicking a task row opens the detail panel', async ({ page }) => {
  await page.locator('tbody').getByText('task-alpha').click()
  await expect(page.locator('.panel-backdrop')).toBeVisible()
  await expect(page.locator('.detail-panel .task-name')).toHaveText('task-alpha')
})

test('detail panel closes on Escape', async ({ page }) => {
  await page.locator('tbody').getByText('task-alpha').click()
  await expect(page.locator('.panel-backdrop')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('.panel-backdrop')).not.toBeVisible()
})
