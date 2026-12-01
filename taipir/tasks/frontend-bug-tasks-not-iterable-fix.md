---
name: frontend-bug-tasks-not-iterable-fix
description: "Fix listTasks() API client to unwrap the { tasks: [...] } envelope returned by the backend"
board: main
lane: done
status: complete
tags: frontend, bug
created-at: 2026-02-24
created-by: Claude
parent: frontend-bug-tasks-not-iterable
---

# Goals

- Fix `listTasks()` in `web/src/lib/api/client.ts` so it correctly extracts the array from the `{ "tasks": [...] }` response the backend sends
- Update the Playwright API mock in `web/tests/helpers/api.ts` so it returns `{ tasks: [...] }` instead of a bare array, matching the real backend

# Implementation

## Root cause

`pkg/server/handlers.go:75` writes a wrapped response:

```go
writeJSON(w, http.StatusOK, map[string][]TaskResponse{"tasks": responses})
// → { "tasks": [ {...}, {...} ] }
```

`getLanes()` in `client.ts` already handles its equivalent pattern correctly:

```typescript
const data = await res.json()
return data.lanes as string[]
```

`listTasks()` does not — it returns the raw JSON object:

```typescript
return res.json()  // returns { tasks: [...] }, not Task[]
```

When `BoardView.svelte` passes this object to `groupByLane()`, the `for...of tasks` loop throws `tasks is not iterable`.

The Playwright mock at `web/tests/helpers/api.ts:41` returns a bare array (`JSON.stringify(filtered)`), which is why existing tests pass — they never hit the real bug.

## Changes

### 1. `web/src/lib/api/client.ts` — fix `listTasks()`

Replace the single `return res.json()` line with the same unwrapping pattern used by `getLanes()`:

```typescript
export async function listTasks(filters?: TaskListFilters): Promise<Task[]> {
  // ... (URL building unchanged) ...
  const res = await checkResponse(await fetch(url))
  const data = await res.json()
  return data.tasks as Task[]
}
```

### 2. `web/tests/helpers/api.ts` — align mock with real API

Change the GET `/api/tasks` response body from a bare array to the wrapped shape:

```typescript
// Before
body: JSON.stringify(filtered),

// After
body: JSON.stringify({ tasks: filtered }),
```

No other mock routes need changing — only `GET /api/tasks` was wrong.

# Acceptance Criteria

- `listTasks()` returns a `Task[]` (not an object) when the backend sends `{ "tasks": [...] }`
- The Board page renders task cards without throwing an error when the real backend is running
- All existing Playwright tests (`npm run test` or equivalent) continue to pass after the mock is corrected
- No TypeScript compile errors (`npm run build` or `tsc --noEmit` succeeds)
