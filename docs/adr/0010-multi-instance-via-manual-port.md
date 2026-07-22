# Running multiple project servers on one machine needs no new tooling

The README asked how to run `taipir server` for multiple projects on the same machine. We considered auto-picking a free port when `--port` is omitted, or building a registry/supervisor (`taipir server list`, or a daemon tracking project→port) versus just documenting the existing behavior. We chose neither: `taipir server` already resolves its project from the working directory (walk-up to `taipir.toml`, see docs/adr/0006-config-walk-up-and-pointer-files.md) and already takes `--port`. Running it from each project's directory with a distinct `--port` gives full isolation today with zero new code. A registry only earns its cost if users actually lose track of what's running, which hasn't been observed.

## Status

accepted
