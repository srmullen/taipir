---
name: frontend-playwright-form-tests
description: Playwright tests for TaskDetail and TaskForm — read-only detail view, create/edit forms, required-field validation, and delete flow.
board: main
lane: done
status: complete
tags: frontend, svelte, testing
created-at: 2026-02-24
created-by: Claude
parent: frontend-playwright-setup
depends-on: frontend-playwright-mocks
---

# Goals

- Write Playwright tests covering `TaskDetail.svelte` and `TaskForm.svelte`
- Tests open the detail panel by clicking a task, then interact with the edit/delete controls
- Cover: detail panel shows correct data, edit button opens pre-filled form, save sends PATCH, delete confirmation flow, create form validation

# Implementation

Create `web/tests/forms.test.ts`.

**Scenarios to cover:**

1. **Detail panel shows task metadata** — open detail for `task-beta`; verify description, lane badge, and assignee are visible
2. **Edit button opens pre-filled form** — click the edit button in the detail panel → `TaskForm` opens with the task's name field already filled
3. **Editing and saving sends a PATCH** — change the description field, click Save → app sends `PATCH /api/tasks/task-beta`
4. **Create form required-field validation** — open the new-task form, click Save without filling in the required "name" field → form does not submit (native HTML validation or custom error visible)
5. **Create form submits successfully** — fill in all required fields, click Save → app sends `POST /api/tasks`
6. **Delete flow: confirmation step** — in the detail panel click Delete → a confirmation prompt or button appears ("Are you sure" / "Confirm delete")
7. **Delete flow: confirm sends DELETE** — confirm deletion → app sends `DELETE /api/tasks/task-beta`

```ts
import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'

test.describe('TaskDetail', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    // Open the detail panel for task-beta by clicking its card/row
    await page.getByText('task-beta').click()
    await expect(page.locator('[data-testid="task-detail"], aside')).toBeVisible()
  })

  test('shows task description and metadata', async ({ page }) => {
    const panel = page.locator('[data-testid="task-detail"], aside')
    await expect(panel.getByText('task-beta')).toBeVisible()
    await expect(panel.getByText('In progress item')).toBeVisible()  // description
    await expect(panel.getByText('bob')).toBeVisible()               // assignee
  })

  test('edit button opens pre-filled form', async ({ page }) => {
    await page.getByRole('button', { name: /edit/i }).click()
    await expect(page.locator('form')).toBeVisible()
    // Name field should be pre-filled
    await expect(page.getByLabel(/name/i)).toHaveValue('task-beta')
  })

  test('saving the edit form sends a PATCH request', async ({ page }) => {
    await page.getByRole('button', { name: /edit/i }).click()
    const descField = page.getByLabel(/description/i)
    await descField.fill('Updated description')

    const patchReq = page.waitForRequest(req =>
      req.url().includes('/api/tasks/task-beta') && req.method() === 'PATCH',
    )
    await page.getByRole('button', { name: /save/i }).click()
    await patchReq
  })

  test('delete button shows confirmation', async ({ page }) => {
    await page.getByRole('button', { name: /delete/i }).click()
    // TaskDetail.svelte renders a confirmation state
    await expect(page.getByText(/confirm|are you sure/i)).toBeVisible()
  })

  test('confirming delete sends DELETE request', async ({ page }) => {
    await page.getByRole('button', { name: /delete/i }).click()
    const deleteReq = page.waitForRequest(req =>
      req.url().includes('/api/tasks/task-beta') && req.method() === 'DELETE',
    )
    // Click the confirmation button (second "Delete" or "Confirm" button)
    await page.getByRole('button', { name: /confirm|yes|delete/i }).last().click()
    await deleteReq
  })
})

test.describe('TaskForm — create mode', () => {
  test.beforeEach(async ({ page }) => {
    await setupApiMocks(page)
    await page.goto('/')
    await page.getByRole('button', { name: /new task/i }).click()
    await expect(page.locator('form')).toBeVisible()
  })

  test('required field validation prevents empty submit', async ({ page }) => {
    await page.getByRole('button', { name: /save|create/i }).click()
    // Either the browser native required validation fires, or a custom error appears
    const nameInput = page.getByLabel(/name/i)
    const validationMessage = await nameInput.evaluate((el: HTMLInputElement) => el.validationMessage)
    expect(validationMessage).not.toBe('')
  })

  test('filling required fields and submitting sends POST', async ({ page }) => {
    await page.getByLabel(/name/i).fill('new-test-task')
    await page.getByLabel(/description/i).fill('Created by test')

    const postReq = page.waitForRequest(req =>
      req.url().includes('/api/tasks') && req.method() === 'POST',
    )
    await page.getByRole('button', { name: /save|create/i }).click()
    await postReq
  })
})
```

**Notes for implementer:**

- The delete confirmation in `TaskDetail.svelte` is likely a conditional render (a boolean state variable toggles between the delete button and the confirmation buttons). The selector `page.getByRole('button', { name: /confirm|yes|delete/i }).last()` targets the final match — adjust if the actual button text differs.
- The `validationMessage` approach tests native HTML required-field validation. If `TaskForm.svelte` uses custom validation instead, look for an error message element (e.g., `page.getByText(/required/i)`).
- Add `data-testid="task-detail"` to the detail panel root in `TaskDetail.svelte` if it doesn't already exist (one-line change for stable selectors).

# Acceptance Criteria

- `web/tests/forms.test.ts` exists
- All 7 tests pass under `npm run test:e2e`
- No test requires a live taipir server
- `confirming delete sends DELETE request` passes, verifying the full delete confirmation flow
- `saving the edit form sends a PATCH request` passes with the correct endpoint
- `filling required fields and submitting sends POST` passes, verifying the create flow end-to-end
