import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasksMulti } from './fixtures/tasks'
import type { Board } from '../src/lib/api/types'

// The default board hides "backlog"; "proja" has no hidden lanes at all, to
// verify hiding a lane on one board doesn't leak into another.
const boardsWithHiddenLane: Board[] = [
  {
    name: '',
    lanes: [
      { name: 'backlog', hidden: true },
      { name: 'todo', hidden: false },
      { name: 'in-progress', hidden: false },
      { name: 'review', hidden: false },
      { name: 'done', hidden: false },
      { name: 'cancelled', hidden: false },
    ],
    prefix: 'tasks',
  },
  {
    name: 'proja',
    lanes: [
      { name: 'triage', hidden: false },
      { name: 'shipped', hidden: false },
    ],
    prefix: 'PROJA',
  },
]

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page, { boards: boardsWithHiddenLane, tasks: mockTasksMulti })
})

test('a lane marked hidden does not render as a board column', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('.board-view')).toBeVisible()
  await expect(page.locator('[data-lane="todo"]')).toBeVisible()
  await expect(page.locator('[data-lane="backlog"]')).not.toBeVisible()
})

test('other visible lanes on the same board still render as columns', async ({ page }) => {
  await page.goto('/')
  for (const lane of ['todo', 'in-progress', 'review', 'done', 'cancelled']) {
    await expect(page.locator(`[data-lane="${lane}"]`)).toBeVisible()
  }
})

test('no error banner is shown when a board has a hidden lane', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('[data-lane="todo"]')).toBeVisible()
  await expect(page.locator('.error-banner')).not.toBeVisible()
})

test('marking a lane hidden on one board has no effect on another board\'s columns', async ({ page }) => {
  await page.goto('/')
  await expect(page.locator('[data-lane="todo"]')).toBeVisible()

  await page.locator('.board-switcher').selectOption('proja')

  // proja has no hidden lanes, so both of its lanes render...
  await expect(page.locator('[data-lane="triage"]')).toBeVisible()
  await expect(page.locator('[data-lane="shipped"]')).toBeVisible()
  // ...and none of the default board's columns (hidden or not) leak in.
  await expect(page.locator('[data-lane="backlog"]')).not.toBeVisible()
  await expect(page.locator('[data-lane="todo"]')).not.toBeVisible()
})
