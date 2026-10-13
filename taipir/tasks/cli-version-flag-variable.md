---
name: cli-version-flag-variable
description: Declare a Version variable in cmd/ that GoReleaser injects at build time via ldflags.
board: main
lane: done
status: complete
tags: planning
created-at: "2026-02-24"
created-by: Claude
parent: cli-version-flag
---

# Goals

- Add a `Version` package-level variable in `cmd/` that defaults to `"dev"` when built locally.
- Update `.goreleaser.yaml` to inject the real SemVer string into that variable at release build time.

# Implementation

Create `cmd/version.go` with a single exported variable:

```go
package cmd

// Version is set at build time via -ldflags.
// When built without ldflags (e.g. `go run` or `go build` locally), it falls back to "dev".
var Version = "dev"
```

Update `.goreleaser.yaml` — add a `ldflags` field to the existing `builds` entry so GoReleaser
passes the version string when it compiles release binaries:

```yaml
builds:
  - id: taipir
    binary: taipir
    env:
      - CGO_ENABLED=0
    ldflags:
      - -s -w -X srmullen/taipir/cmd.Version={{.Version}}
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64
```

No other files need to change in this subtask.

# Acceptance Criteria

- `cmd/version.go` exists and declares `var Version = "dev"`.
- `go build ./...` succeeds with no errors.
- `go vet ./...` passes.
- Building with an explicit ldflag overrides the default:
  `go build -ldflags "-X srmullen/taipir/cmd.Version=v1.2.3" -o /tmp/taipir-test ./main.go && /tmp/taipir-test --version` should output `v1.2.3` (once subtask `cli-version-flag-command` is complete, but the variable must be present for that to work).
- `.goreleaser.yaml` contains `ldflags` with `-X srmullen/taipir/cmd.Version={{.Version}}` in the `builds` section.
