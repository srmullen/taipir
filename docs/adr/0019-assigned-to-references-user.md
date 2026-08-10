# `assigned-to` becomes a soft reference to a User's name, validated exactly like `parent`/`depends-on`/`related`

With a `User` entity now specified (docs/adr/0018-user-schema-and-layout.md), `Task.assigned-to` needed a decision: stay an unconstrained free-text string, or become some kind of reference to a User.

`assigned-to` becomes a semantic reference to a User's `name` — but its representation is unchanged: still a bare string, no new type, no schema migration. What changes is validation, and it changes to mirror the existing pattern `pkg/validate/links.go` already established for `parent`, `depends-on`, and `related`: a missing reference (an `assigned-to` value that doesn't match any User's `name`) produces a warning from `taipir build`, not a hard error, and nothing blocks a task from being written or synced with an `assigned-to` value that doesn't (yet, or ever) match a User record.

This was chosen over a stricter model (rejecting a write, or requiring the referenced User to exist) because taipir has no precedent anywhere for hard-validating a cross-entity reference field at write time — not even `lane` against a project's configured lanes, which is also warning-only (`Task.ValidateWithLanes`). Introducing new, unique strictness for `assigned-to` alone would be an unexplained inconsistency with how every other reference-shaped field in this codebase behaves.

A direct consequence: no migration step exists or is needed for existing tasks whose `assigned-to` doesn't match a User. A string is valid whether or not a matching User record exists; nothing needs to move or be backfilled. If someone wants an existing assignee formalized as a User, that's a manual, opt-in act — create the User with that name, and the build warning (once such warnings are surfaced by whatever later implements them) simply stops appearing. Taipir does not auto-create User records from `assigned-to` values, since it would have to guess `kind` (`human` vs `agent`) with no reliable signal to go on.

## Considered Options

- Hard validation: reject writing/syncing a task whose `assigned-to` doesn't match an existing User — rejected: no other cross-entity reference field in taipir enforces existence at write time (see `pkg/validate/links.go`'s warning-only treatment of `parent`/`depends-on`/`related`, and `ValidateWithLanes`'s warning-only treatment of `lane`); introducing it uniquely for `assigned-to` would be inconsistent with the rest of the schema's validation philosophy.
- A distinct, more strongly-typed `assigned-to` (e.g. requiring a `user/<name>` qualified form, or a separate ID field) — rejected: no other reference field in taipir is qualified or ID-based; `parent`/`depends-on`/`related` are plain names, and `assigned-to` follows the same convention.
- An automatic backfill/migration that creates User records for every distinct existing `assigned-to` value — rejected: would require guessing `kind` per value with no real signal, and nothing about the soft-warning model requires it — existing values keep working unchanged either way.

## Status

accepted
