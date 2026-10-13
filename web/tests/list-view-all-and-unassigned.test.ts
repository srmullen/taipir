import { test, expect, type Page } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'
import type { Task } from '../src/lib/api/types'

function task(name: string, board: string, lane: string): Task {
  return { ...mockTasksMulti[0], name, board, lane, description: name, tags: '', assigned_to: '' }
}

// One task per way of being on no column, beside the placed fixture tasks.
const orphans: Task[] = [
  task('orphan-bare', '', ''),
  task('orphan-no-board', '', 'backlog'),
  task('orphan-no-lane', 'main', ''),
  task('orphan-unknown-board', 'ghost', 'backlog'),
  task('orphan-unknown-lane', 'proja', 'nowhere'),
  // "backlog" is a lane, but of board main, not proja.
  task('orphan-other-boards-lane', 'proja', 'backlog'),
]
const orphanNames = orphans.map(t => t.name)
const placedNames = mockTasksMulti.map(t => t.name)

function rowNames(page: Page) {
  return page.locator('.list-view tbody td.name-cell')
}

async function expectRows(page: Page, names: string[]) {
  await expect(rowNames(page)).toHaveText([...names].sort(), { ignoreCase: false })
}

test.beforeEach(async ({ page }) => {
  await setupApiMocks(page, { boards: mockBoardsMulti, tasks: [...mockTasksMulti, ...orphans] })
})

test.describe('All tasks scope', () => {
  test('with no board selected the list shows every task, placed or not', async ({ page }) => {
    await page.goto('/list?sort=name&dir=asc')
    await expect(page.locator('.board-filter')).toHaveValue('')
    await expect(page.locator('.board-filter option:checked')).toHaveText('All tasks')
    await expectRows(page, [...placedNames, ...orphanNames])
    await expect(page.getByRole('columnheader', { name: 'Board' })).toBeVisible()
  })

  test('the board filter offers "All tasks" beside the real boards', async ({ page }) => {
    await page.goto('/b/main/list')
    await expect(page.locator('.board-filter option')).toHaveText(['All tasks', 'main', 'proja'])
  })

  test('choosing "All tasks" from a board\'s list leaves the board and lists every task', async ({ page }) => {
    await page.goto('/b/proja/list?sort=name&dir=asc')
    await expect(page.locator('.board-filter')).toHaveValue('proja')

    await page.locator('.board-filter').selectOption({ label: 'All tasks' })
    await expect(page).toHaveURL(/\/list$/)
    await expect(page).not.toHaveURL(/\/b\//)
    await expect(rowNames(page)).toHaveCount(placedNames.length + orphanNames.length)
  })

  test('the header names the All tasks scope', async ({ page }) => {
    await page.goto('/list')
    await expect(page).toHaveTitle(/All Tasks/)
  })
})

test.describe('unassigned filter', () => {
  test('lists only the tasks that are on no column', async ({ page }) => {
    await page.goto('/list?sort=name&dir=asc')
    await expect(rowNames(page)).toHaveCount(placedNames.length + orphanNames.length)

    await page.getByLabel('Unassigned').check()
    await expectRows(page, orphanNames)

    await page.getByLabel('Unassigned').uncheck()
    await expect(rowNames(page)).toHaveCount(placedNames.length + orphanNames.length)
  })

  test('is reflected in the URL and survives a reload', async ({ page }) => {
    await page.goto('/list?sort=name&dir=asc')
    await page.getByLabel('Unassigned').check()
    await expect(page).toHaveURL(/[?&]unassigned=true/)

    await page.reload()
    await expect(page.getByLabel('Unassigned')).toBeChecked()
    await expectRows(page, orphanNames)
  })

  test('combines with a board scope', async ({ page }) => {
    await page.goto('/b/proja/list?unassigned=true&sort=name&dir=asc')
    await expect(page.getByLabel('Unassigned')).toBeChecked()
    await expectRows(page, ['orphan-other-boards-lane', 'orphan-unknown-lane'])
  })

  test('asks the API for unassigned tasks rather than filtering in the browser', async ({ page }) => {
    await page.goto('/list')
    const request = page.waitForRequest(req =>
      req.url().includes('/api/tasks') && new URL(req.url()).searchParams.get('unassigned') === 'true')
    await page.getByLabel('Unassigned').check()
    await request
  })
})
