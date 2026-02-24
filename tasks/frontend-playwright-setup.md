---
name: frontend-playwright-setup
description: Setup playwright for browser automation
lane: todo
tags: frontend, svelte, testing
created-at: 2026-02-24
created-by: srmullen
---

# Task

AI coding agents need to be able to interact and debug the frontend. Need to have frontend integration tests. May want to have playwright tests integrated into the cicd pipeline (backlog task).

# Goals

- Initial setup of playwright.
- Write tests for frontend as it is currently.
- If tests uncover errors then create tasks to fix the errors.

# Child Tasks

| Task name                              | Description                                                      |
|----------------------------------------|------------------------------------------------------------------|
| `frontend-playwright-install`          | Install @playwright/test, write config, add npm scripts, smoke test |
| `frontend-playwright-mocks`            | Shared mock data fixtures and API route-interception helpers     |
| `frontend-playwright-shell-tests`      | App shell tests: page load, view toggle, Escape key, new-task button |
| `frontend-playwright-list-tests`       | ListView tests: task rows, lane/text filters, detail panel open  |
| `frontend-playwright-board-tests`      | BoardView tests: columns, card placement, drag-and-drop PATCH    |
| `frontend-playwright-form-tests`       | TaskDetail + TaskForm tests: detail data, edit, delete, validation |
