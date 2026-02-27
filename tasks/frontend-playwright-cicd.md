---
name: frontend-playwright-cicd
description: Add a Playwright E2E test step to the CI workflow so tests run on every push.
lane: backlog
tags: frontend, svelte, testing, cicd
created-at: "2026-02-24"
created-by: Claude
parent: frontend-playwright-setup
---

# Goals

- Add a `e2e` job (or step) to the CI workflow that runs `npm run test:e2e` headlessly inside `web/`
- Install Playwright browsers as part of the CI setup step
- Upload the `playwright-report/` artifact on failure for debugging
