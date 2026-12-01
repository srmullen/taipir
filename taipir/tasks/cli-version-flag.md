---
name: cli-version-flag
description: Add a command/flag to get the cli version.
board: main
lane: done
status: complete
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

---

## Execution Report

**Date:** 2026-02-24

### Changes

- `cmd/version.go`: Created with `var Version = "dev"` and `newVersionCmd()` subcommand that prints the version to stdout.
- `cmd/root.go`: Set `Version: Version` on the root Cobra command (enables `taipir --version`) and registered `newVersionCmd()` as a subcommand.
- `.goreleaser.yaml`: Added `ldflags: [-s -w -X srmullen/taipir/cmd.Version={{.Version}}]` to the build entry so GoReleaser injects the SemVer tag at release time.
- `cmd/version_test.go`: Tests for both `taipir version` and `taipir --version`.

### Decisions & Trade-offs

- Used SemVer via git tags — the project already uses GoReleaser with `v*` tag triggers, so this was the natural choice rather than embedding git hashes.
- `taipir --version` uses Cobra's built-in version flag (prints `taipir version <ver>`); `taipir version` subcommand prints the bare version string, which is friendlier for scripting (`taipir version | xargs echo`).
- Default of `"dev"` makes local builds self-documenting without requiring any extra setup.
