---
name: frontend-scaffold
description: Initialize the Svelte+Vite project in web/, configure dev proxy to the taipir server, establish project structure.
board: main
lane: done
status: complete
tags: frontend, svelte
created-at: 2026-02-24
created-by: Claude
parent: frontend
---

# Goals

- Create a `web/` directory at the repo root containing a Svelte+Vite app
- Configure Vite dev server to proxy `/api` and `/health` to `http://localhost:8080`
- Establish folder structure for components, stores, and the API client module
- Confirm that `npm run dev` brings up a working blank app that can reach the taipir server

# Implementation

Run the Svelte+Vite scaffolding from the repo root:

```bash
npm create vite@latest web -- --template svelte-ts
cd web && npm install
```

**Folder structure to establish inside `web/src/`:**

```
web/src/
  lib/
    api/          ← API client (built in frontend-api-client)
    components/   ← Shared components (built in frontend-shared-components)
    stores/       ← Svelte stores for reactive state
  routes/         ← Top-level view components (list, board)
  App.svelte      ← Root component (shell built in frontend-app-shell)
  main.ts         ← Entry point
```

**Vite proxy config** (`web/vite.config.ts`):

```ts
import { defineConfig } from 'vite'
import { svelte } from '@sveltejs/vite-plugin-svelte'

export default defineConfig({
  plugins: [svelte()],
  server: {
    proxy: {
      '/api': 'http://localhost:8080',
      '/health': 'http://localhost:8080',
    },
  },
})
```

Add a root-level note in `web/README.md` documenting:
- `npm run dev` — start dev server (requires `taipir server` running on :8080)
- `npm run build` — production build to `web/dist/`

# Acceptance Criteria

- `web/` directory exists and contains a valid Svelte+Vite project
- `npm run dev` (inside `web/`) starts without errors
- `npm run build` completes without errors
- Vite config proxies `/api/*` to `http://localhost:8080`
- `web/src/lib/api/`, `web/src/lib/components/`, `web/src/lib/stores/` directories exist (can be empty)
