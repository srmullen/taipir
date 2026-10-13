---
name: skill-install-agent-skills
description: taipir skill install gains --user <name> to additionally project a named Agent's own skills into a runtime, alongside the Execution skill
board: main
lane: done
tags: ready-for-agent
created-at: "2026-08-19"
created-by: Claude (grilling session)
---

## What to build

Generalize `taipir skill install --target <dir>` (`cmd/skill.go`) with a new optional `--user <name>` flag. See docs/adr/0027-skill-install-covers-agent-skills.md for the full decision record; this task is the implementation.

- Without `--user`: behavior is unchanged — only the Execution skill is copied to `<dir>/taipir-execution/SKILL.md`, exactly as today.
- With `--user <name>`: resolve `name` via the existing user store (`s.UserStore().QueryByName(name)`, same as `pkg/server/bundle.go`'s `handleGetUserBundle`). In addition to the Execution skill, recursively copy every skill subdirectory under `<user.Dir>/skills/` into `<dir>`, so each ends up at `<dir>/<skill-name>/**` — the whole subdirectory tree, not just its `SKILL.md`, mirroring `pkg/server/bundle.go`'s `loadSkillFiles` (which walks the same source directory recursively and skips symlinks) rather than `install-skills.sh`'s narrower one-file-only copy.
- `--user` naming a User that doesn't exist: clear, non-zero-exit error (same "not found" detection pattern as `handleGetUserBundle`).
- `--user` naming a `kind: human` User: clear, non-zero-exit error — a human has no `skills/` directory, and silently installing only the Execution skill when `--user` was explicitly requested would be a silent partial install.
- `--user` naming a `kind: agent` User whose `skills/` directory is missing or empty: **not** an error. Install the Execution skill as usual and copy zero skill directories. This matches `loadSkills`'s existing behavior for the same directory (`os.IsNotExist` → empty result, not a failure) — an agent simply not having authored any skills yet is a normal, opt-in-per-agent state.
- Both the Execution skill and (when requested) the named Agent's skills are copied in the same invocation — not mutually exclusive, not requiring two separate commands.
- Still copies, never symlinks — reaffirms docs/adr/0026's filesystem-portability rationale for the new source too.
- Still stateless — no new config field or file records an install target or user/runtime pairing; `--target`/`--user` remain per-invocation flags.

## Acceptance criteria

- [x] `taipir skill install --target <dir>` (no `--user`) behaves exactly as before — only `<dir>/taipir-execution/SKILL.md` is created/updated
- [x] `taipir skill install --target <dir> --user <name>` (an existing agent-kind user with one or more skills) creates `<dir>/taipir-execution/SKILL.md` *and* `<dir>/<skill-name>/**` for every skill under that user's `skills/` directory, including any non-`SKILL.md` files within a skill's own subdirectory tree
- [x] Content copied for each user skill file matches the source file's bytes exactly
- [x] `--user <name>` for a nonexistent user exits non-zero with a clear error, and does not partially install anything
- [x] `--user <name>` for a `kind: human` user exits non-zero with a clear error
- [x] `--user <name>` for a `kind: agent` user with no `skills/` directory (or an empty one) exits zero, installs the Execution skill, and copies no skill directories — not an error
- [x] Running the command twice with the same `--target`/`--user` (e.g. after editing a skill file) overwrites the previously copied content — still copy semantics, not symlink
- [x] Tests in `cmd/skill_test.go` cover: `--user` combined with `--target` (multi-file skill copied correctly), `--user` omitted (unchanged existing behavior still passes), nonexistent user error, human-kind user error, agent-kind user with empty/missing `skills/` dir (no error, zero skills copied)
- [x] CONTEXT.md's **Skill install**/**Execution skill**/**Agent runtime** entries (already added) stay accurate — no further edits expected unless implementation reveals a discrepancy

## Blocked by

None — `cmd/skill.go` (Execution-skill-only install) and the User/UserStore plumbing this depends on both already exist and are done (`lane-workflow-execution-skill`, the `users-and-agents` work). Can start immediately.

## Comments

Previously blocked on the belief that the `implement` skill had
`disable-model-invocation` set. Re-checked at execution time: that flag is
not present anywhere in `.claude/skills/implement/SKILL.md`, in project or
local `settings.json`, or in this session's available-skills listing —
the skill is invocable via the Skill tool. Unblocked, implemented via
`/implement`, and moved to `review`.
