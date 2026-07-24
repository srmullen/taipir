import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks } from './fixtures/tasks'

test.describe('TaskPage — edit mode', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/?task=task-beta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
  })

  test('Edit button switches to edit mode in place, no navigation or modal', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await expect(page.locator('.task-page-overlay')).toBeVisible()
    await expect(page.locator('.modal-overlay')).not.toBeVisible()
    await expect(page).toHaveURL(/[?&]task=task-beta/)

    // Same row-based layout: Lane row now holds a <select> instead of text.
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(laneRow.locator('select')).toBeVisible()

    // Board stays read-only (plain text, not an input) even in edit mode.
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(boardRow.locator('input, select')).toHaveCount(0)
  })

  test('saving calls PATCH and returns to view mode showing the saved changes', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    const descInput = page.locator('.task-page .task-desc-input')
    await descInput.fill('Updated via edit mode')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').description).toBe('Updated via edit mode')

    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()
  })

  test('Cancel discards in-progress edits and returns to view mode unchanged', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await page.locator('.task-page .task-desc-input').fill('Should be discarded')

    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()
    await expect(page.locator('.task-page .task-desc')).toHaveText('In progress item')
  })

  test('Escape while editing reverts to view mode without closing the overlay', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await page.keyboard.press('Escape')

    await expect(page.locator('.task-page-overlay')).toBeVisible()
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()

    // A second Escape (now in view mode) closes the overlay per #50.
    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
  })

  test('Cmd/Ctrl+Enter saves from a metadata field regardless of focus', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    const assignedRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Assigned To' }) })
    await assignedRow.locator('input').fill('carol')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await assignedRow.locator('input').press('ControlOrMeta+Enter')
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').assigned_to).toBe('carol')
  })

  test('a failed save shows an inline error and preserves in-progress edits', async ({ page }) => {
    await page.route(/\/api\/tasks\/task-beta$/, route => {
      if (route.request().method() === 'PATCH') {
        return route.fulfill({ status: 500, contentType: 'application/json', body: JSON.stringify({ error: 'boom' }) })
      }
      return route.continue()
    })

    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await page.locator('.task-page .task-desc-input').fill('Should survive the failed save')
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()

    await expect(page.locator('.task-page .error-banner')).toBeVisible()
    await expect(page.locator('.task-page .task-desc-input')).toHaveValue('Should survive the failed save')
  })
})

test.describe('TaskPage — edit mode, lane validation', () => {
  test('lane is required — an already-blank lane blocks save client-side', async ({ page }) => {
    // The lane <select> only ever offers the board's configured lanes (same
    // as TaskForm's, unchanged), so a user can't pick a blank value out of
    // it — the field can only start blank, e.g. from already-malformed
    // data. Exercise that directly rather than via the select itself.
    const taskWithNoLane = { ...mockTasks[1], lane: '' }
    await setupApiMocks(page, { tasks: [taskWithNoLane] })
    await page.goto(`/?task=${taskWithNoLane.name}`)
    await expect(page.locator('.task-page .task-name')).toHaveText(taskWithNoLane.name)

    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    let patchSent = false
    page.on('request', req => {
      if (req.url().includes(`/api/tasks/${taskWithNoLane.name}`) && req.method() === 'PATCH') patchSent = true
    })
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    await expect(page.locator('.task-page .field-error')).toBeVisible()
    expect(patchSent).toBe(false)
  })
})

test.describe('TaskPage — edit mode replaces the modal-based edit flow', () => {
  test('the create-form modal is never used to edit an existing task', async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
    await page.locator('.card-title', { hasText: mockTasks[0].name }).click()
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await expect(page.locator('.modal-overlay')).not.toBeVisible()
    await expect(page.locator('form.task-form')).not.toBeVisible()
  })
})
