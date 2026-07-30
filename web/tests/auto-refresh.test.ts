import { test, expect } from '@playwright/test'
import { setupApiMocks } from './helpers'
import { mockTasks, mockBoardsMulti, mockTasksMulti } from './fixtures/tasks'
import type { Task } from '../src/lib/api/types'

const extraTask: Task = { ...mockTasks[0], name: 'task-new', lane: 'todo' }
const updatedTasks = [...mockTasks, extraTask]

// Overrides the plain GET /api/tasks (no lane/board/etc. filters) response
// to simulate a change made elsewhere (another tab, the CLI, an agent).
async function serveUpdatedTasksOnNextPoll(page: import('@playwright/test').Page) {
  await page.route('**/api/tasks*', route => {
    const req = route.request()
    if (req.method() === 'GET' && new URL(req.url()).pathname === '/api/tasks') {
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ tasks: updatedTasks }),
      })
    }
    // Defer to the setupApiMocks handler registered above — route.continue()
    // would instead bypass it and hit the real dev-server proxy.
    return route.fallback()
  })
}

// Fakes document.hidden/visibilityState and fires the visibilitychange event
// the app listens for, since Playwright has no built-in way to background a
// tab. `document.hidden` is redefined as a getter (not a plain value) so
// reads inside the page's polling code see the faked state on every check.
async function setDocumentHidden(page: import('@playwright/test').Page, hidden: boolean) {
  await page.evaluate(hidden => {
    Object.defineProperty(document, 'hidden', { configurable: true, get: () => hidden })
    document.dispatchEvent(new Event('visibilitychange'))
  }, hidden)
}

test.describe('BoardView auto-refresh', () => {
  test('silently picks up a task added elsewhere without showing the spinner', async ({ page }) => {
    await page.clock.install()
    await setupApiMocks(page)
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    await serveUpdatedTasksOnNextPoll(page)
    await page.clock.runFor(5000)

    await expect(page.locator('[data-lane="todo"] .card-title', { hasText: 'task-new' })).toBeVisible()
    await expect(page.locator('.board-view .center')).not.toBeVisible()
  })

  test('pauses polling while the tab is hidden and refetches immediately on regaining visibility', async ({ page }) => {
    await page.clock.install()
    await setupApiMocks(page)
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    await serveUpdatedTasksOnNextPoll(page)
    await setDocumentHidden(page, true)

    await page.clock.runFor(5000)
    await expect(page.locator('[data-lane="todo"] .card-title', { hasText: 'task-new' })).not.toBeVisible()

    await setDocumentHidden(page, false)

    await expect(page.locator('[data-lane="todo"] .card-title', { hasText: 'task-new' })).toBeVisible()
  })

  test('pauses polling during an active drag and resumes after drop', async ({ page }) => {
    await page.clock.install()
    await setupApiMocks(page)
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    await serveUpdatedTasksOnNextPoll(page)

    const card = page.locator('[data-lane="backlog"] [role="listitem"]').first()
    await card.evaluate(el => el.dispatchEvent(new DragEvent('dragstart', { bubbles: true })))

    await page.clock.runFor(5000)
    await expect(page.locator('[data-lane="todo"] .card-title', { hasText: 'task-new' })).not.toBeVisible()

    await card.evaluate(el => el.dispatchEvent(new DragEvent('dragend', { bubbles: true })))
    await page.clock.runFor(5000)

    await expect(page.locator('[data-lane="todo"] .card-title', { hasText: 'task-new' })).toBeVisible()
  })

  test('a poll response for a board the user has since switched away from does not overwrite the new board', async ({ page }) => {
    await page.clock.install()
    await setupApiMocks(page, { boards: mockBoardsMulti, tasks: mockTasksMulti })
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    // Hold the default board's poll response open so it's still in flight
    // when the user switches boards below.
    let releasePoll: () => void = () => {}
    const pollGate = new Promise<void>(resolve => { releasePoll = resolve })
    await page.route('**/api/tasks*', async route => {
      const req = route.request()
      if (req.method() === 'GET' && new URL(req.url()).searchParams.get('board') === '') {
        await pollGate
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ tasks: mockTasksMulti.filter(t => !t.board) }),
        })
      }
      // Not the request being held — defer to the setupApiMocks handler
      // registered above (route.continue() would instead bypass it and hit
      // the real dev-server proxy).
      return route.fallback()
    })

    await page.clock.runFor(5000) // fires the poll tick; its fetch is now held open by pollGate

    await page.locator('.board-switcher').selectOption('proja')
    await expect(page.locator('[data-lane="triage"] .card-title', { hasText: 'proja-task' })).toBeVisible()

    const staleResponse = page.waitForResponse(
      res => res.url().includes('/api/tasks') && new URL(res.url()).searchParams.get('board') === '',
    )
    releasePoll()
    await staleResponse

    // The stale default-board response must not clobber the board the user
    // is now looking at.
    await expect(page.locator('[data-lane="triage"] .card-title', { hasText: 'proja-task' })).toBeVisible()
    await expect(page.locator('[data-lane="backlog"]')).not.toBeVisible()
  })
})

test.describe('ListView auto-refresh', () => {
  test.beforeEach(async ({ page }) => {
    await page.clock.install()
    await setupApiMocks(page)
    await page.goto('/')
    await page.getByRole('button', { name: 'List' }).click()
    await expect(page.locator('.list-view table tbody tr td:first-child').first()).toBeVisible()
  })

  test('silently picks up a task added elsewhere without showing the spinner', async ({ page }) => {
    await serveUpdatedTasksOnNextPoll(page)
    await page.clock.runFor(5000)

    await expect(page.locator('tbody').getByText('task-new')).toBeVisible()
    await expect(page.locator('.list-view .center')).not.toBeVisible()
  })

  test('pauses polling while the tab is hidden and refetches immediately on regaining visibility', async ({ page }) => {
    await serveUpdatedTasksOnNextPoll(page)
    await setDocumentHidden(page, true)

    await page.clock.runFor(5000)
    await expect(page.locator('tbody').getByText('task-new')).not.toBeVisible()

    await setDocumentHidden(page, false)

    await expect(page.locator('tbody').getByText('task-new')).toBeVisible()
  })
})

test.describe('TaskPage does not participate in polling', () => {
  test('an open task detail overlay is unaffected by a board poll tick', async ({ page }) => {
    await page.clock.install()
    await setupApiMocks(page)
    await page.goto('/')
    await expect(page.locator('[data-lane="backlog"]')).toBeVisible()

    await page.locator('[data-lane="backlog"] .card-title', { hasText: 'task-alpha' }).click()
    await expect(page.locator('.task-page-overlay')).toBeVisible()

    // A background task change happens while the overlay is open; the poll
    // should update the board behind it without touching the open overlay.
    await serveUpdatedTasksOnNextPoll(page)
    await page.clock.runFor(5000)

    await expect(page.locator('.task-page .task-name')).toHaveText('task-alpha')
  })
})
