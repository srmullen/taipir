---
name: frontend-bug-tasks-not-iterable-tests
description: Add regression tests ensuring listTasks() unwraps the envelope and the board renders tasks correctly
board: main
lane: done
status: complete
tags: frontend, bug, testing
created-at: 2026-02-24
created-by: Claude
parent: frontend-bug-tasks-not-iterable
depends-on: frontend-bug-tasks-not-iterable-fix
---

# Goals

- Add a Playwright test that asserts task cards appear on the board when the API returns tasks
- Add a Playwright test that asserts the board does not show an error when tasks are present
- Optionally add a unit test (if a unit test setup exists) that verifies `listTasks()` returns a plain array when given a `{ tasks: [...] }` response body

# Implementation

## Context

The bug (`tasks is not iterable`) was caused by the frontend iterating over an object instead of an array. The existing board-view tests passed because the mock returned a bare array, which diverged from the real API shape. After `frontend-bug-tasks-not-iterable-fix` aligns the mock, the existing tests validate the corrected behavior. This task adds explicit regression coverage.

## Where to add tests

Tests live in `web/tests/`. Existing relevant files:
- `web/tests/board-view.test.ts` — Playwright E2E tests for the board
- `web/tests/helpers/api.ts` — mock setup (already fixed by the fix subtask)
- `web/tests/fixtures/tasks.ts` — mock task data

## New test cases for `web/tests/board-view.test.ts`

Add two test cases inside the existing `test.describe` block (or at top level if the file uses standalone `test()` calls):

### Test 1 — board renders cards, no error banner

```typescript
test('displays task cards for each task in mockTasks', async ({ page }) => {
  // The beforeEach hook sets up mocks and loads the page.
  // mockTasks has tasks in 'backlog' and 'in-progress' lanes (see fixtures/tasks.ts).
  await expect(page.locator('[data-lane="backlog"] [role="listitem"]')).toHaveCount(
    mockTasks.filter(t => t.lane === 'backlog').length
  )
  await expect(page.locator('[data-lane="in-progress"] [role="listitem"]')).toHaveCount(
    mockTasks.filter(t => t.lane === 'in-progress').length
  )
})
```

### Test 2 — no error message is shown when tasks load successfully

```typescript
test('does not show an error when tasks load successfully', async ({ page }) => {
  await expect(page.locator('.error')).not.toBeVisible()
  // Or whatever selector the BoardView uses for its error state — check BoardView.svelte
})
```

Inspect `web/src/routes/BoardView.svelte` for the exact error element selector before writing the test.

## Optional unit test

If the project has a Vitest (or similar) unit test setup, add a test in a new file `web/tests/unit/client.test.ts`:

```typescript
import { describe, it, expect, vi, beforeEach } from 'vitest'
import { listTasks } from '../../src/lib/api/client'

describe('listTasks', () => {
  it('extracts the tasks array from the envelope response', async () => {
    const mockTasks = [{ name: 'task-a', lane: 'backlog' }]
    global.fetch = vi.fn().mockResolvedValue({
      ok: true,
      json: async () => ({ tasks: mockTasks }),
    })
    const result = await listTasks()
    expect(Array.isArray(result)).toBe(true)
    expect(result).toEqual(mockTasks)
  })
})
```

Only create the unit test file if a test runner is already configured (check `package.json` for a `vitest` or `jest` dependency).

# Acceptance Criteria

- The two new Playwright board-view tests pass when running the test suite
- No existing tests regress
- If a unit test was added, it passes
- Running `npm run test` (or the project's test command) reports zero failures
