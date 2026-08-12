import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

// Covers the refresh-survives-state user stories from ADR-0024 that aren't
// already exercised by url-board-sync.test.ts (view/board/list-route
// persistence) or task-page*.test.ts (task detail persistence): List's
// filters/sort, Users' view/edit/create routes, and not-found handling for
// a bad task/user/board URL.

test.describe('List filters and sort survive a refresh', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
  })

  test('the lane filter survives a refresh', async ({ page }) => {
    await page.goto('/list')
    await page.locator('.lane-filter').selectOption('in-progress')
    await expect(page).toHaveURL(/[?&]lane=in-progress/)
    await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()

    await page.reload()
    await expect(page.locator('.lane-filter')).toHaveValue('in-progress')
    await expect(page.locator('tbody').getByText('task-beta')).toBeVisible()
    await expect(page.locator('tbody').getByText('task-alpha')).not.toBeVisible()
  })

  test('sorting survives a refresh', async ({ page }) => {
    await page.goto('/list')
    await page.getByRole('columnheader', { name: 'Name' }).click()
    await expect(page).toHaveURL(/[?&]sort=name/)

    await page.reload()
    await expect(page).toHaveURL(/[?&]sort=name/)
    await expect(page.getByRole('columnheader', { name: 'Name' })).toHaveClass(/sorted/)
  })

  test('a filter/sort change replaces history instead of pushing a new entry', async ({ page }) => {
    await page.goto('/list')
    await page.locator('.lane-filter').selectOption('in-progress')
    await expect(page).toHaveURL(/[?&]lane=in-progress/)

    await page.locator('.lane-filter').selectOption('done')
    await expect(page).toHaveURL(/[?&]lane=done/)

    // Only one history entry was added by entering /list itself — both
    // filter tweaks replaced it in place, so one Back leaves /list entirely.
    await page.goBack()
    await expect(page).not.toHaveURL(/\/list/)
  })
})

test.describe('Task routes survive a refresh', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
  })

  // /tasks/:name's own refresh-persistence is covered by task-page.test.ts's
  // "loading /tasks/:name directly deep-links into view mode" — a full-page
  // route's direct load and its post-refresh load are the same code path.
  test('the create-task form survives a refresh', async ({ page }) => {
    await page.goto('/tasks/new')
    await expect(page.locator('.task-page .task-name-input')).toBeVisible()
    await page.reload()
    await expect(page.locator('.task-page .task-name-input')).toBeVisible()
  })
})

test.describe('Users routes survive a refresh', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
  })

  test('viewing a user survives a refresh', async ({ page }) => {
    await page.goto('/users/alice')
    await expect(page.locator('.users-detail')).toContainText('alice')
    await page.reload()
    await expect(page.locator('.users-detail')).toContainText('alice')
    await expect(page.getByRole('button', { name: 'Edit' })).toBeVisible()
  })

  test('editing a user survives a refresh, landing back on the edit form', async ({ page }) => {
    await page.goto('/users/alice/edit')
    await expect(page.locator('.users-detail .field')).toHaveCount(2)
    await page.reload()
    await expect(page.locator('.users-detail .field')).toHaveCount(2)
  })

  test('the create-user form survives a refresh', async ({ page }) => {
    await page.goto('/users/new')
    await expect(page.getByRole('heading', { name: 'New User' })).toBeVisible()
    await page.reload()
    await expect(page.getByRole('heading', { name: 'New User' })).toBeVisible()
  })
})

test.describe('Not-found handling for bad URLs', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
  })

  test('a task name that does not exist shows an inline message, header still usable', async ({ page }) => {
    await page.goto('/tasks/does-not-exist')
    await expect(page.locator('.task-page-error')).toContainText('could not be loaded')
    await expect(page.locator('header')).toBeVisible()
    await expect(page.getByRole('button', { name: 'Board' })).toBeVisible()
  })

  test('a user name that does not exist shows an inline message, header still usable', async ({ page }) => {
    await page.goto('/users/does-not-exist')
    await expect(page.locator('.users-detail .error-banner')).toContainText('could not be loaded')
    await expect(page.locator('header')).toBeVisible()
  })
})
