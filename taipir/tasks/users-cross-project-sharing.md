---
name: users-cross-project-sharing
description: Design whether agent definitions (system prompt + skills) are shareable/importable across taipir projects
board: main
lane: backlog
tags: wayfinder:grilling
created-at: "2026-08-10"
created-by: seanmullen
parent: users-and-agents
---

## Question

Should agent definitions (system prompt + skills, per docs/adr/0018's `<users_dir>/<name>/` layout) be shareable/importable across separate taipir projects, or are they always local to one project's user store? If shareable, what does that mechanism look like — export/import, a registry, git submodules, something else — or is it explicitly out of scope for this spec?
