import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'
import { lanesForBoard } from '../src/lib/api/types'

test.describe('TaskPage — create mode', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await page.getByRole('button', { name: '+ New Task' }).click()
  })

  test('"+ New Task" opens TaskPage directly in edit mode with blank fields, no modal', async ({ page }) => {
    await expect(page.locator('.task-page')).toBeVisible()
    await expect(page.locator('.modal-overlay')).not.toBeVisible()
    await expect(page.locator('form.task-form')).not.toBeVisible()

    await expect(page.locator('.task-page .task-name-input')).toHaveValue('')
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(laneRow.locator('select')).toBeVisible()
  })

  test('empty name is blocked client-side with a validation message', async ({ page }) => {
    let postSent = false
    page.on('request', req => {
      if (req.url().includes('/api/tasks') && req.method() === 'POST') postSent = true
    })
    await page.locator('.task-page').getByRole('button', { name: 'Create' }).click()
    await expect(page.locator('.task-page .field-error')).toHaveText('Name is required.')
    expect(postSent).toBe(false)
  })

  test('saving calls the create API and transitions to view mode with the URL updated', async ({ page }) => {
    await page.locator('.task-page .task-name-input').fill('new-test-task')

    const postReq = page.waitForRequest(
      req => req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Create' }).click()
    const req = await postReq
    expect(JSON.parse(req.postData() ?? '{}').name).toBe('new-test-task')

    await expect(page.locator('.task-page .task-name')).toHaveText('new-test-task')
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()
    await expect(page).toHaveURL(/\/tasks\/new-test-task$/)
  })

  test('Cancel button while creating (before any save) navigates back with no task created', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.task-page')).not.toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('Escape while creating (before any save) navigates back with no task created', async ({ page }) => {
    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page')).not.toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })

  test('the Back link while creating (before any save) navigates back with no task created', async ({ page }) => {
    await page.getByRole('button', { name: '← Back' }).click()
    await expect(page.locator('.task-page')).not.toBeVisible()
    await expect(page).toHaveURL(/\/b\/main$/)
  })
})

test.describe('TaskPage — create mode, multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto('/')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
  })

  test('Board selector defaults to the board the user was on, with its first lane', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(boardRow.locator('select')).toHaveValue('main')
    await expect(laneRow.locator('select')).toHaveValue('backlog')
  })

  test('Board selector offers "None" and the real boards, with no default entry', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(boardRow.locator('select option')).toHaveText(['None', 'main', 'proja'])
  })

  test('board and lane can both be left empty', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await boardRow.locator('select').selectOption('')
    // With no board there are no lanes to offer, and the lane is cleared.
    await expect(laneRow.locator('select')).toHaveValue('')
    await expect(laneRow.locator('select option')).toHaveText(['None'])

    await page.locator('.task-page .task-name-input').fill('boardless-task')
    const postReq = page.waitForRequest(
      req => req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Create' }).click()
    const body = JSON.parse((await postReq).postData() ?? '{}')
    expect(body.board).toBe('')
    expect(body.lane).toBe('')

    await expect(page.locator('.task-page .field-error')).toHaveCount(0)
    await expect(page.locator('.task-page .task-name')).toHaveText('boardless-task')
  })

  test('a board can be chosen while leaving the lane empty', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await laneRow.locator('select').selectOption('')

    await page.locator('.task-page .task-name-input').fill('unplaced-task')
    const postReq = page.waitForRequest(
      req => req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Create' }).click()
    const body = JSON.parse((await postReq).postData() ?? '{}')
    expect(body.board).toBe('main')
    expect(body.lane).toBe('')
  })

  test('Board selector defaults to the currently selected app-level board', async ({ page }) => {
    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()

    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(boardRow.locator('select')).toHaveValue('proja')
    await expect(laneRow.locator('select option')).toHaveText(['None', ...lanesForBoard(mockBoardsMulti, 'proja')])
  })

  test('changing the board updates the lane options and resets the selected lane', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(laneRow.locator('select option')).toHaveText(['None', ...lanesForBoard(mockBoardsMulti, 'main')])

    await boardRow.locator('select').selectOption('proja')

    const projaLanes = lanesForBoard(mockBoardsMulti, 'proja')
    await expect(laneRow.locator('select option')).toHaveText(['None', ...projaLanes])
    await expect(laneRow.locator('select')).toHaveValue(projaLanes[0])
  })

  test('submitting includes the selected board', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    await page.locator('.task-page .task-name-input').fill('new-test-task')
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await boardRow.locator('select').selectOption('proja')

    const postReq = page.waitForRequest(
      req => req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Create' }).click()
    const req = await postReq
    expect(JSON.parse(req.postData() ?? '{}').board).toBe('proja')
  })
})

test('opening the create page with no board in context starts with board and lane empty', async ({ page }) => {
  await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
  await page.goto('/tasks/new')
  const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
  const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
  await expect(boardRow.locator('select option')).toHaveText(['None', 'main', 'proja'])
  await expect(boardRow.locator('select')).toHaveValue('')
  await expect(laneRow.locator('select')).toHaveValue('')
})
