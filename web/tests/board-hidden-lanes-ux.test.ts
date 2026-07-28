import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasksMulti } from './fixtures/tasks'
import type { Board } from '../src/lib/api/types'

// The default board hides "backlog" (which has one task, task-alpha);
// "proja" has no hidden lanes at all, to verify hidden-lane affordances
// don't leak across boards.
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

// Two hidden lanes on a single board: "backlog" has a task, "cancelled" has
// none, to verify only lanes with tasks get a count.
const boardsWithTwoHiddenLanes: Board[] = [
  {
    name: '',
    lanes: [
      { name: 'backlog', hidden: true },
      { name: 'todo', hidden: false },
      { name: 'in-progress', hidden: false },
      { name: 'review', hidden: false },
      { name: 'done', hidden: false },
      { name: 'cancelled', hidden: true },
    ],
    prefix: 'tasks',
  },
]

test.describe('discoverability affordance', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: boardsWithHiddenLane, tasks: mockTasksMulti })
  })

  test('shows a count for a hidden lane that has tasks', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('[data-lane="todo"]')).toBeVisible()
    await expect(page.locator('.hidden-lanes')).toContainText('backlog (1)')
  })

  test('counts are scoped to the board being viewed', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('.hidden-lanes')).toContainText('backlog (1)')

    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()
    // proja has no hidden lanes at all, so the affordance doesn't render.
    await expect(page.locator('.hidden-lanes')).not.toBeVisible()
  })

  test('clicking a hidden-lane count opens the list view pre-filtered to that board and lane', async ({ page }) => {
    await page.goto('/')
    await page.locator('.hidden-lane-link', { hasText: 'backlog' }).click()

    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page.locator('.board-filter')).toHaveValue('')
    await expect(page.locator('.lane-filter')).toHaveValue('backlog')
    await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-beta')).not.toBeVisible()
  })

  test('navigating to List view normally (not via a hidden-lane count) is not scoped to a lane', async ({ page }) => {
    await page.goto('/')
    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()
    await expect(page.locator('.lane-filter')).toHaveValue('')
  })
})

test.describe('hidden lane with zero tasks', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: boardsWithTwoHiddenLanes, tasks: mockTasksMulti })
  })

  test('shows nothing for a hidden lane with zero tasks', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('.hidden-lanes')).toContainText('backlog (1)')
    await expect(page.locator('.hidden-lanes')).not.toContainText('cancelled')
  })
})

test.describe('task detail page and list view lane selectors', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: boardsWithHiddenLane, tasks: mockTasksMulti })
  })

  test('the task detail lane selector lists hidden lanes as options', async ({ page }) => {
    await page.goto('/?task=task-beta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    const options = await laneRow.locator('select option').allTextContents()
    expect(options).toContain('backlog')
  })

  test('the list view lane filter lists hidden lanes and filtering to one shows just its tasks', async ({ page }) => {
    await page.goto('/')
    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view')).toBeVisible()

    const laneSelect = page.locator('.lane-filter')
    const options = await laneSelect.locator('option').allTextContents()
    expect(options).toContain('backlog')

    await laneSelect.selectOption('backlog')
    await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-beta')).not.toBeVisible()
  })
})

test.describe('moving tasks into and out of hidden lanes via the task detail page', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: boardsWithHiddenLane, tasks: mockTasksMulti })
  })

  test('moving a task into a hidden lane removes it from the board', async ({ page }) => {
    await page.goto('/')
    await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).toBeVisible()

    await page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' }).click()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await laneRow.locator('select').selectOption('backlog')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    await patchReq
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()

    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await page.getByRole('button', { name: 'Board' }).click()

    await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).not.toBeVisible()
    await expect(page.locator('.error-banner')).not.toBeVisible()
    await expect(page.locator('.hidden-lanes')).toContainText('backlog (2)')
  })

  test('moving a task out of a hidden lane back to a visible lane returns it to the board', async ({ page }) => {
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await laneRow.locator('select').selectOption('todo')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-alpha') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    await patchReq
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()

    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await page.getByRole('button', { name: 'Board' }).click()

    await expect(page.locator('[data-lane="todo"] .card-title', { hasText: 'task-alpha' })).toBeVisible()
    await expect(page.locator('.error-banner')).not.toBeVisible()
    // backlog now has zero tasks, so the affordance disappears entirely.
    await expect(page.locator('.hidden-lanes')).not.toBeVisible()
  })
})
