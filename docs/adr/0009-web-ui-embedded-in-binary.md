# Web UI is embedded in the server binary, not distributed separately

The `web/` Svelte SPA only ran via `npm run dev` proxying to `taipir server`; there was no production distribution path. We considered shipping the UI as a separate artifact/process (talking to the API over CORS) versus `go:embed`-ing the built `web/dist` into `pkg/server` so `taipir server` serves both the static SPA (at `/`) and the JSON API (`/api`, `/health`) from one process on one port. We chose embedding: it fits the existing single cross-platform-binary release model (`.goreleaser.yaml` already produces one `taipir` binary per OS/arch), and it makes UI/API version skew structurally impossible.

`go:embed` requires `web/dist` to exist at Go compile time, but it's a gitignored build artifact — a fresh clone has none. Rather than committing generated JS/CSS to the repo, a build wrapper (`make build` or equivalent) runs `npm --prefix web ci && npm --prefix web run build` before `go build`, wired into `.goreleaser.yaml`'s `before.hooks` and into CI. A bare `go build ./...` without that step fails loudly (compile error) rather than silently shipping a stale or empty UI — documented in CONTRIBUTING.md as a one-time contributor setup step.

## Considered Options

- Separate artifact/process for the UI, hitting the API via CORS — rejected: two things to install/start/version-match per project instead of one binary.
- Commit `web/dist` to the repo so `go build` always has something to embed — rejected: generated-file diffs on every frontend PR and a standing risk of the committed output drifting from source.
- Optional embed with a graceful no-UI fallback when `dist` is empty — rejected: would let a misconfigured build silently ship an API-only binary instead of failing at compile time.

## Status

accepted
