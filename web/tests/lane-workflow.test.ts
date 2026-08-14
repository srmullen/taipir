import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasksMulti } from './fixtures/tasks'
import type { Board } from '../src/lib/api/types'

// "todo" carries a workflow doc; every other lane doesn't — verifies the
// affordance is per-lane, not board-wide. "review" is flagged has_workflow
// but deliberately has no laneWorkflows entry below, to exercise a 404 (the
// flag and the file going out of sync, e.g. the file was deleted).
const boardsWithWorkflow: Board[] = [
  {
    name: '',
    lanes: [
      { name: 'backlog', hidden: false, has_workflow: false },
      { name: 'todo', hidden: false, has_workflow: true },
      { name: 'in-progress', hidden: false, has_workflow: false },
      { name: 'review', hidden: false, has_workflow: true },
      { name: 'done', hidden: false, has_workflow: false },
      { name: 'cancelled', hidden: false, has_workflow: false },
    ],
    prefix: 'tasks',
  },
]

const laneWorkflows = {
  '': { todo: '# Todo\n\nPick up and start work.' },
}

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page, { boards: boardsWithWorkflow, tasks: mockTasksMulti, laneWorkflows })
})

test('a lane with has_workflow shows a Workflow affordance; a lane without shows nothing', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('[data-lane="todo"] .workflow-link')).toBeVisible()
  await expect(page.locator('[data-lane="backlog"] .workflow-link')).toHaveCount(0)
})

test('selecting the affordance fetches and renders the workflow content as formatted markdown', async ({ page }) => {
  await page.goto('/')
  await page.locator('[data-lane="todo"] .workflow-link').click()

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('h1')).toHaveText('Todo')
  await expect(dialog.locator('p')).toHaveText('Pick up and start work.')
})

test('the workflow modal has no editing UI', async ({ page }) => {
  await page.goto('/')
  await page.locator('[data-lane="todo"] .workflow-link').click()

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('textarea')).toHaveCount(0)
  await expect(dialog.locator('input')).toHaveCount(0)
  await expect(dialog.getByRole('button', { name: /save/i })).toHaveCount(0)
})

test('the close button dismisses the modal', async ({ page }) => {
  await page.goto('/')
  await page.locator('[data-lane="todo"] .workflow-link').click()
  await expect(page.locator('[role="dialog"]')).toBeVisible()

  await page.locator('[role="dialog"] button[aria-label="Close"]').click()
  await expect(page.locator('[role="dialog"]')).toHaveCount(0)
})

test('Escape dismisses the modal', async ({ page }) => {
  await page.goto('/')
  await page.locator('[data-lane="todo"] .workflow-link').click()
  await expect(page.locator('[role="dialog"]')).toBeVisible()

  await page.keyboard.press('Escape')
  await expect(page.locator('[role="dialog"]')).toHaveCount(0)
})

test('a lane whose workflow file is missing shows an error, not a blank modal', async ({ page }) => {
  await page.goto('/')
  await page.locator('[data-lane="review"] .workflow-link').click()

  const dialog = page.locator('[role="dialog"]')
  await expect(dialog).toBeVisible()
  await expect(dialog.locator('.error-banner')).toBeVisible()
})
