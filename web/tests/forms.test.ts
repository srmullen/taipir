import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.describe('TaskDetail', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    // Wait for board to load, then click task-beta card
    await expect(page.locator('[data-lane="in-progress"]')).toBeVisible()
    await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()
    await expect(page.locator('.detail-panel')).toBeVisible()
  })

  test('shows task name and description', async ({ page }) => {
    await expect(page.locator('.detail-panel .task-name')).toHaveText('task-beta')
    await expect(page.locator('.detail-panel .task-desc')).toHaveText('In progress item')
  })

  test('shows assignee in the metadata table', async ({ page }) => {
    // Assigned To appears in the meta-table
    await expect(page.locator('.detail-panel .meta-table')).toContainText('bob')
  })

  test('edit button opens pre-filled form', async ({ page }) => {
    await page.locator('.detail-panel').getByRole('button', { name: 'Edit' }).click()
    await expect(page.locator('form.task-form')).toBeVisible()
    // Name field is readonly in edit mode, but should show task-beta
    await expect(page.locator('#f-name')).toHaveValue('task-beta')
  })

  test('saving the edit form sends a PATCH request', async ({ page }) => {
    await page.locator('.detail-panel').getByRole('button', { name: 'Edit' }).click()
    await page.locator('#f-desc').fill('Updated description')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await page.locator('form.task-form').getByRole('button', { name: 'Save' }).click()
    await patchReq
  })

  test('delete button shows confirmation message', async ({ page }) => {
    await page.locator('.detail-panel').getByRole('button', { name: 'Delete' }).click()
    await expect(page.locator('.confirm-msg')).toBeVisible()
    await expect(page.locator('.confirm-msg')).toContainText('Are you sure')
  })

  test('confirming delete sends DELETE request', async ({ page }) => {
    await page.locator('.detail-panel').getByRole('button', { name: 'Delete' }).click()
    const deleteReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'DELETE',
    )
    await page.locator('.detail-panel').getByRole('button', { name: 'Confirm' }).click()
    await deleteReq
  })
})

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
