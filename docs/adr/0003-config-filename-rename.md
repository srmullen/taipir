# Config file renamed to `taipir.toml`, no fallback to `.taipir.toml`

The config file is renamed from `.taipir.toml` to `taipir.toml` (non-hidden), introduced alongside the `taipir init` command. We chose a clean break over dual-loading support (checking both filenames): the project is pre-1.0 with no known external installs to protect, and a fallback would be a permanent compatibility shim for a purely cosmetic rename. `Load()`, docs, and the `plan-task`/`execute-task` skills are all updated in the same change rather than left to drift.

## Status

accepted
