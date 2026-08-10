---
name: users-agent-bundle-endpoint
description: GET /api/users/{name}/bundle returns inlined agent content
lane: backlog
tags: ready-for-agent,enhancement
created-at: "2026-08-10"
created-by: Claude
parent: users-and-agents-implementation
depends-on: users-http-api
---

## Parent

users-and-agents-implementation

## What to build

Add `GET /api/users/{name}/bundle` to `pkg/server` (400/404 if the user's `kind` isn't `agent` — resolve which as part of this slice). Returns `name`, `kind`, `description`, `body`, and `skills`: a list of `{name, files: [{path, content, encoding}]}`, walking the user's `skills/` directory — one entry per skill subdirectory, `path` relative to the skill's own directory, `content` inlined (not paths — the endpoint exists specifically for callers without filesystem access), `encoding` `"text"` or `"base64"` (base64 for anything that fails a UTF-8/text sniff), per `docs/adr/0022-user-http-api-surface.md`.

## Acceptance criteria

- [ ] `GET /api/users/{agent-name}/bundle` returns inlined skill file content, grouped by skill, for an agent-kind user
- [ ] Calling it on a `human`-kind user or a nonexistent user returns an error response (400/404)
- [ ] Binary/non-UTF-8 files in a skill directory degrade to `encoding: "base64"` rather than corrupting the response
- [ ] Test coverage includes a multi-skill, multi-file agent bundle and a mixed text/binary file case

## Blocked by

users-http-api
