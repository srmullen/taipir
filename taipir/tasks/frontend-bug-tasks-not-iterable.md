---
name: frontend-bug-tasks-not-iterable
description: The frontend is not showing the tasks on the board and is displaying an error message.
board: main
lane: done
status: complete
tags: frontend, bug
created-at: 2026-02-24
created-by: srmullen
---

# Requirements

- Fix error on Board page. `tasks is not iterable` error.
- Tasks should display in their correct lane on the board. Currently they are not.
- Tests should be added to make sure this doesn't happen again (unit and/or integration)

# Child Tasks

| Task name                                    | Description                                                                        |
|----------------------------------------------|------------------------------------------------------------------------------------|
| `frontend-bug-tasks-not-iterable-fix`        | Fix listTasks() and align the Playwright mock with the real backend response shape |
| `frontend-bug-tasks-not-iterable-tests`      | Add regression tests ensuring the board renders tasks without errors               |

---

## Execution Report

**Date:** 2026-02-24

### Changes

- `web/src/lib/api/client.ts`: Fixed `listTasks()` to unwrap the `{ tasks: [...] }` envelope returned by the backend — changed `return res.json()` to `const data = await res.json(); return data.tasks as Task[]`, matching the existing pattern used by `getLanes()`.
- `web/tests/helpers/api.ts`: Aligned the Playwright mock for `GET /api/tasks` to return `{ tasks: filtered }` instead of a bare array, so tests now reflect the real backend response shape.
- `web/tests/board-view.test.ts`: Added two regression tests — one asserting no `.error-banner` is rendered on successful load, and one asserting the correct number of task cards per lane.

### Decisions & Trade-offs

- Fixed the frontend client rather than the backend because the backend's wrapped response (`{ tasks: [...] }`) is consistent with how `GET /api/lanes` returns `{ lanes: [...] }` — the pattern is intentional. The client was simply missing the unwrap step.
- No unit test runner (Vitest/Jest) is present in the project, so regression tests were added as Playwright E2E tests alongside existing tests.
