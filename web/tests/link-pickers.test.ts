import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks, mockTasksWithLinks, mockTasksMulti, mockBoardsMulti } from './fixtures/tasks'

function fieldRow(page: import('@playwright/test').Page, label: string) {
  return page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: label }) })
}

const LINK_FIELD_LABELS = ['Parent', 'Depends On', 'Related'] as const

test.describe('TaskPage — link pickers (parent/depends-on/related)', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page, { tasks: mockTasksWithLinks })
    await page.goto('/tasks/task-alpha')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
  })

  test('typing filters suggestions by substring match on name', async ({ page }) => {
    const row = fieldRow(page, 'Parent')
    await row.locator('.picker-input').fill('bet')
    await expect(row.getByText('task-beta', { exact: true })).toBeVisible()
    await expect(row.getByText('task-gamma', { exact: true })).not.toBeVisible()
  })

  test('typing filters suggestions by substring match on description', async ({ page }) => {
    const row = fieldRow(page, 'Related')
    await row.locator('.picker-input').fill('Completed')
    await expect(row.getByText('task-gamma', { exact: true })).toBeVisible()
  })

  test('selecting a Parent suggestion replaces any previously selected parent (single-select)', async ({ page }) => {
    // task-alpha has no parent to start with — pick one, then pick another.
    const row = fieldRow(page, 'Parent')
    await row.locator('.picker-input').fill('task-beta')
    await row.getByText('task-beta', { exact: true }).click()
    await expect(row.locator('.chip')).toHaveCount(1)
    await expect(row.locator('.chip')).toContainText('task-beta')

    await row.locator('.picker-input').fill('task-gamma')
    await row.getByText('task-gamma', { exact: true }).click()
    await expect(row.locator('.chip')).toHaveCount(1)
    await expect(row.locator('.chip')).toContainText('task-gamma')
  })

  test('Depends On accepts multiple selections via chip multi-select with autocomplete', async ({ page }) => {
    const row = fieldRow(page, 'Depends On')
    await row.locator('.picker-input').fill('task-beta')
    await row.getByText('task-beta', { exact: true }).click()
    await row.locator('.picker-input').fill('task-gamma')
    await row.getByText('task-gamma', { exact: true }).click()

    await expect(row.locator('.chip')).toHaveCount(2)
    await expect(row.locator('.chip').nth(0)).toContainText('task-beta')
    await expect(row.locator('.chip').nth(1)).toContainText('task-gamma')
  })

  test('Related accepts multiple selections via chip multi-select with autocomplete', async ({ page }) => {
    const row = fieldRow(page, 'Related')
    await row.locator('.picker-input').fill('task-beta')
    await row.getByText('task-beta', { exact: true }).click()
    await row.locator('.picker-input').fill('task-gamma')
    await row.getByText('task-gamma', { exact: true }).click()

    await expect(row.locator('.chip')).toHaveCount(2)
    await expect(row.locator('.chip').nth(0)).toContainText('task-beta')
    await expect(row.locator('.chip').nth(1)).toContainText('task-gamma')
  })

  test('removing a chip removes it from the selection', async ({ page }) => {
    const row = fieldRow(page, 'Depends On')
    await row.locator('.picker-input').fill('task-beta')
    await row.getByText('task-beta', { exact: true }).click()
    await expect(row.locator('.chip')).toHaveCount(1)

    await row.locator('.chip .chip-remove').click()
    await expect(row.locator('.chip')).toHaveCount(0)
  })

  test('a suggestion can be selected using the keyboard only, via ArrowDown then Enter', async ({ page }) => {
    const row = fieldRow(page, 'Parent')
    await row.locator('.picker-input').fill('task-beta')
    await expect(row.getByText('task-beta', { exact: true })).toBeVisible()

    await row.locator('.picker-input').press('ArrowDown')
    await expect(row.locator('.suggestion.highlighted .suggestion-name')).toHaveText('task-beta')
    await row.locator('.picker-input').press('Enter')

    await expect(row.locator('.chip')).toContainText('task-beta')
    await expect(row.locator('.picker-input')).toHaveValue('')
  })

  test('Enter with nothing highlighted does not select anything (closed vocabulary)', async ({ page }) => {
    const row = fieldRow(page, 'Depends On')
    await row.locator('.picker-input').fill('task-beta')
    await row.locator('.picker-input').press('Enter')

    await expect(row.locator('.chip')).toHaveCount(0)
    await expect(row.locator('.picker-input')).toHaveValue('task-beta')
  })

  test('Tab moves focus to the next field, not into the open suggestion dropdown', async ({ page }) => {
    // Suggestion buttons must be excluded from the tab order (tabindex=-1):
    // otherwise Tab's default focus-move lands on one of them first, which
    // then gets unmounted by the resulting blur (dropdown closes), losing
    // focus to <body> instead of reaching the next field.
    const parentRow = fieldRow(page, 'Parent')
    const dependsRow = fieldRow(page, 'Depends On')
    await parentRow.locator('.picker-input').fill('task-beta')
    await expect(parentRow.locator('.suggestion')).toBeVisible()

    await parentRow.locator('.picker-input').press('Tab')
    await expect(dependsRow.locator('.picker-input')).toBeFocused()
  })

  test('tabbing through a chain of picker fields does not flash each one\'s dropdown open', async ({ page }) => {
    // Parent, Depends On, and Related sit back-to-back. If focus alone
    // opened a field's suggestion list, tabbing through all three would
    // flash each one's full candidate list open in turn, even though the
    // user never typed anything — that read as a "trap" (gh-54/55 follow-up).
    const parentRow = fieldRow(page, 'Parent')
    const dependsRow = fieldRow(page, 'Depends On')
    const relatedRow = fieldRow(page, 'Related')

    await parentRow.locator('.picker-input').focus()
    await expect(parentRow.locator('.suggestion')).toHaveCount(0)

    await parentRow.locator('.picker-input').press('Tab')
    await expect(dependsRow.locator('.picker-input')).toBeFocused()
    await expect(dependsRow.locator('.suggestion')).toHaveCount(0)

    await dependsRow.locator('.picker-input').press('Tab')
    await expect(relatedRow.locator('.picker-input')).toBeFocused()
    await expect(relatedRow.locator('.suggestion')).toHaveCount(0)
  })

  test('the task currently open never appears in its own picker suggestions, in any of the three fields', async ({ page }) => {
    // task-alpha is the task being edited; a broad search that would match
    // every fixture task by name should still never surface itself, in
    // Parent (single-select) or Depends On / Related (multi-select).
    for (const label of LINK_FIELD_LABELS) {
      const row = fieldRow(page, label)
      await row.locator('.picker-input').fill('task-')
      await expect(row.getByText('task-beta', { exact: true })).toBeVisible()
      await expect(row.getByText('task-alpha', { exact: true })).not.toBeVisible()
      await row.locator('.picker-input').fill('')
    }
  })

  test('existing multi-value comma-separated fields load as multiple pre-selected chips', async ({ page }) => {
    const taskWithMultiLinks = {
      ...mockTasksWithLinks[3], // task-delta
      depends_on: 'task-beta, task-gamma',
      related: 'task-alpha, task-gamma',
    }
    await setupApiMocks(page, { tasks: [...mockTasksWithLinks.slice(0, 3), taskWithMultiLinks] })
    await page.goto(`/tasks/${taskWithMultiLinks.name}`)
    await expect(page.locator('.task-page .task-name')).toHaveText(taskWithMultiLinks.name)
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const dependsRow = fieldRow(page, 'Depends On')
    await expect(dependsRow.locator('.chip')).toHaveCount(2)
    await expect(dependsRow.locator('.chip').nth(0)).toContainText('task-beta')
    await expect(dependsRow.locator('.chip').nth(1)).toContainText('task-gamma')

    const relatedRow = fieldRow(page, 'Related')
    await expect(relatedRow.locator('.chip')).toHaveCount(2)
    await expect(relatedRow.locator('.chip').nth(0)).toContainText('task-alpha')
    await expect(relatedRow.locator('.chip').nth(1)).toContainText('task-gamma')
  })

  test('existing comma-separated values load correctly as pre-selected chips', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await page.goto('/tasks/task-delta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-delta')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    await expect(fieldRow(page, 'Parent').locator('.chip')).toContainText('task-alpha')
    await expect(fieldRow(page, 'Depends On').locator('.chip')).toContainText('task-beta')
    await expect(fieldRow(page, 'Related').locator('.chip')).toContainText('task-gamma')
  })

  test('saving joins picker selections back into a comma-separated payload', async ({ page }) => {
    const row = fieldRow(page, 'Related')
    await row.locator('.picker-input').fill('task-beta')
    await row.getByText('task-beta', { exact: true }).click()
    await row.locator('.picker-input').fill('task-gamma')
    await row.getByText('task-gamma', { exact: true }).click()

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-alpha') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').related).toBe('task-beta, task-gamma')
  })
})

test.describe('TaskPage — link pickers, multiple boards', () => {
  test('suggestions for all three fields include candidates from every board, not just the current one', async ({ page }) => {
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto(`/tasks/${mockTasks[0].name}`)
    await expect(page.locator('.task-page .task-name')).toHaveText(mockTasks[0].name)
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    for (const label of LINK_FIELD_LABELS) {
      const row = fieldRow(page, label)
      await row.locator('.picker-input').fill('proja')
      await expect(row.getByText('proja-task', { exact: true })).toBeVisible()
      await row.locator('.picker-input').fill('')
    }

    const relatedRow = fieldRow(page, 'Related')
    await relatedRow.locator('.picker-input').fill('proja')
    await relatedRow.getByText('proja-task', { exact: true }).click()
    await expect(relatedRow.locator('.chip')).toContainText('proja-task')
  })
})
