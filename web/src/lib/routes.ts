// Path-building helpers for the client-side router (docs/adr/0024). Centralizing
// these keeps the URL scheme in one place instead of ad hoc template strings
// scattered across route components.
import type { Task } from './api'

// Sentinel for List view's "All boards" aggregate — not a real board name,
// never sent to the API as a `board` filter (see ListView's currentFilters).
export const ALL_BOARDS = '__all__'

// '' means no board selected: '/' for the Board view (which lands on the
// first board — see BoardRoute) and '/list' for the List view (every task).
export function boardViewPath(board: string): string {
  return board ? `/b/${encodeURIComponent(board)}` : '/'
}

export function listViewPath(board: string): string {
  if (board === ALL_BOARDS) return '/all/list'
  return board ? `/b/${encodeURIComponent(board)}/list` : '/list'
}

export function taskPath(name: string): string {
  return `/tasks/${encodeURIComponent(name)}`
}

export const TASK_CREATE_PATH = '/tasks/new'

export const USERS_PATH = '/users'
export const USER_CREATE_PATH = '/users/new'

export function userViewPath(name: string): string {
  return `/users/${encodeURIComponent(name)}`
}

export function userEditPath(name: string): string {
  return `/users/${encodeURIComponent(name)}/edit`
}

export interface ListQuery {
  lane?: string
  status?: string
  assigned?: string
  priority?: string
  tags?: string
  sort?: string
  dir?: 'asc' | 'desc'
}

// Builds a `?...` query string (or '' if empty) for a List route from its
// filter/sort state. Board is deliberately excluded — it's a path segment
// (see listViewPath), not a query param.
export function buildListQuery(q: ListQuery): string {
  const params = new URLSearchParams()
  if (q.lane) params.set('lane', q.lane)
  if (q.status) params.set('status', q.status)
  if (q.assigned) params.set('assigned', q.assigned)
  if (q.priority) params.set('priority', q.priority)
  if (q.tags) params.set('tags', q.tags)
  if (q.sort) params.set('sort', q.sort)
  if (q.dir) params.set('dir', q.dir)
  const s = params.toString()
  return s ? `?${s}` : ''
}

export function parseListQuery(search: string): ListQuery {
  const params = new URLSearchParams(search)
  const q: ListQuery = {}
  const lane = params.get('lane'); if (lane) q.lane = lane
  const status = params.get('status'); if (status) q.status = status
  const assigned = params.get('assigned'); if (assigned) q.assigned = assigned
  const priority = params.get('priority'); if (priority) q.priority = priority
  const tags = params.get('tags'); if (tags) q.tags = tags
  const sort = params.get('sort'); if (sort) q.sort = sort
  const dir = params.get('dir'); if (dir === 'asc' || dir === 'desc') q.dir = dir
  return q
}

export type SortState = { col: keyof Task; asc: boolean }

// Tracks whether the app has navigated within itself at least once, so a
// detail page's Close/Escape can tell a same-tab "opened from elsewhere in
// the app" from a deep link or hard refresh landing directly on it — the
// latter has nothing meaningful to go back to (ADR-0024). `history.length`
// looks like it would answer this directly, but it doesn't: the browser (and
// Playwright) can already carry more than one entry — an `about:blank`
// predecessor, most commonly — before the app has navigated anywhere on its
// own, so it can't distinguish the two cases. Driven by AppShell's location
// effect: the first location it sees is the initial load, not a navigation.
let sawFirstLocation = false
let navigatedWithinApp = false

export function noteLocationForHistoryTracking() {
  if (!sawFirstLocation) {
    sawFirstLocation = true
    return
  }
  navigatedWithinApp = true
}

export function hasNavigatedWithinApp(): boolean {
  return navigatedWithinApp
}
