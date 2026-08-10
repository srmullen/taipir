import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks } from './fixtures/tasks'
import type { Board } from '../src/lib/api/types'

// mockTasks tags: task-alpha=infra, task-beta=feature, task-gamma=''

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  await expect(page.locator('.board-view')).toBeVisible()
  await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
})

test('board view has a filter bar with priority, status, assigned, and tags controls', async ({ page }) => {
  const bar = page.locator('.board-view .filter-bar')
  await expect(bar.locator('select[aria-label="Filter by priority"]')).toBeVisible()
  await expect(bar.locator('input[placeholder="Status…"]')).toBeVisible()
  await expect(bar.locator('.user-picker .picker-trigger', { hasText: 'Assigned…' })).toBeVisible()
  await expect(bar.locator('.tag-input')).toBeVisible()
})

test('no lane filter is present in the board filter bar', async ({ page }) => {
  const bar = page.locator('.board-view .filter-bar')
  await expect(bar.locator('select[aria-label="Filter by lane"]')).toHaveCount(0)
})

test('priority filter narrows board cards', async ({ page }) => {
  await page.locator('.board-view .filter-bar select[aria-label="Filter by priority"]').selectOption('high')
  await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).toBeVisible()
  await expect(page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' })).not.toBeVisible()
})

test('status filter narrows board cards', async ({ page }) => {
  const statusInput = page.locator('.board-view .filter-bar input[placeholder="Status…"]')
  await statusInput.fill('complete')
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.locator('[data-lane="done"] .card-title', { hasText: 'task-gamma' })).toBeVisible()
  await expect(page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' })).not.toBeVisible()
})

test('assigned filter narrows board cards', async ({ page }) => {
  const assignedFilter = page.locator('.board-view .filter-bar .user-picker')
  await assignedFilter.locator('.picker-trigger').click()
  await assignedFilter.locator('.user-option', { hasText: 'bob' }).click()
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).toBeVisible()
  await expect(page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' })).not.toBeVisible()
})

test('tag filter OR-matches across multiple selected tags', async ({ page }) => {
  const tagFilter = page.locator('.board-view .filter-bar .tag-input')
  const tagInput = tagFilter.locator('.picker-input')
  await tagInput.fill('infra')
  await tagFilter.getByText('infra', { exact: true }).click()
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' })).toBeVisible()
  await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).not.toBeVisible()

  await tagInput.fill('feature')
  await tagFilter.getByText('feature', { exact: true }).click()
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' })).toBeVisible()
  await expect(page.locator('[data-lane="in-progress"] .card-title', { hasText: 'task-beta' })).toBeVisible()
  await expect(page.locator('[data-lane="done"] .card-title', { hasText: 'task-gamma' })).not.toBeVisible()
})

test('tag filter suggests candidates derived from all loaded tasks', async ({ page }) => {
  const tagInput = page.locator('.board-view .filter-bar .tag-input .picker-input')
  await tagInput.fill('fea')
  await expect(page.locator('.board-view .filter-bar .tag-input').getByText('feature', { exact: true })).toBeVisible()
})

test('task cards display tags as badges', async ({ page }) => {
  const card = page.locator('[data-lane="backlog"] [role="listitem"]', { has: page.locator('.card-title', { hasText: 'task-alpha' }) })
  await expect(card.locator('.card-badges').getByText('infra', { exact: true })).toBeVisible()
})

test('a task with no tags shows no tag badge', async ({ page }) => {
  const card = page.locator('[data-lane="done"] [role="listitem"]', { has: page.locator('.card-title', { hasText: 'task-gamma' }) })
  await expect(card.locator('.card-badges')).not.toContainText(mockTasks[0].tags ?? 'infra')
})

test('hidden-lane counts stay correct while a filter is active', async ({ page }) => {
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
  ]
  await setupApiMocks(page, { boards: boardsWithHiddenLane })
  await page.goto('/')
  await expect(page.locator('[data-lane="todo"]')).toBeVisible()
  // task-alpha (backlog, low priority) is the only hidden-lane task, so the
  // count starts at 1...
  await expect(page.getByRole('button', { name: 'backlog (1)' })).toBeVisible()

  // ...and disappears once a priority filter excludes it.
  await page.locator('.board-view .filter-bar select[aria-label="Filter by priority"]').selectOption('high')
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.getByRole('button', { name: /backlog/ })).not.toBeVisible()
})
