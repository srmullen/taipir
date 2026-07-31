import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

// mockTasks tags: task-alpha=infra, task-beta=feature, task-gamma=''

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page)
  await page.goto('/')
  await page.getByRole('button', { name: 'List' }).click()
  await expect(page.locator('.list-view')).toBeVisible()
  await expect(page.locator('.list-view table tbody tr td:first-child').first()).toBeVisible()
})

test('the filter bar includes a tag filter built on TagInput', async ({ page }) => {
  await expect(page.locator('.list-view .filter-bar .tag-input')).toBeVisible()
})

test('tag filter suggests candidates derived from all currently-loaded tasks', async ({ page }) => {
  const tagInput = page.locator('.list-view .filter-bar .tag-input .picker-input')
  await tagInput.fill('fea')
  await expect(page.locator('.list-view .filter-bar .tag-input').getByText('feature', { exact: true })).toBeVisible()
})

test('selecting multiple tags OR-matches: shows tasks with any of the selected tags', async ({ page }) => {
  const tagFilter = page.locator('.list-view .filter-bar .tag-input')
  const tagInput = tagFilter.locator('.picker-input')

  await tagInput.fill('infra')
  await tagFilter.getByText('infra', { exact: true }).click()
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-beta')).not.toBeVisible()

  await tagInput.fill('feature')
  await tagFilter.getByText('feature', { exact: true }).click()
  await page.waitForResponse(res => res.url().includes('/api/tasks?') && res.request().method() === 'GET')
  await expect(page.locator('tbody').getByText('task-alpha')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-gamma')).not.toBeVisible()
})

test('the table has a Tags column rendering each task\'s tags as badges', async ({ page }) => {
  await expect(page.locator('.list-view th', { hasText: 'Tags' })).toBeVisible()
  const row = page.locator('tbody tr', { has: page.locator('.name-cell', { hasText: 'task-alpha' }) })
  await expect(row.locator('.badge', { hasText: 'infra' })).toBeVisible()
})

test('a task with no tags renders an empty Tags cell, no badge', async ({ page }) => {
  const row = page.locator('tbody tr', { has: page.locator('.name-cell', { hasText: 'task-gamma' }) })
  await expect(row.locator('.badge')).toHaveCount(0)
})

test('existing lane and priority filters still narrow results with the tag filter present', async ({ page }) => {
  await page.locator('.filter-bar select.lane-filter').selectOption('in-progress')
  await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
  await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()
})
