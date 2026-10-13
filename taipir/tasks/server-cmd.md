---
name: server-cmd
description: Create the `taipir server` CLI command in cmd/server.go and register it in cmd/root.go.
board: main
lane: done
tags: server
created-at: 2026-02-20
created-by: Claude
parent: server
depends-on: server-scaffold
---

# Goals

- Create `cmd/server.go` with a `newServerCmd()` function returning a Cobra command
- Register the command in `cmd/root.go` alongside the existing commands

# Implementation

## cmd/server.go

```go
func newServerCmd() *cobra.Command {
    cmd := &cobra.Command{
        Use:   "server",
        Short: "Start the HTTP API server",
        RunE: func(cmd *cobra.Command, args []string) error {
            cfg, err := loadConfig(cmd)
            // ...open store, create server.New(cfg, store), http.ListenAndServe
        },
    }
    cmd.Flags().IntP("port", "p", 8080, "port to listen on")
    return cmd
}
```

Full logic in `RunE`:
1. `loadConfig(cmd)` — uses existing helper (handles `--tasks-dir`, `--db-path`)
2. `openStore(cfg)` — uses existing helper
3. `srv := server.New(cfg, store)`
4. `addr := fmt.Sprintf(":%d", port)`
5. Print `Listening on http://localhost:<port>` to stdout
6. `http.ListenAndServe(addr, srv)` — block until error, then return the error

## cmd/root.go

Add one line inside `NewRootCommand()` alongside the existing `AddCommand` calls:

```go
rootCmd.AddCommand(newServerCmd())
```

## Import

In `cmd/server.go`, import `srmullen/taipir/pkg/server` for `server.New`.

# Acceptance Criteria

- `taipir server --help` shows the command description and `--port` flag
- `taipir server` starts and listens on port 8080 by default
- `taipir server --port 9090` listens on port 9090
- `go build ./...` succeeds
- `go vet ./...` is clean
