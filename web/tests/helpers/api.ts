import type { Page } from '@playwright/test'
import type { Board, Task, User } from '../../src/lib/api/types'
import { splitCSV } from '../../src/lib/task-fields'
import { mockTasks, mockBoards, mockUsers, mockUserBundles } from '../fixtures/tasks'

interface MockOptions {
  tasks?: Task[]
  boards?: Board[]
  users?: User[]
  userBundles?: Record<string, { name: string }[]>
  // Lane workflow bodies keyed by board name then lane name. A lane the
  // board has but with no entry here mocks an empty Lane file (200 with
  // empty content); a lane the board doesn't have mocks a 404.
  laneWorkflows?: Record<string, Record<string, string>>
}

export async function setupApiMocks(page: Page, opts: MockOptions = {}) {
  // A mutable per-test copy: PATCH/PUT persist into it so a subsequent GET
  // (e.g. a board refetch after editing a task's lane) reflects the change.
  const tasks = [...(opts.tasks ?? mockTasks)]
  const boards = opts.boards ?? mockBoards
  const users = [...(opts.users ?? mockUsers)]
  const userBundles = opts.userBundles ?? mockUserBundles
  const laneWorkflows = opts.laneWorkflows ?? {}

  await page.route(/\/api\//, async route => {
    const url = new URL(route.request().url())
    const method = route.request().method()
    const { pathname } = url

    if (pathname === '/api/boards') {
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify(boards),
      })
    }

    if (pathname === '/api/users') {
      if (method === 'GET') {
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ users }),
        })
      }
      if (method === 'POST') {
        const body = JSON.parse(route.request().postData() ?? '{}')
        const newUser: User = {
          name: body.name,
          kind: body.kind,
          description: body.description,
          created_at: body.created_at || '2026-01-01',
          created_by: body.created_by || 'tester',
        }
        users.push(newUser)
        return route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify(newUser),
        })
      }
    }

    if (pathname.startsWith('/api/users/')) {
      const rest = pathname.slice('/api/users/'.length)
      if (rest.endsWith('/bundle') && method === 'GET') {
        const name = decodeURIComponent(rest.slice(0, -'/bundle'.length))
        const u = users.find(u => u.name === name)
        if (!u) return route.fulfill({ status: 404, body: JSON.stringify({ error: 'not found' }) })
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ name: u.name, kind: u.kind, description: u.description, skills: userBundles[name] ?? [] }),
        })
      }

      const name = decodeURIComponent(rest)
      if (method === 'GET') {
        const u = users.find(u => u.name === name)
        if (u) {
          return route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify(u),
          })
        }
        return route.fulfill({ status: 404, body: JSON.stringify({ error: 'not found' }) })
      }
      if (method === 'PATCH') {
        const idx = users.findIndex(u => u.name === name)
        const body = JSON.parse(route.request().postData() ?? '{}')
        const merged: User = { ...(idx !== -1 ? users[idx] : { name, kind: 'human' }) }
        for (const [key, value] of Object.entries(body)) {
          if (value === null) delete (merged as any)[key]
          else (merged as any)[key] = value
        }
        if (idx !== -1) users[idx] = merged
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify(merged),
        })
      }
    }

    if (pathname === '/api/tasks') {
      if (method === 'GET') {
        const laneParam = url.searchParams.get('lane')
        const assignedParam = url.searchParams.get('assigned')
        const priorityParam = url.searchParams.get('priority')
        const statusParam = url.searchParams.get('status')
        const tagsParam = url.searchParams.get('tags')
        let filtered = tasks
        if (laneParam) filtered = filtered.filter(t => t.lane === laneParam)
        if (assignedParam) filtered = filtered.filter(t => t.assigned_to === assignedParam)
        if (priorityParam) filtered = filtered.filter(t => t.priority === priorityParam)
        if (statusParam) filtered = filtered.filter(t => t.status === statusParam)
        if (tagsParam) {
          // OR-match, case-insensitive — mirrors pkg/task/filter.go's matchesAnyTag.
          const selected = splitCSV(tagsParam).map(t => t.toLowerCase())
          filtered = filtered.filter(t => splitCSV(t.tags).some(tag => selected.includes(tag.toLowerCase())))
        }
        // Mirrors the backend: an omitted or empty ?board= means no board
        // filter (every task); a named board scopes results to it.
        const boardParam = url.searchParams.get('board')
        if (boardParam) filtered = filtered.filter(t => t.board === boardParam)
        // Mirrors the backend's unassigned filter: a task is on a column
        // only when its board has a lane of its lane's name.
        if (url.searchParams.get('unassigned') === 'true') {
          filtered = filtered.filter(t =>
            !boards.some(b => b.name === t.board && b.lanes.some(l => l.name === t.lane)))
        }
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify({ tasks: filtered }),
        })
      }
      if (method === 'POST') {
        const body = JSON.parse(route.request().postData() ?? '{}')
        const newTask: Task = { ...tasks[0], ...body }
        tasks.push(newTask)
        return route.fulfill({
          status: 201,
          contentType: 'application/json',
          body: JSON.stringify(newTask),
        })
      }
    }

    if (pathname.startsWith('/api/tasks/')) {
      const name = decodeURIComponent(pathname.slice('/api/tasks/'.length))
      if (method === 'GET') {
        const task = tasks.find(t => t.name === name)
        if (task) {
          return route.fulfill({
            status: 200,
            contentType: 'application/json',
            body: JSON.stringify(task),
          })
        }
        return route.fulfill({ status: 404, body: JSON.stringify({ error: 'not found' }) })
      }
      if (method === 'DELETE') {
        return route.fulfill({ status: 204 })
      }
      if (method === 'PATCH' || method === 'PUT') {
        const idx = tasks.findIndex(t => t.name === name)
        const body = JSON.parse(route.request().postData() ?? '{}')
        const merged = { ...(idx !== -1 ? tasks[idx] : tasks[0]), ...body }
        if (idx !== -1) tasks[idx] = merged
        return route.fulfill({
          status: 200,
          contentType: 'application/json',
          body: JSON.stringify(merged),
        })
      }
    }

    if (pathname.startsWith('/api/lanes/') && pathname.endsWith('/workflow') && method === 'GET') {
      const lane = decodeURIComponent(pathname.slice('/api/lanes/'.length, -'/workflow'.length))
      // Mirrors the backend: board is required, a lane the board doesn't
      // have is a 404, and an empty Lane file is a 200 with empty content.
      const boardParam = url.searchParams.get('board')
      if (!boardParam) {
        return route.fulfill({ status: 400, body: JSON.stringify({ error: 'board is required' }) })
      }
      const exists = boards.find(b => b.name === boardParam)?.lanes.some(l => l.name === lane)
      if (!exists) {
        return route.fulfill({ status: 404, body: JSON.stringify({ error: 'lane not found' }) })
      }
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ lane, board: boardParam, content: laneWorkflows[boardParam]?.[lane] ?? '' }),
      })
    }

    return route.continue()
  })
}
