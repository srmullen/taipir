---
name: frontend-dark-mode
description: Add dark mode support using the CSS variables already wired in app.css
lane: backlog
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
---

# Goals

- Extend `app.css` CSS variables with dark-mode values under `@media (prefers-color-scheme: dark)`
- Add a manual toggle button in the app header to override the system preference
- Persist the user's choice to `localStorage`
- Ensure all components (cards, panels, modals, badges, buttons) render correctly in both modes
