import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.describe('TaskForm — create mode', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await page.getByRole('button', { name: '+ New Task' }).click()
    await expect(page.locator('form.task-form')).toBeVisible()
  })

  test('shows the New Task modal title', async ({ page }) => {
    await expect(page.locator('.modal-title')).toHaveText('New Task')
  })

  test('empty name shows inline validation error', async ({ page }) => {
    // Leave name blank and click Create
    await page.locator('form.task-form').getByRole('button', { name: 'Create' }).click()
    // TaskForm shows a custom .field-error span (not native HTML required)
    await expect(page.locator('.field-error')).toBeVisible()
    await expect(page.locator('.field-error')).toHaveText('Name is required.')
  })

  test('filling required fields and submitting sends POST', async ({ page }) => {
    await page.locator('#f-name').fill('new-test-task')
    await page.locator('#f-desc').fill('Created by Playwright')

    const postReq = page.waitForRequest(
      req => req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.locator('form.task-form').getByRole('button', { name: 'Create' }).click()
    await postReq
  })

  test('cancel button closes the modal without submitting', async ({ page }) => {
    await page.locator('form.task-form').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.modal-overlay')).not.toBeVisible()
  })
})
