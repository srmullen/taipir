import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoards, mockTasks } from './fixtures/tasks'

// Every lane is a Lane file whose body is its workflow (ADR-0028), so every
// column offers the affordance. "todo" has a written workflow; the other
// lanes mock an empty Lane file (200 with empty content).
const laneWorkflows = {
  main: { todo: '# Todo\n\nPick up and start work.' },
}

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page, { boards: mockBoards, tasks: mockTasks, laneWorkflows })
})

test('every lane column shows a Workflow affordance', async ({ page }) => {
  await page.goto('/b/main')
  await expect(page.locator('[data-lane="todo"]')).toBeVisible()
  await expect(page.locator('.board [data-lane] .workflow-link')).toHaveCount(mockBoards[0].lanes.length)
})

test('selecting the affordance fetches the lane\'s workflow for its board and renders it as formatted markdown', async ({ page }) => {
  await page.goto('/b/main')
  const workflowReq = page.waitForRequest(req => req.url().includes('/api/lanes/todo/workflow'))
  await page.locator('[data-lane="todo"] .workflow-link').click()
  expect(new URL((await workflowReq).url()).searchParams.get('board')).toBe('main')

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('h1')).toHaveText('Todo')
  await expect(dialog.locator('p')).toHaveText('Pick up and start work.')
})

test('the workflow modal has no editing UI', async ({ page }) => {
  await page.goto('/b/main')
  await page.locator('[data-lane="todo"] .workflow-link').click()

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('textarea')).toHaveCount(0)
  await expect(dialog.locator('input')).toHaveCount(0)
  await expect(dialog.getByRole('button', { name: /save/i })).toHaveCount(0)
})

test('the close button dismisses the modal', async ({ page }) => {
  await page.goto('/b/main')
  await page.locator('[data-lane="todo"] .workflow-link').click()
  await expect(page.locator('[role="dialog"]')).toBeVisible()

  await page.locator('[role="dialog"] button[aria-label="Close"]').click()
  await expect(page.locator('[role="dialog"]')).toHaveCount(0)
})

test('Escape dismisses the modal', async ({ page }) => {
  await page.goto('/b/main')
  await page.locator('[data-lane="todo"] .workflow-link').click()
  await expect(page.locator('[role="dialog"]')).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(page.locator('[role="dialog"]')).toHaveCount(0)
})

test('a lane with an empty Lane file says so instead of showing a blank modal or an error', async ({ page }) => {
  await page.goto('/b/main')
  await page.locator('[data-lane="backlog"] .workflow-link').click()

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.getByTestId('workflow-empty')).toBeVisible()
  await expect(dialog.locator('.error-banner')).toHaveCount(0)
})

test('a lane whose Lane file has gone missing shows an error, not a blank modal', async ({ page }) => {
  // The Lane file was deleted after the board loaded: the column is still on
  // screen but the workflow endpoint now answers 404.
  await page.route(/\/api\/lanes\/review\/workflow/, route =>
    route.fulfill({ status: 404, contentType: 'application/json', body: JSON.stringify({ error: 'no lane "review" on board "main"' }) }),
  )
  await page.goto('/b/main')
  await page.locator('[data-lane="review"] .workflow-link').click()

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('.error-banner')).toBeVisible()
})
