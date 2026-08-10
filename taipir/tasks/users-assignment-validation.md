---
name: users-assignment-validation
description: taipir build warns when assigned-to doesn't match a known User
lane: backlog
tags: ready-for-agent,enhancement
created-at: "2026-08-10"
created-by: Claude
parent: users-and-agents-implementation
depends-on: users-store-and-cli
---

## Parent

users-and-agents-implementation

## What to build

Extend `pkg/validate` with a warning-only check (mirroring `Links()`'s treatment of `parent`/`depends-on`/`related` in `pkg/validate/links.go`) that flags a task's `assigned-to` when it doesn't match any known User's `name`. Never a hard error — nothing blocks a write/sync/build either way (`docs/adr/0019-assigned-to-references-user.md`). Wire it into `parseAndValidateTasks` in `cmd/build.go` alongside the existing `validate.Links(tasks)` call, sourcing the known-user-names set from the `UserStore.QueryAll()` added in `users-store-and-cli`.

## Acceptance criteria

- [ ] `taipir build` prints a `warning: <task>: assigned-to "<name>" does not match any user` line when `assigned-to` doesn't match a User, and nothing when it does (or when `assigned-to` is empty)
- [ ] The mismatch never fails the build or blocks writing/syncing a task
- [ ] Unit tests cover: matching name (no warning), non-matching name (warning), empty `assigned-to` (no warning)

## Blocked by

users-store-and-cli
