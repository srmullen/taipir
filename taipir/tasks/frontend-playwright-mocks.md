---
name: frontend-playwright-mocks
description: Shared Playwright mock data fixtures and API route-interception helpers used by all test suites.
board: main
lane: done
status: complete
tags: frontend, svelte, testing
created-at: 2026-02-24
created-by: Claude
parent: frontend-playwright-setup
depends-on: frontend-playwright-install
---

# Goals

- Create `web/tests/fixtures/tasks.ts` with a small set of realistic mock `Task` objects covering different lanes, priorities, and statuses
- Create `web/tests/helpers/api.ts` with a reusable function that intercepts all taipir API routes and responds with the mock data
- Export everything from `web/tests/helpers/index.ts` so tests can import from one place

# Implementation

**`web/tests/fixtures/tasks.ts`**

Import the `Task` type from the API client and export an array of mock tasks that exercises multiple lanes, priorities, and states.

```ts
import type { Task } from '../../src/lib/api/types'

export const mockTasks: Task[] = [
  {
    name: 'task-alpha',
    description: 'First backlog item',
    lane: 'backlog',
    status: 'open',
    priority: 'low',
    'assigned-to': '',
    tags: ['infra'],
    'created-at': '2026-01-01',
    'created-by': 'alice',
    parent: '',
    'depends-on': [],
    related: [],
    body: '# Task Alpha\n\nSome body text.',
  },
  {
    name: 'task-beta',
    description: 'In progress item',
    lane: 'in-progress',
    status: 'open',
    priority: 'high',
    'assigned-to': 'bob',
    tags: ['feature'],
    'created-at': '2026-01-02',
    'created-by': 'bob',
    parent: '',
    'depends-on': [],
    related: ['task-alpha'],
    body: '# Task Beta\n\nDepends on alpha.',
  },
  {
    name: 'task-gamma',
    description: 'Completed task',
    lane: 'done',
    status: 'complete',
    priority: 'medium',
    'assigned-to': 'alice',
    tags: [],
    'created-at': '2026-01-03',
    'created-by': 'alice',
    parent: '',
    'depends-on': [],
    related: [],
    body: '# Task Gamma\n\nAll done.',
  },
]

export const mockLanes = ['backlog', 'todo', 'in-progress', 'review', 'done', 'cancelled']
```

**`web/tests/helpers/api.ts`**

Expose a `setupApiMocks` function that accepts a `Page` and optional overrides, then registers `page.route()` handlers for every API endpoint the app uses.

```ts
import type { Page } from '@playwright/test'
import { mockTasks, mockLanes } from '../fixtures/tasks'
import type { Task } from '../../src/lib/api/types'

interface MockOptions {
  tasks?: Task[]
  lanes?: string[]
}

export async function setupApiMocks(page: Page, opts: MockOptions = {}) {
  const tasks = opts.tasks ?? mockTasks
  const lanes = opts.lanes ?? mockLanes

  await page.route('/api/lanes', route =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(lanes) }),
  )

  await page.route('/api/tasks', route =>
    route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(tasks) }),
  )

  await page.route('/api/tasks/**', async route => {
    const url = route.request().url()
    const method = route.request().method()
    const name = url.split('/api/tasks/')[1]

    if (method === 'GET') {
      const task = tasks.find(t => t.name === name)
      if (task) {
        await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(task) })
      } else {
        await route.fulfill({ status: 404, body: JSON.stringify({ error: 'not found' }) })
      }
    } else if (method === 'DELETE') {
      await route.fulfill({ status: 204 })
    } else if (method === 'PATCH' || method === 'PUT') {
      const task = tasks.find(t => t.name === name) ?? tasks[0]
      await route.fulfill({ status: 200, contentType: 'application/json', body: JSON.stringify(task) })
    } else {
      await route.continue()
    }
  })

  await page.route('/api/tasks', async route => {
    if (route.request().method() === 'POST') {
      const body = JSON.parse(route.request().postData() ?? '{}')
      const newTask: Task = { ...mockTasks[0], ...body, name: body.name ?? 'new-task' }
      await route.fulfill({ status: 201, contentType: 'application/json', body: JSON.stringify(newTask) })
    }
  }, { times: 1 }) // POST handler — registered last; Playwright uses first matching route, so register GET first

  await page.route('/health', route => route.fulfill({ status: 200, body: 'ok' }))
}
```

> **Note on route ordering**: Playwright matches routes in registration order (last registered, first matched for `page.route`). Register the specific `/api/tasks/**` handler before the wildcard `/api/tasks` GET handler, or use explicit method checks inside a single handler.

**`web/tests/helpers/index.ts`**

```ts
export { setupApiMocks } from './api'
```

# Acceptance Criteria

- `web/tests/fixtures/tasks.ts` exports `mockTasks` (array of ≥3 tasks spanning ≥2 lanes) and `mockLanes`
- `web/tests/helpers/api.ts` exports `setupApiMocks(page, opts?)`
- Calling `setupApiMocks(page)` in a test then navigating to `/` does not result in any unhandled network requests to `/api/**`
- TypeScript compiles the helpers without errors (`npx tsc --noEmit` inside `web/`)
- `npm run test:e2e` still passes the smoke test from `frontend-playwright-install`
