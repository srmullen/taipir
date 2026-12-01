---
name: users-assignment-mechanism
description: Design how Task.assigned-to references a User, validation strictness, and migration of existing free-text values
board: main
lane: done
tags: wayfinder:grilling
created-at: "2026-08-06"
created-by: seanmullen
parent: users-and-agents
depends-on: users-schema-and-layout
assigned-to: seanmullen
---

## Question

Today `Task.assigned-to` is a free-text string. Once a `User` entity exists, does `assigned-to` become a structured/validated reference to a User's identity (and if so, referencing what — the User's `name`, matching how `parent`/`depends-on` reference task names)? What validation strictness applies — must the referenced user exist, or does it stay soft (free text still allowed, just conventionally matched)? And what's the migration path for existing tasks whose `assigned-to` value doesn't match any User record — is a mismatch left alone, flagged, or backfilled?

## Comments

Resolved via `/grill-with-docs`. Decision:

- `assigned-to` stays a bare string — no new type — now semantically a User's `name`.
- Validation mirrors the existing treatment of `parent`/`depends-on`/`related` in `pkg/validate/links.go`: a `taipir build`-time warning when the name doesn't match any User, never a hard error, nothing blocks a write/sync either way. Chosen for consistency — no reference field in taipir is hard-validated at write time today, not even `lane` against configured lanes.
- No migration needed or performed for existing free-text `assigned-to` values — they keep working unchanged. Formalizing one as a User is a manual, opt-in act (create the User; the warning stops).

Recorded in `docs/adr/0019-assigned-to-references-user.md` and `CONTEXT.md` (new **Assignment** glossary term).
