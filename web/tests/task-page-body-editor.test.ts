import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.describe('TaskPage — edit mode, CodeMirror body editor', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/?task=task-beta')
    await expect(page.locator('.task-page .task-name')).toHaveText('task-beta')
    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
  })

  test('body field renders as a CodeMirror editor seeded with the existing value', async ({ page }) => {
    await expect(page.locator('.task-page .body-section .cm-editor')).toBeVisible()
    await expect(page.locator('.task-page .body-edit')).toHaveCount(0)
    await expect(page.locator('.task-page .cm-content')).toContainText('Depends on alpha')
  })

  test('description stays a plain text input, not CodeMirror', async ({ page }) => {
    await expect(page.locator('.task-page .task-desc-input')).toBeVisible()
    const tag = await page.locator('.task-page .task-desc-input').evaluate(el => el.tagName)
    expect(tag).toBe('INPUT')
  })

  test('typing in the editor and saving persists the new body', async ({ page }) => {
    const editor = page.locator('.task-page .cm-content')
    await editor.click()
    await page.keyboard.press('ControlOrMeta+A')
    await page.keyboard.type('Updated via CodeMirror')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await page.locator('.task-page').getByRole('button', { name: 'Save' }).click()
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').body).toBe('Updated via CodeMirror')
  })

  test('Cmd/Ctrl+Enter saves while focus is inside the editor, without inserting a newline', async ({ page }) => {
    const editor = page.locator('.task-page .cm-content')
    await editor.click()
    await page.keyboard.press('ControlOrMeta+A')
    await page.keyboard.type('one line only')

    const patchReq = page.waitForRequest(
      req => req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await page.keyboard.press('ControlOrMeta+Enter')
    const req = await patchReq
    expect(JSON.parse(req.postData() ?? '{}').body).toBe('one line only')
    await expect(page.locator('.task-page').getByRole('button', { name: 'Edit' })).toBeVisible()
  })

  test('the editor unmounts and remounts cleanly across edit-mode toggles (no leaked instances)', async ({ page }) => {
    await expect(page.locator('.task-page .cm-editor')).toHaveCount(1)
    await page.locator('.task-page').getByRole('button', { name: 'Cancel' }).click()
    await expect(page.locator('.task-page .cm-editor')).toHaveCount(0)

    await page.locator('.task-page').getByRole('button', { name: 'Edit' }).click()
    await expect(page.locator('.task-page .cm-editor')).toHaveCount(1)
  })
})

test.describe('TaskPage — view mode, unaffected by the CodeMirror editor', () => {
  test('body still renders via marked/DOMPurify, not CodeMirror', async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/?task=task-alpha')
    await expect(page.locator('.task-page .markdown-body')).toBeVisible()
    await expect(page.locator('.task-page .cm-editor')).toHaveCount(0)
  })
})
