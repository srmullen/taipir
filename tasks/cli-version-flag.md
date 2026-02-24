---
name: cli-version-flag
description: Add a command/flag to get the cli version.
lane: todo
tags: planning
created-at: "2026-02-24"
created-by: srmullen
---

# Requirements

- There should be a way to find out what version of the cli is being used.
- What is being used for a version? SemVer? Git hashes? Something else?
- Versioning should be handled in the ci/cd pipeline.

# Child Tasks

| Task name                      | Description                                                                 |
|--------------------------------|-----------------------------------------------------------------------------|
| `cli-version-flag-variable`    | Declare a Version variable in cmd/ that GoReleaser injects via ldflags      |
| `cli-version-flag-command`     | Expose the version via `taipir --version` and `taipir version` + tests      |
