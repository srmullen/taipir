import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks } from './fixtures/tasks'

function fieldRow(page: import('@playwright/test').Page, label: string) {
  return page.locator('.task-page .meta-table tr', { has: page.locator('th', { hasText: label }) })
}

test.describe('TaskPage — Tags chip input', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
  })

  test('typing suggests tag values already used on other tasks', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('fea')
    await expect(row.getByText('feature', { exact: true })).toBeVisible()
  })

  test('typing filters suggestions by substring match, not just by candidate presence', async ({ page }) => {
    // The default fixtures only have two distinct tags total (infra/feature),
    // and infra is already selected on task-alpha, so a query of "fea" against
    // them can't distinguish real substring filtering from "show whatever
    // isn't already selected." Use a third, non-matching tag to prove it.
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    const tasksWithDistinctTags = [
      { ...mockTasks[0], tags: 'infra' },
      { ...mockTasks[1], tags: 'feature' },
      { ...mockTasks[2], tags: 'ops' },
    ]
    await setupApiMocks(page, { tasks: tasksWithDistinctTags })
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('fea')
    await expect(row.getByText('feature', { exact: true })).toBeVisible()
    await expect(row.getByText('ops', { exact: true })).not.toBeVisible()
  })

  test('selecting a suggestion adds it as a chip', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('fea')
    await row.getByText('feature', { exact: true }).click()

    await expect(row.locator('.chip', { hasText: 'feature' })).toBeVisible()
    await expect(row.locator('.picker-input')).toHaveValue('')
  })

  test('a suggestion can be selected using the keyboard only, via ArrowDown then Enter', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('fea')
    await expect(row.getByText('feature', { exact: true })).toBeVisible()

    await row.locator('.picker-input').press('ArrowDown')
    await expect(row.locator('.suggestion.highlighted')).toHaveText('feature')
    await row.locator('.picker-input').press('Enter')

    await expect(row.locator('.chip', { hasText: 'feature' })).toBeVisible()
    await expect(row.locator('.picker-input')).toHaveValue('')
  })

  test('ArrowUp/ArrowDown wrap around the suggestion list', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    const tasksWithDistinctTags = [
      { ...mockTasks[0], tags: '' },
      { ...mockTasks[1], tags: 'feature' },
      { ...mockTasks[2], tags: 'ops' },
    ]
    await setupApiMocks(page, { tasks: tasksWithDistinctTags })
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').click()

    // An explicit arrow press opens the dropdown on its own (no typing
    // needed) and wrapping backward from nothing highlighted lands on the
    // last item.
    await row.locator('.picker-input').press('ArrowUp')
    await expect(row.locator('.suggestion')).toHaveCount(2)
    await expect(row.locator('.suggestion.highlighted')).toHaveText('ops')
    // Wrapping forward from the last item lands back on the first.
    await row.locator('.picker-input').press('ArrowDown')
    await expect(row.locator('.suggestion.highlighted')).toHaveText('feature')
  })

  test('Tab moves focus to the next field, not into the open suggestion dropdown', async ({ page }) => {
    // Suggestion buttons must be excluded from the tab order (tabindex=-1):
    // otherwise Tab's default focus-move lands on one of them first, which
    // then gets unmounted by the resulting blur (dropdown closes), losing
    // focus to <body> instead of reaching the next field.
    const tagsRow = fieldRow(page, 'Tags')
    const assignedRow = fieldRow(page, 'Assigned To')
    await tagsRow.locator('.picker-input').fill('fea')
    await expect(tagsRow.locator('.suggestion')).toBeVisible()

    await tagsRow.locator('.picker-input').press('Tab')
    await expect(assignedRow.locator('.picker-trigger')).toBeFocused()
  })

  test('focusing the field alone (no typing) does not open the suggestion dropdown', async ({ page }) => {
    // Auto-opening on mere focus meant simply tabbing into this field (e.g.
    // from Priority) flashed the full candidate list open before the user
    // typed anything — read as a "trap" (gh-55 follow-up).
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').focus()
    await expect(row.locator('.suggestion')).toHaveCount(0)
  })

  test('typing after highlighting a suggestion resets the highlight so Enter free-types again', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('fea')
    await row.locator('.picker-input').press('ArrowDown')
    await expect(row.locator('.suggestion.highlighted')).toHaveText('feature')

    await row.locator('.picker-input').fill('brand-new-tag')
    await row.locator('.picker-input').press('Enter')

    await expect(row.locator('.chip', { hasText: 'brand-new-tag' })).toBeVisible()
    await expect(row.locator('.chip', { hasText: 'feature' })).toHaveCount(0)
  })

  test('multiple tags can be added', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('feature')
    await row.getByText('feature', { exact: true }).click()
    await row.locator('.picker-input').fill('brand-new-tag')
    await row.locator('.picker-input').press('Enter')

    // task-alpha already starts with the "infra" tag (fixture), plus the two just added.
    await expect(row.locator('.chip')).toHaveCount(3)
  })

  test('a free-typed value not matching any suggestion is accepted as a new chip on Enter', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('brand-new-tag')
    await expect(row.locator('.suggestion', { hasText: 'brand-new-tag' })).toHaveCount(0)
    await row.locator('.picker-input').press('Enter')

    await expect(row.locator('.chip', { hasText: 'brand-new-tag' })).toBeVisible()
  })

  test('a free-typed value is accepted as a new chip on comma', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('urgent')
    await row.locator('.picker-input').press(',')

    await expect(row.locator('.chip', { hasText: 'urgent' })).toBeVisible()
    await expect(row.locator('.picker-input')).toHaveValue('')
  })

  test('removing a chip removes it from the selection', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await expect(row.locator('.chip')).toContainText('infra')
    await row.locator('.chip', { hasText: 'infra' }).locator('.chip-remove').click()
    await expect(row.locator('.chip')).toHaveCount(0)
  })

  test('existing comma-separated tags load correctly as pre-populated chips', async ({ page }) => {
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    const taskWithMultipleTags = { ...mockTasks[0], tags: 'infra, ops, urgent' }
    await setupApiMocks(page, { tasks: [taskWithMultipleTags, ...mockTasks.slice(1)] })
    await page.goto(`/?task=${taskWithMultipleTags.name}`)
    await expect(page.locator('.task-page .task-name')).toHaveText(taskWithMultipleTags.name)
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()

    const row = fieldRow(page, 'Tags')
    await expect(row.locator('.chip')).toHaveCount(3)
    await expect(row.locator('.chip').nth(0)).toContainText('infra')
    await expect(row.locator('.chip').nth(1)).toContainText('ops')
    await expect(row.locator('.chip').nth(2)).toContainText('urgent')
  })

  test('saving joins chip values back into a comma-separated payload', async ({ page }) => {
    const row = fieldRow(page, 'Tags')
    await row.locator('.picker-input').fill('feature')
    await row.getByText('feature', { exact: true }).click()
    await row.locator('.picker-input').fill('brand-new-tag')
    await row.locator('.picker-input').press('Enter')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-alpha') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').tags).toBe('infra, feature, brand-new-tag')
  })
})
