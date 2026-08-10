import type { Page } from '@playwright/test'
import type { Board, Task, User } from '../../src/lib/api/types'
import { splitCSV } from '../../src/lib/task-fields'
import { mockTasks, mockBoards, mockUsers } from '../fixtures/tasks'

interface MockOptions {
  tasks?: Task[]
  boards?: Board[]
  users?: User[]
}

export async function setupApiMocks(page: Page, opts: MockOptions = {}) {
  // A mutable per-test copy: PATCH/PUT persist into it so a subsequent GET
  // (e.g. a board refetch after editing a task's lane) reflects the change.
  const tasks = [...(opts.tasks ?? mockTasks)]
  const boards = opts.boards ?? mockBoards
  const users = opts.users ?? mockUsers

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

    if (pathname === '/api/users' && method === 'GET') {
      return route.fulfill({
        status: 200,
        contentType: 'application/json',
        body: JSON.stringify({ users }),
      })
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
        // Mirrors the backend: an explicit ?board= (even empty, meaning the
        // default board) scopes results; the param being absent doesn't.
        if (url.searchParams.has('board')) {
          const boardParam = url.searchParams.get('board') ?? ''
          filtered = filtered.filter(t => (t.board ?? '') === boardParam)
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

    return route.continue()
  })
}
