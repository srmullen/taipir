import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'

test.describe('with multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
  })

  test('loading with a valid ?board= param lands on that board', async ({ page }) => {
    await page.goto('/?board=proja')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('.board-switcher')).toHaveValue('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).not.toBeVisible()
  })

  test('loading with an unrecognized ?board= value falls back to default with no error banner', async ({ page }) => {
    await page.goto('/?board=nonexistent')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('.board-switcher')).toHaveValue('')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
    await expect(page.locator('.error-banner')).not.toBeVisible()
    // The stale param is scrubbed so the URL matches what's on screen.
    await expect(page).not.toHaveURL(/board=/)
  })

  test('switching boards via the switcher updates the URL without a page reload', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    await expect(page).toHaveURL(/[?&]board=proja/)

    await page.locator('.board-switcher').selectOption('')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
    await expect(page).not.toHaveURL(/board=/)
  })

  test('the view toggle is not reflected in the URL', async ({ page }) => {
    await page.goto('/?board=proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()

    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page).not.toHaveURL(/view=/)
    await expect(page).toHaveURL(/[?&]board=proja/)
  })

  test('changing the board via List view\'s filter updates the URL', async ({ page }) => {
    await page.goto('/')
    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()

    await page.locator('.board-filter').selectOption('proja')
    await expect(page).toHaveURL(/[?&]board=proja/)
  })
})
