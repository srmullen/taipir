import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks, mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'

test.describe('TaskPage — edit mode', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/tasks/task-beta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
  })

  test('Edit button switches to edit mode in place, no navigation or modal', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await expect(page.locator('.task-page')).toBeVisible()
    await expect(page.locator('.modal-overlay')).not.toBeVisible()
    await expect(page).toHaveURL(/\/tasks\/task-beta$/)

    // Same row-based layout: Lane row now holds a <select> instead of text.
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(laneRow.locator('select')).toBeVisible()

    // Board is an ordinary editable field too (ADR-0028).
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(boardRow.locator('select')).toHaveValue('main')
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

  test('Escape while editing reverts to view mode without navigating away', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await page.keyboard.press('Escape')

    await expect(page.locator('.task-page')).toBeVisible()
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()
    await expect(page).toHaveURL(/\/tasks\/task-beta$/)

    // A second Escape (now in view mode) navigates away — this test's
    // beforeEach loads /tasks/task-beta directly with no prior in-app
    // history, so it falls back to the board view (ADR-0024).
    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page')).not.toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('Cmd/Ctrl+Enter saves from a metadata field regardless of focus', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    const statusRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Status' }) })
    await statusRow.locator('input').fill('blocked')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await statusRow.locator('input').press('ControlOrMeta+Enter')
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').status).toBe('blocked')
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

test.describe('TaskPage — edit mode, lane is optional', () => {
  test('a task with no lane can be edited and saved without choosing one', async ({ page }) => {
    const taskWithNoLane = { ...mockTasks[1], lane: '' }
    await setupApiMocks(page, { tasks: [taskWithNoLane] })
    await page.goto(`/tasks/${taskWithNoLane.name}`)
    await expect(page.locator('.task-page .task-name')).toHaveText(taskWithNoLane.name)

    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(laneRow.locator('select')).toHaveValue('')
    await page.locator('.task-page .task-desc-input').fill('Still unplaced')

    const patchReq = page.waitForRequest(
      req => req.url().includes(`/api/tasks/${taskWithNoLane.name}`) && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    expect(JSON.parse((await patchReq).postData() ?? '{}')).toEqual({ description: 'Still unplaced' })
    await expect(page.locator('.task-page .field-error')).toHaveCount(0)
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()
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

test.describe('TaskPage — editing board and lane', () => {
  const boardRow = (page: import('@playwright/test').Page) =>
    page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
  const laneRow = (page: import('@playwright/test').Page) =>
    page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })

  async function openEdit(page: import('@playwright/test').Page, name: string) {
    await page.goto(`/tasks/${name}`)
    await expect(page.locator('.task-page .task-name')).toHaveText(name)
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
  }

  async function saveAndGetPatch(page: import('@playwright/test').Page, name: string) {
    const patchReq = page.waitForRequest(
      req => req.url().includes(`/api/tasks/${name}`) && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    return JSON.parse((await patchReq).postData() ?? '{}')
  }

  const danglingTask = { name: 'dangling-task', description: 'Lane file was deleted', board: 'main', lane: 'archived' }

  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: [...mockTasksMulti, danglingTask] })
  })

  test('the lane selector offers "None" and the lanes of the task\'s board', async ({ page }) => {
    await openEdit(page, 'task-beta')
    await expect(laneRow(page).locator('select')).toHaveValue('in-progress')
    await expect(laneRow(page).locator('select option')).toHaveText([
      'None', 'backlog', 'todo', 'in-progress', 'review', 'done', 'cancelled',
    ])
  })

  test('the lane can be set to none', async ({ page }) => {
    await openEdit(page, 'task-beta')
    await laneRow(page).locator('select').selectOption('')

    expect(await saveAndGetPatch(page, 'task-beta')).toEqual({ lane: '' })
    await expect(laneRow(page).locator('td')).toHaveText('—')
    await expect(boardRow(page).locator('td')).toHaveText('main')
  })

  test('the board can be set to none, leaving the lane untouched', async ({ page }) => {
    await openEdit(page, 'task-beta')
    await boardRow(page).locator('select').selectOption('')
    await expect(laneRow(page).locator('select')).toHaveValue('in-progress')

    expect(await saveAndGetPatch(page, 'task-beta')).toEqual({ board: '' })
    await expect(boardRow(page).locator('td')).toHaveText('—')
    await expect(laneRow(page).locator('td')).toHaveText('in-progress')
  })

  test('board and lane can both be set to none in one save', async ({ page }) => {
    await openEdit(page, 'task-beta')
    await boardRow(page).locator('select').selectOption('')
    await laneRow(page).locator('select').selectOption('')

    expect(await saveAndGetPatch(page, 'task-beta')).toEqual({ board: '', lane: '' })
  })

  test('moving a task to another board offers that board\'s lanes and keeps the current lane value', async ({ page }) => {
    await openEdit(page, 'task-beta')
    await boardRow(page).locator('select').selectOption('proja')

    await expect(laneRow(page).locator('select')).toHaveValue('in-progress')
    await expect(laneRow(page).locator('select option')).toHaveText(['None', 'triage', 'shipped', 'in-progress'])
    expect(await saveAndGetPatch(page, 'task-beta')).toEqual({ board: 'proja' })
  })

  test('a lane value matching none of the board\'s lanes is shown as-is and survives an unrelated save', async ({ page }) => {
    await openEdit(page, 'dangling-task')
    await expect(laneRow(page).locator('select')).toHaveValue('archived')
    await expect(laneRow(page).locator('select option')).toHaveText([
      'None', 'backlog', 'todo', 'in-progress', 'review', 'done', 'cancelled', 'archived',
    ])

    await page.locator('.task-page .task-desc-input').fill('Edited without touching the lane')
    expect(await saveAndGetPatch(page, 'dangling-task')).toEqual({ description: 'Edited without touching the lane' })
    await expect(laneRow(page).locator('td')).toHaveText('archived')
  })

  test('a dangling lane value stays selectable after picking another lane', async ({ page }) => {
    await openEdit(page, 'dangling-task')
    await laneRow(page).locator('select').selectOption('todo')
    await laneRow(page).locator('select').selectOption('archived')
    await expect(laneRow(page).locator('select')).toHaveValue('archived')
  })

  test('a board value matching no real board is shown as-is and not replaced', async ({ page }) => {
    await setupApiMocks(page, {
      boards: mockBoardsMulti,
      tasks: [{ name: 'orphan-task', board: 'retired', lane: 'todo' }],
    })
    await openEdit(page, 'orphan-task')
    await expect(boardRow(page).locator('select')).toHaveValue('retired')
    await expect(boardRow(page).locator('select option')).toHaveText(['None', 'main', 'proja', 'retired'])
    await expect(laneRow(page).locator('select')).toHaveValue('todo')

    await page.locator('.task-page .task-desc-input').fill('Still orphaned')
    expect(await saveAndGetPatch(page, 'orphan-task')).toEqual({ description: 'Still orphaned' })
  })
})
