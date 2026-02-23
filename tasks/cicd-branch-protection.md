---
name: cicd-branch-protection
description: Configure GitHub branch protection rules so CI must pass before merging to main
lane: todo
tags: cicd
created-at: 2026-02-23
created-by: Claude
parent: cicd-planning
depends-on: cicd-ci-workflow
---

# Goals

- Enable branch protection on `main` so no one can push or merge without passing CI
- Require pull requests (no direct pushes to `main`)
- Document the configuration steps so any repo admin can set it up or re-apply it

# Implementation

Branch protection is configured through the GitHub web UI (or the GitHub CLI). There
is no file to commit, but we should document the required settings so they can be
reproduced.

## Settings to apply on `main`

Navigate to: **Settings → Branches → Add branch protection rule** for `main`.

Enable the following:

| Setting | Value |
|---------|-------|
| Require a pull request before merging | ✅ |
| Required approvals | 1 (adjust to team size) |
| Require status checks to pass before merging | ✅ |
| Required status checks | `Test (ubuntu-latest, Go 1.23.4)` |
| Require branches to be up to date before merging | ✅ |
| Do not allow bypassing the above settings | ✅ (recommended) |

The exact status check name comes from the `name` field of the CI job in
`.github/workflows/ci.yml`. After the CI workflow has run at least once,
GitHub will offer the check names as autocomplete options in the UI.

## Via GitHub CLI (optional)

```bash
gh api repos/srmullen/taipir/branches/main/protection \
  --method PUT \
  --field required_status_checks='{"strict":true,"contexts":["Test (ubuntu-latest, Go 1.23.4)"]}' \
  --field enforce_admins=true \
  --field required_pull_request_reviews='{"required_approving_review_count":1}' \
  --field restrictions=null
```

## Document in CONTRIBUTING.md

Create a brief `CONTRIBUTING.md` that covers:
- How to open a PR
- That CI must pass and one approval is required before merge
- How to run tests locally (`go test ./...`, `go vet ./...`)

# Acceptance Criteria

- Branch protection is active on `main` in GitHub (manual verification by repo admin)
- Direct push to `main` is rejected
- A PR with a failing CI check cannot be merged
- `CONTRIBUTING.md` exists with local development and PR workflow instructions
