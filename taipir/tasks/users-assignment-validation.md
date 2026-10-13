---
name: users-assignment-validation
description: taipir build warns when assigned-to doesn't match a known User
board: main
lane: done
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

- [x] `taipir build` prints a `warning: <task>: assigned-to "<name>" does not match any user` line when `assigned-to` doesn't match a User, and nothing when it does (or when `assigned-to` is empty)
- [x] The mismatch never fails the build or blocks writing/syncing a task
- [x] Unit tests cover: matching name (no warning), non-matching name (warning), empty `assigned-to` (no warning)

## Blocked by

users-store-and-cli

## Comments

Implemented `validate.AssignedTo(tasks, users)` in `pkg/validate/assignment.go`,
mirroring `Links`' warning-only shape and message format. Wired into
`cmd/build.go`'s `parseAndValidateTasks`, which now takes the parsed
`[]*user.User` as a parameter — `parseAndValidateUsers` runs before
`parseAndValidateTasks` in `build`'s `RunE` so the known-name set reflects
what's actually being validated in this pass (rather than a stale prior
build via `UserStore.QueryAll()`, which wouldn't exist yet on `--check` or a
first build anyway). `cmd/init.go` passes `nil` for users since a freshly
scaffolded project has none yet. Unit tests in `pkg/validate/assignment_test.go`
plus end-to-end coverage in `cmd/build_test.go`. Full test suite
(`go build/vet/test ./...`) green; reviewed via /code-review (Standards and
Spec both clean, no findings).
