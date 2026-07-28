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
    await expect(page.locator('.task-page-overlay')).toBeVisible()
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
    await expect(page).toHaveURL(/[?&]task=new-test-task/)
  })

  test('Cancel button while creating (before any save) closes the overlay entirely with no ?task= param', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await expect(page).not.toHaveURL(/task=/)
  })

  test('Escape while creating (before any save) closes the overlay entirely with no ?task= param', async ({ page }) => {
    await page.keyboard.press('Escape')
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await expect(page).not.toHaveURL(/task=/)
  })

  test('clicking outside while creating (before any save) closes the overlay entirely with no ?task= param', async ({ page }) => {
    await page.locator('.task-page-overlay').click({ position: { x: 5, y: 5 } })
    await expect(page.locator('.task-page-overlay')).not.toBeVisible()
    await expect(page).not.toHaveURL(/task=/)
  })
})

test.describe('TaskPage — create mode, multiple boards', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto('/')
    await expect(page.locator('.board-view')).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()
  })

  test('Board selector defaults to the current app-level board and is editable only when creating', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(boardRow.locator('select')).toHaveValue('')
  })

  test('Board selector defaults to the currently selected app-level board', async ({ page }) => {
    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"]')).toBeVisible()

    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(boardRow.locator('select')).toHaveValue('proja')
    await expect(laneRow.locator('select option')).toHaveText(lanesForBoard(mockBoardsMulti, 'proja'))
  })

  test('changing the board updates the lane options and resets the selected lane', async ({ page }) => {
    await page.getByRole('button', { name: '+ New Task' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    const laneRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Lane' }) })
    await expect(laneRow.locator('select option')).toHaveText(lanesForBoard(mockBoardsMulti, ''))

    await boardRow.locator('select').selectOption('proja')

    const projaLanes = lanesForBoard(mockBoardsMulti, 'proja')
    await expect(laneRow.locator('select option')).toHaveText(projaLanes)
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

  test('Board row is read-only (no select) when editing an existing task', async ({ page }) => {
    await page.locator('.card-title', { hasText: 'task-alpha' }).click()
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    const boardRow = page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: 'Board' }) })
    await expect(boardRow.locator('select')).toHaveCount(0)
  })
})
