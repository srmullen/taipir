---
name: config-cmd
description: Add a `taipir config` command that prints the resolved configuration
board: main
lane: done
status: complete
tags: cli, config
created-at: 2026-02-23
created-by: Claude
---

# Goals

- Add a `taipir config` command that prints the fully resolved configuration so
  scripts, skills, and external tools can discover `tasks_dir`, `db_path`, and
  `lanes` without parsing `.taipir.toml` by hand
- Support a `--json` flag for machine-readable output

# Motivation

Skills and scripts that interact with a taipir project currently have to either
hardcode default values (`tasks/`, `backlog`, `todo`) or parse `.taipir.toml`
themselves. A `taipir config` command makes the resolved config a first-class
output of the CLI, so any tool can stay correct regardless of how a project is
configured.

# Implementation

## Command

```
taipir config [--json]
```

Inherits the global `--tasks-dir` and `--db-path` flags from the root command
(same as all other commands), so overrides are reflected in the output.

## Human-readable output (default)

Tab-aligned, one field per line:

```
tasks_dir   tasks
db_path     .taipir/index.db
lanes       backlog, todo, in-progress, review, done, cancelled
```

## JSON output (`--json`)

```json
{
  "tasks_dir": "tasks",
  "db_path": ".taipir/index.db",
  "lanes": ["backlog", "todo", "in-progress", "review", "done", "cancelled"]
}
```

## File: `cmd/config.go`

Add a `newConfigCmd()` function following the same pattern as the other commands.
Register it in `cmd/root.go` alongside `build`, `sync`, `list`, etc.

The command only needs to load config and print it — no store or database access
required.

```go
func newConfigCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "config",
        Short: "Print the resolved configuration",
        RunE: func(cmd *cobra.Command, args []string) error {
            cfg, err := loadConfig(cmd)
            if err != nil {
                return err
            }
            asJSON, _ := cmd.Flags().GetBool("json")
            if asJSON {
                return printConfigJSON(cmd, cfg)
            }
            return printConfigText(cmd, cfg)
        },
    }
    cmd.Flags().Bool("json", false, "output as JSON")
    return cmd
}
```

# Acceptance Criteria

- `taipir config` prints `tasks_dir`, `db_path`, and `lanes` in human-readable form
- `taipir config --json` prints valid JSON with the same fields
- Output reflects any overrides passed via `--tasks-dir` or `--db-path` global flags
- `go build ./...` succeeds
- `go vet ./...` is clean
- At least one test in `cmd/` covers both output formats

---

## Execution Report

**Date:** 2026-02-23

### Changes

- `cmd/config.go`: Added `newConfigCmd()` with `printConfigText` and `printConfigJSON` helpers. Loads config via `config.Load(cwd)` directly (without resolving paths to absolute) so output stays readable; applies `--tasks-dir` and `--db-path` flag overrides before printing.
- `cmd/root.go`: Registered `newConfigCmd()` alongside the other subcommands.
- `cmd/config_test.go`: Three tests covering text output (keys present), JSON output (valid JSON with all fields), and flag override (`--tasks-dir` reflected in output).

### Decisions & Trade-offs

- Called `config.Load(cwd)` directly instead of `loadConfig(cmd)` to avoid resolving relative paths to absolute. This keeps the output matching what's in `.taipir.toml` (e.g. `tasks` instead of `/home/user/project/tasks`), which is more useful for scripts that need config-relative paths.
