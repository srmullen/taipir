import type { Board, Project, Task, CreateTaskRequest, UpdateTaskRequest, PatchTaskRequest, TaskListFilters, User, CreateUserRequest, PatchUserRequest, UserBundle, LaneWorkflow } from './types'

async function checkResponse(res: Response): Promise<Response> {
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error ?? `HTTP ${res.status}`)
  }
  return res
}

export async function getProject(): Promise<Project> {
  const res = await checkResponse(await fetch('/api/project'))
  return res.json()
}

export async function getBoards(): Promise<Board[]> {
  const res = await checkResponse(await fetch('/api/boards'))
  return res.json()
}

export async function listTasks(filters?: TaskListFilters): Promise<Task[]> {
  const params = new URLSearchParams()
  if (filters) {
    for (const [key, value] of Object.entries(filters)) {
      if (value !== undefined && value !== false) {
        params.set(key, String(value))
      }
    }
  }
  const query = params.toString()
  const url = query ? `/api/tasks?${query}` : '/api/tasks'
  const res = await checkResponse(await fetch(url))
  const data = await res.json()
  return data.tasks as Task[]
}

export async function getTask(name: string): Promise<Task> {
  const res = await checkResponse(await fetch(`/api/tasks/${encodeURIComponent(name)}`))
  return res.json()
}

export async function createTask(req: CreateTaskRequest): Promise<Task> {
  const res = await checkResponse(await fetch('/api/tasks', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  }))
  return res.json()
}

export async function updateTask(name: string, req: UpdateTaskRequest): Promise<Task> {
  const res = await checkResponse(await fetch(`/api/tasks/${encodeURIComponent(name)}`, {
    method: 'PUT',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  }))
  return res.json()
}

export async function patchTask(name: string, patch: PatchTaskRequest): Promise<Task> {
  const res = await checkResponse(await fetch(`/api/tasks/${encodeURIComponent(name)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(patch),
  }))
  return res.json()
}

export async function deleteTask(name: string): Promise<void> {
  await checkResponse(await fetch(`/api/tasks/${encodeURIComponent(name)}`, {
    method: 'DELETE',
  }))
}

export async function listUsers(): Promise<User[]> {
  const res = await checkResponse(await fetch('/api/users'))
  const data = await res.json()
  return data.users as User[]
}

export async function getUser(name: string): Promise<User> {
  const res = await checkResponse(await fetch(`/api/users/${encodeURIComponent(name)}`))
  return res.json()
}

export async function createUser(req: CreateUserRequest): Promise<User> {
  const res = await checkResponse(await fetch('/api/users', {
    method: 'POST',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(req),
  }))
  return res.json()
}

export async function patchUser(name: string, patch: PatchUserRequest): Promise<User> {
  const res = await checkResponse(await fetch(`/api/users/${encodeURIComponent(name)}`, {
    method: 'PATCH',
    headers: { 'Content-Type': 'application/json' },
    body: JSON.stringify(patch),
  }))
  return res.json()
}

export async function getUserBundle(name: string): Promise<UserBundle> {
  const res = await checkResponse(await fetch(`/api/users/${encodeURIComponent(name)}/bundle`))
  return res.json()
}

// `board` is required by the endpoint: a lane only exists on a board.
export async function getLaneWorkflow(lane: string, board: string): Promise<LaneWorkflow> {
  const params = new URLSearchParams({ board })
  const url = `/api/lanes/${encodeURIComponent(lane)}/workflow?${params}`
  const res = await checkResponse(await fetch(url))
  return res.json()
}
