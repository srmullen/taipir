# I/O-boundary code is left untested, not wrapped for testability

Several code paths — OS-level failures in `pkg/server/handlers.go` (`os.WriteFile`/`os.Remove`/`store.Upsert` erroring mid-request), the blocking `http.ListenAndServe` call in `cmd/server.go`, and the `os.Exit` wrapper in `cmd/root.go:Execute` — are hard to exercise in tests without either flaky OS-level fault injection (permission tricks, unreliable on the `windows-latest` CI runner) or adding abstractions (filesystem interfaces, extracting exit codes) whose only purpose is to make a mock reachable. We chose to leave these specific paths as accepted, untested edge cases rather than build test seams for them. Everything reachable above these boundaries — validation, business logic, error responses, flag parsing — is still fully tested.

## Status

accepted
