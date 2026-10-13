---
name: cli-version-flag-command
description: Expose the version string via taipir --version and taipir version using Cobra's built-in support.
board: main
lane: done
status: complete
tags: planning
created-at: "2026-02-24"
created-by: Claude
parent: cli-version-flag
depends-on: cli-version-flag-variable
---

# Goals

- `taipir --version` prints the version string and exits.
- `taipir version` subcommand prints the version string (useful for scripting).
- Tests cover both surfaces.

# Implementation

In `cmd/version.go` (same file created in the parent subtask), add a `newVersionCmd` function:

```go
package cmd

import (
    "fmt"
    "github.com/spf13/cobra"
)

// Version is set at build time via -ldflags.
var Version = "dev"

func newVersionCmd() *cobra.Command {
    return &cobra.Command{
        Use:   "version",
        Short: "Print the version",
        Run: func(cmd *cobra.Command, args []string) {
            fmt.Fprintln(cmd.OutOrStdout(), Version)
        },
    }
}
```

In `cmd/root.go`, wire in both the built-in `--version` flag and the subcommand. Inside
`NewRootCommand()`, after creating `rootCmd`, add:

```go
rootCmd.Version = Version
rootCmd.AddCommand(newVersionCmd())
```

The `rootCmd.Version = Version` line makes Cobra automatically handle `taipir --version`
(prints `taipir version <Version>` and exits with code 0).

Add tests in `cmd/version_test.go`:

```go
package cmd

import (
    "strings"
    "testing"
)

func TestVersionCommand(t *testing.T) {
    // taipir version subcommand prints the version
    stdout, _, err := executeCommand([]string{"version"})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !strings.Contains(stdout, Version) {
        t.Errorf("expected stdout to contain %q, got: %s", Version, stdout)
    }
}

func TestVersionFlag(t *testing.T) {
    // taipir --version uses Cobra's built-in handler
    stdout, _, err := executeCommand([]string{"--version"})
    if err != nil {
        t.Fatalf("unexpected error: %v", err)
    }
    if !strings.Contains(stdout, Version) {
        t.Errorf("expected stdout to contain %q, got: %s", Version, stdout)
    }
}
```

# Acceptance Criteria

- `taipir version` prints the value of `cmd.Version` to stdout and exits 0.
- `taipir --version` prints a line containing the version string and exits 0.
- `go test ./cmd/...` passes including the new `TestVersionCommand` and `TestVersionFlag` tests.
- `go build ./...` and `go vet ./...` pass with no errors.
- When built with `-ldflags "-X srmullen/taipir/cmd.Version=v9.9.9"`, both `taipir version` and `taipir --version` output `v9.9.9`.
