---
name: frontend-bug-tasks-not-iterable
description: The frontend is not showing the tasks on the board and is displaying an error message.
lane: todo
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
