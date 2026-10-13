---
name: users-agent-bundle-endpoint
description: GET /api/users/{name}/bundle returns inlined agent content
board: main
lane: done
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

- [x] `GET /api/users/{agent-name}/bundle` returns inlined skill file content, grouped by skill, for an agent-kind user
- [x] Calling it on a `human`-kind user or a nonexistent user returns an error response (400/404)
- [x] Binary/non-UTF-8 files in a skill directory degrade to `encoding: "base64"` rather than corrupting the response
- [x] Test coverage includes a multi-skill, multi-file agent bundle and a mixed text/binary file case

## Blocked by

users-http-api

## Comments

Added `handleGetUserBundle` plus `loadSkills`/`loadSkillFiles`/`encodeSkillFile`
helpers and `UserBundleResponse`/`SkillResponse`/`SkillFileResponse` types in a
new `pkg/server/bundle.go` (kept out of the already-large `handlers.go`/`types.go`,
mirroring how `static.go` already separates out one distinct concern). 404
resolves via the existing `QueryByName` not-found check; 400 if `kind != agent`.
Skill directories are walked recursively per skill, sorted by name/path for
deterministic output; `encodeSkillFile` sniffs UTF-8 validity + a NUL-byte
heuristic to choose `"text"` vs `"base64"`.

Code review flagged a real issue: the initial version followed symlinks
inside a skill directory via `os.ReadFile`, which would inline whatever a
symlink pointed at (including files outside the skill/user directory) into
the HTTP response. Fixed by skipping symlinks in the walk
(`d.Type()&fs.ModeSymlink != 0`), with a regression test
(`TestLoadSkills_SkipsSymlinks`) proving a symlinked file's target is not
leaked into the bundle.

Full test suite (`go build/vet/test ./...`) green; reviewed via
/code-review (Standards flagged and this session fixed the symlink issue;
Spec clean, no findings).
