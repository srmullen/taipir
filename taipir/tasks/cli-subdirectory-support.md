---
name: cli-subdirectory-support
description: Support running taipir commands from any subdirectory of the project
board: main
lane: cancelled
tags: enhancement
created-at: "2026-02-24"
created-by: Claude
parent: cli-should-error-if-no-build
---

# Goals

- Walk up from the current working directory to find the nearest `.taipir.toml` (or `.taipir/` directory) and use that as the project root, so users can run `taipir list`, `sync`, `create`, etc. from any subdirectory of a taipir project without needing to be in the root.
