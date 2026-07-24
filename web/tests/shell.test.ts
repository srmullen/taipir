import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
})

test('renders the app header with title', async ({ page }) => {
  await expect(page.locator('header')).toBeVisible()
  await expect(page.locator('.app-title')).toHaveText('taipir')
})

test('defaults to board view', async ({ page }) => {
  // The board view container should be present on initial load
  await expect(page.locator('.board-view')).toBeVisible()
})

test('toggles to list view and back to board view', async ({ page }) => {
  await page.getByRole('button', { name: 'List' }).click()
  await expect(page.locator('.list-view')).toBeVisible()
  await expect(page.locator('.board-view')).not.toBeVisible()

  await page.getByRole('button', { name: 'Board' }).click()
  await expect(page.locator('.board-view')).toBeVisible()
  await expect(page.locator('.list-view')).not.toBeVisible()
})

test('new task button opens TaskPage directly in create mode, no modal', async ({ page }) => {
  await page.getByRole('button', { name: '+ New Task' }).click()
  await expect(page.locator('.task-page-overlay')).toBeVisible()
  await expect(page.locator('.task-page .task-name-input')).toBeVisible()
  await expect(page.locator('.modal-overlay')).not.toBeVisible()
})

test('Escape closes the create-mode task page', async ({ page }) => {
  await page.getByRole('button', { name: '+ New Task' }).click()
  await expect(page.locator('.task-page-overlay')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('.task-page-overlay')).not.toBeVisible()
})

test('Escape closes the task page', async ({ page }) => {
  // Wait for board to finish loading and click a card
  await expect(page.locator('.board-view')).toBeVisible()
  // task-alpha is in the backlog column
  await page.locator('[data-lane="backlog"] .card-title').first().click()
  await expect(page.locator('.task-page-overlay')).toBeVisible()
  await page.keyboard.press('Escape')
  await expect(page.locator('.task-page-overlay')).not.toBeVisible()
})
