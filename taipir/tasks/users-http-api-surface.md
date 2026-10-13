---
name: users-http-api-surface
description: Design the HTTP API surface for users, including fetching a runnable agent bundle
board: main
lane: done
tags: wayfinder:grilling
created-at: "2026-08-06"
created-by: seanmullen
parent: users-and-agents
depends-on: users-schema-and-layout,users-sqlite-store
assigned-to: seanmullen
---

## Question

What's the HTTP API surface for users — endpoints mirroring `/api/tasks` (list/get/create/update/delete), and what JSON wire types represent a User (a `UserResponse` equivalent to `TaskResponse`)? Specifically for agents: what shape does an external tool fetch to get a "runnable agent bundle" — identity, system prompt, and skills content — in a form it can inject into whatever agent runtime it's driving (e.g. does the API return skill file contents inline, or paths for the caller to read from a shared filesystem)?

## Comments

Resolved via `/grill-with-docs`. Decision:

- Full CRUD parity: `GET /api/users`, `GET /api/users/{name}`, `POST /api/users`, `PUT /api/users/{name}`, `PATCH /api/users/{name}`, `DELETE /api/users/{name}` — deliberately asymmetric with the CLI's lack of `update`, since that was a CLI-interaction-specific call, not a statement about the API.
- `UserResponse`: `name`, `kind`, `description`, `body` (read from `user.md`, mirroring how `TaskResponse.Body` is recovered), a directory-path field, `created_at`, `created_by`. No skills info at all.
- `CreateRequest`/`UpdateRequest`/`PatchRequest` mirror Task's pattern; `PatchRequest` excludes `name` (renaming means moving the directory, same reason Task's `PatchRequest` excludes it).
- New `GET /api/users/{name}/bundle` (400/404 if not `kind: agent`) returns content **inline** — `name`, `kind`, `description`, `body`, `skills: [{name, files: [{path, content, encoding}]}]` (`encoding`: `text`|`base64`) — rather than paths, since the endpoint's whole purpose is serving callers without filesystem access.

Recorded in `docs/adr/0022-user-http-api-surface.md` and `CONTEXT.md` (new **Agent bundle** glossary term).
