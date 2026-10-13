---
name: frontend-api-client
description: TypeScript API client module wrapping all taipir REST endpoints with typed request/response shapes.
board: main
lane: done
status: complete
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
depends-on: frontend-scaffold
---

# Goals

- Define TypeScript types mirroring the server's `TaskResponse`, `CreateRequest`, and `PatchRequest` shapes
- Implement a typed function for every API endpoint
- Export everything from `web/src/lib/api/index.ts`

# Implementation

Create `web/src/lib/api/types.ts`:

```ts
export interface Task {
  name: string
  description?: string
  lane: string
  status?: string
  tags?: string
  created_at?: string
  created_by?: string
  assigned_to?: string
  priority?: string
  estimate?: string
  due_date?: string
  updated_at?: string
  parent?: string
  depends_on?: string
  related?: string
  file_path?: string
  body?: string
}

export interface CreateTaskRequest {
  name: string
  lane: string
  description?: string
  status?: string
  tags?: string
  created_at?: string
  created_by?: string
  assigned_to?: string
  priority?: string
  estimate?: string
  due_date?: string
  parent?: string
  depends_on?: string
  related?: string
  body?: string
}

export type UpdateTaskRequest = CreateTaskRequest

export interface PatchTaskRequest {
  description?: string | null
  lane?: string | null
  status?: string | null
  tags?: string | null
  assigned_to?: string | null
  priority?: string | null
  estimate?: string | null
  due_date?: string | null
  updated_at?: string | null
  parent?: string | null
  depends_on?: string | null
  related?: string | null
  body?: string | null
}

export interface TaskListFilters {
  lane?: string
  status?: string
  assigned?: string
  tags?: string
  priority?: string
  parent?: string
}
```

Create `web/src/lib/api/client.ts`. All functions use the Fetch API. Throw an `Error` with the server's error message on non-2xx responses.

```ts
import type { Task, CreateTaskRequest, UpdateTaskRequest, PatchTaskRequest, TaskListFilters } from './types'

async function checkResponse(res: Response): Promise<Response> {
  if (!res.ok) {
    const body = await res.json().catch(() => ({}))
    throw new Error(body.error ?? `HTTP ${res.status}`)
  }
  return res
}

export async function getLanes(): Promise<string[]> { ... }         // GET /api/lanes → { lanes: string[] }
export async function listTasks(filters?: TaskListFilters): Promise<Task[]> { ... }  // GET /api/tasks
export async function getTask(name: string): Promise<Task> { ... }  // GET /api/tasks/{name}
export async function createTask(req: CreateTaskRequest): Promise<Task> { ... }  // POST /api/tasks
export async function updateTask(name: string, req: UpdateTaskRequest): Promise<Task> { ... }  // PUT /api/tasks/{name}
export async function patchTask(name: string, patch: PatchTaskRequest): Promise<Task> { ... }  // PATCH /api/tasks/{name}
export async function deleteTask(name: string): Promise<void> { ... }  // DELETE /api/tasks/{name}
```

`listTasks` should serialize `filters` as URL query params (skip undefined values).

Export all from `web/src/lib/api/index.ts`:
```ts
export * from './types'
export * from './client'
```

# Acceptance Criteria

- `web/src/lib/api/types.ts` compiles with `tsc --noEmit` without errors
- `web/src/lib/api/client.ts` compiles without errors
- `getLanes()` returns `string[]`
- `listTasks({ lane: 'todo' })` appends `?lane=todo` to the request URL
- `createTask` sends a `POST` with `Content-Type: application/json`
- `deleteTask` sends `DELETE` and returns `void` on 204
- Non-2xx responses cause the function to throw an `Error` with a message from the response body
