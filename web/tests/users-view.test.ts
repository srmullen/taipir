import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.describe('UsersView — directory sidebar + detail pane', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await page.getByRole('button', { name: 'Users' }).click()
    await expect(page.locator('.users-view')).toBeVisible()
  })

  test('sidebar groups users by kind', async ({ page }) => {
    const sidebar = page.locator('.users-sidebar')
    await expect(sidebar.getByText('Humans', { exact: true })).toBeVisible()
    await expect(sidebar.getByText('Agents', { exact: true })).toBeVisible()
    await expect(sidebar.locator('.user-row', { hasText: 'alice' })).toBeVisible()
    await expect(sidebar.locator('.user-row', { hasText: 'bob' })).toBeVisible()
    await expect(sidebar.locator('.user-row', { hasText: 'agent-1' })).toBeVisible()
  })

  test('the "+ New Task" button is hidden on the Users view', async ({ page }) => {
    await expect(page.getByRole('button', { name: '+ New Task' })).toHaveCount(0)
  })

  test('selecting a human user shows its description and metadata, with no Skills section', async ({ page }) => {
    await page.locator('.users-sidebar .user-row', { hasText: 'alice' }).click()

    const detail = page.locator('.users-detail')
    await expect(detail.locator('.detail-header h3')).toHaveText('alice')
    await expect(detail.locator('.user-desc')).toHaveText('Backend engineer')
    await expect(detail.locator('.meta-table')).toContainText('human')
    await expect(detail.locator('.skills-section')).toHaveCount(0)
  })

  test('selecting an agent user shows its Skills as a read-only list', async ({ page }) => {
    await page.locator('.users-sidebar .user-row', { hasText: 'agent-1' }).click()

    const detail = page.locator('.users-detail')
    await expect(detail.locator('.detail-header h3')).toHaveText('agent-1')
    await expect(detail.locator('.skills-section')).toBeVisible()
    await expect(detail.locator('.skill-chip')).toHaveText(['triage'])
    // Read-only: no input/button lets you remove or add a skill chip.
    await expect(detail.locator('.skill-chip button')).toHaveCount(0)
  })

  test('clicking a user row highlights it as active in the sidebar', async ({ page }) => {
    const aliceRow = page.locator('.users-sidebar .user-row', { hasText: 'alice' })
    await aliceRow.click()
    await expect(aliceRow).toHaveClass(/active/)
  })

  test('"+ New" opens the detail pane in create mode with blank fields', async ({ page }) => {
    await page.locator('.sidebar-header').getByRole('button', { name: '+ New' }).click()

    const detail = page.locator('.users-detail')
    await expect(detail.getByText('New User')).toBeVisible()
    await expect(detail.locator('.field input[type="text"]').first()).toHaveValue('')
  })

  test('creating a user with an empty name is blocked client-side', async ({ page }) => {
    await page.locator('.sidebar-header').getByRole('button', { name: '+ New' }).click()
    await page.locator('.users-detail').getByRole('button', { name: 'Create' }).click()

    await expect(page.locator('.users-detail .field-error')).toHaveText('Name is required.')
  })

  test('creating a user persists it through POST /api/users and shows it selected in the detail pane', async ({ page }) => {
    await page.locator('.sidebar-header').getByRole('button', { name: '+ New' }).click()

    const detail = page.locator('.users-detail')
    await detail.locator('.field', { hasText: 'Name' }).locator('input').fill('carol')
    await detail.locator('.field', { hasText: 'Kind' }).locator('select').selectOption('human')
    await detail.locator('.field', { hasText: 'Description' }).locator('input').fill('QA engineer')

    const createReq = page.waitForRequest(
      req => req.url().endsWith('/api/users') && req.method() === 'POST',
    )
    await detail.getByRole('button', { name: 'Create' }).click()
    const req = await createReq
    const body = JSON.parse(req.postData() ?? '{}')
    expect(body.name).toBe('carol')
    expect(body.kind).toBe('human')
    expect(body.description).toBe('QA engineer')

    await expect(detail.locator('.detail-header h3')).toHaveText('carol')
    await expect(page.locator('.users-sidebar .user-row', { hasText: 'carol' })).toBeVisible()
  })

  test('editing a user\'s description and kind persists via PATCH /api/users/{name}', async ({ page }) => {
    await page.locator('.users-sidebar .user-row', { hasText: 'bob' }).click()
    const detail = page.locator('.users-detail')
    await detail.getByRole('button', { name: 'Edit' }).click()

    await detail.locator('.field', { hasText: 'Description' }).locator('input').fill('Staff frontend engineer')
    await detail.locator('.field', { hasText: 'Kind' }).locator('select').selectOption('agent')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/users/bob') && req.method() === 'PATCH',
    )
    await detail.getByRole('button', { name: 'Save' }).click()
    const req = await patchReq
    const body = JSON.parse(req.postData() ?? '{}')
    expect(body.description).toBe('Staff frontend engineer')
    expect(body.kind).toBe('agent')

    await expect(detail.locator('.user-desc')).toHaveText('Staff frontend engineer')
    await expect(detail.locator('.meta-table')).toContainText('agent')
  })

  test('Cancel while editing discards changes and returns to view mode unchanged', async ({ page }) => {
    await page.locator('.users-sidebar .user-row', { hasText: 'alice' }).click()
    const detail = page.locator('.users-detail')
    await detail.getByRole('button', { name: 'Edit' }).click()
    await detail.locator('.field', { hasText: 'Description' }).locator('input').fill('Something unsaved')

    await detail.getByRole('button', { name: 'Cancel' }).click()

    await expect(detail.locator('.user-desc')).toHaveText('Backend engineer')
    await expect(detail.locator('.field')).toHaveCount(0)
  })

  test('Escape while editing reverts to view mode', async ({ page }) => {
    await page.locator('.users-sidebar .user-row', { hasText: 'alice' }).click()
    const detail = page.locator('.users-detail')
    await detail.getByRole('button', { name: 'Edit' }).click()
    await expect(detail.locator('.field')).not.toHaveCount(0)

    await page.keyboard.press('Escape')

    await expect(detail.locator('.field')).toHaveCount(0)
    await expect(detail.locator('.user-desc')).toHaveText('Backend engineer')
  })
})
