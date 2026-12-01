---
name: frontend-playwright-install
description: Install @playwright/test, write playwright.config.ts, add npm scripts, and confirm a smoke test runs headlessly.
board: main
lane: done
status: complete
tags: frontend, svelte, testing
created-at: 2026-02-24
created-by: Claude
parent: frontend-playwright-setup
---

# Goals

- Install `@playwright/test` (and its browsers) as a dev dependency in `web/`
- Add `playwright.config.ts` at `web/playwright.config.ts` with sensible defaults for the Vite dev server
- Add `test:e2e` and `test:e2e:ui` npm scripts to `web/package.json`
- Create `web/tests/` as the home for all Playwright test files
- Write a single smoke test that verifies the page loads and shows the app title
- Confirm `npm run test:e2e` exits 0 in headless mode

# Implementation

**Install**

```bash
cd web
npm install --save-dev @playwright/test
npx playwright install chromium  # chromium is enough for CI; add firefox/webkit later if needed
```

**`web/playwright.config.ts`**

```ts
import { defineConfig, devices } from '@playwright/test'

export default defineConfig({
  testDir: './tests',
  fullyParallel: true,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 2 : 0,
  workers: process.env.CI ? 1 : undefined,
  reporter: 'html',
  use: {
    baseURL: 'http://localhost:5173',
    trace: 'on-first-retry',
  },
  projects: [
    {
      name: 'chromium',
      use: { ...devices['Desktop Chrome'] },
    },
  ],
  webServer: {
    command: 'npm run dev',
    url: 'http://localhost:5173',
    reuseExistingServer: !process.env.CI,
  },
})
```

The `webServer` block starts `vite dev` automatically before tests run, so no manual server startup is required.

**`web/package.json` scripts** (add alongside existing scripts):

```json
"test:e2e": "playwright test",
"test:e2e:ui": "playwright test --ui"
```

**`web/tests/smoke.test.ts`**

```ts
import { test, expect } from '@playwright/test'

test('app loads and shows header', async ({ page }) => {
  // Route all API calls to empty stubs so no running taipir server is needed
  await page.route('/api/**', route => route.fulfill({ status: 200, body: '[]' }))
  await page.route('/health', route => route.fulfill({ status: 200, body: 'ok' }))

  await page.goto('/')
  await expect(page.locator('header')).toBeVisible()
})
```

**`.gitignore` additions** — add to `web/.gitignore` (or repo root `.gitignore`):

```
test-results/
playwright-report/
```

# Acceptance Criteria

- `npm install` inside `web/` succeeds with no peer-dependency errors
- `npx playwright install chromium` succeeds
- `web/playwright.config.ts` exists and is valid TypeScript (no tsc errors)
- `npm run test:e2e` runs the smoke test and exits 0 in headless Chromium
- `web/tests/` directory exists and contains `smoke.test.ts`
- `test-results/` and `playwright-report/` are gitignored
