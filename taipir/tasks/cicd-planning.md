---
name: cicd-planning
description: Create tasks for implementing a CI/CD workflow.
board: main
lane: done
tags: cicd, planning
created-at: 2026-02-23
created-by: srmullen
---

# Goals

- Create a Continuous Integration / Continuous Delivery pipline for taipir.
- Use github actions
- Should prevent merging to any other branch if any tests fail.
- Need to come up with a strategy for building the cli tool and creating releases.
- How do users download and install taipir.
- What analytics to consider?

# Child Tasks

| Task name                  | Description                                                                        |
|----------------------------|------------------------------------------------------------------------------------|
| `cicd-ci-workflow`         | GitHub Actions CI workflow that runs tests and vet on every push and PR            |
| `cicd-release-build`       | goreleaser config + release workflow that publishes multi-platform binaries on tag |
| `cicd-branch-protection`   | Configure GitHub branch protection so CI must pass before merging to main          |
| `cicd-install-script`      | Shell install script and README instructions for users to install taipir            |
