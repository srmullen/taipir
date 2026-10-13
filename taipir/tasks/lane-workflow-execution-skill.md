---
name: lane-workflow-execution-skill
description: taipir init scaffolds the canonical Execution skill; taipir skill install projects it into an agent runtime
board: main
lane: done
status: complete
tags: ready-for-agent
created-at: "2026-08-14"
created-by: Claude (grilling session)
parent: lane-workflow-docs
depends-on: lane-workflow-read-path
---

## Parent

lane-workflow-docs

## What to build

Ship the project-wide **Execution skill** taipir generates for agent pickup of lane workflows. `taipir init` scaffolds a canonical, project-agnostic `SKILL.md`-shaped file at a taipir-owned path, `.taipir/skill/SKILL.md`, alongside the config/tasks-dir/`.gitignore` scaffolding it already performs. Its content instructs an agent: before acting on a task, determine its board and lane, fetch that lane's workflow (via the HTTP endpoint or `taipir lane workflow`), and follow it if present — proceeding normally with no extra process if the lane has none. The content must be generic, with no hardcoded task/lane names, so the same scaffolded file works unmodified for any taipir project.

A new `taipir skill install --target <dir>` command copies (not symlinks, for filesystem portability) the canonical `.taipir/skill/SKILL.md` content into `<dir>/<skill-name>/SKILL.md` — a subdirectory containing `SKILL.md`, matching the shape a Claude Code-style skill directory expects. `--target` is required; no default runtime is assumed. Running it again with a different `--target` re-projects the same canonical content into a second runtime's skill directory without disturbing the first.

## Acceptance criteria

- [x] `taipir init` on a fresh project creates `.taipir/skill/SKILL.md` with non-empty, project-agnostic content
- [x] The skill's content instructs fetching the current task's lane workflow before acting, and explicitly covers the "no workflow exists" case
- [x] `taipir skill install --target <dir>` creates `<dir>/<skill-name>/SKILL.md` with content matching the canonical file
- [x] Omitting `--target` produces a clear usage error rather than a silent default
- [x] Running `taipir skill install` twice with two different `--target` values leaves both targets populated correctly, independent of each other
- [x] `cmd/init_test.go` gains a case asserting the scaffolded skill file, following the existing pattern there (e.g. `TestInitCmd_Default`)
- [x] New `cmd/skill_test.go` covers install success, content-matches-canonical, and the missing-`--target` error case

## Blocked by

- lane-workflow-read-path — soft dependency: the skill's instructions reference the endpoint built there; sequencing after it exists means the instructions can be exercised end-to-end, though the scaffolding mechanism itself has no code dependency
