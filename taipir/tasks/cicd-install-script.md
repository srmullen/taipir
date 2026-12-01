---
name: cicd-install-script
description: Shell install script and README install instructions so users can easily download and install taipir
board: main
lane: done
status: complete
tags: cicd, release
created-at: 2026-02-23
created-by: Claude
parent: cicd-planning
depends-on: cicd-release-build
---

# Goals

- Create a `install.sh` script users can run with `curl | sh` to install the latest `taipir` binary
- Update `README.md` with clear installation instructions covering: script install, manual download, and building from source
- Script must detect OS and CPU architecture and download the correct binary from GitHub Releases

# Implementation

## `install.sh`

Create `install.sh` at the repo root. The script should:

1. Detect the OS (`uname -s`) and map it to the goreleaser `Os` value: `Linux → linux`, `Darwin → darwin`
2. Detect the arch (`uname -m`) and map it: `x86_64 → amd64`, `arm64/aarch64 → arm64`
3. Look up the latest release tag from the GitHub API:
   ```
   https://api.github.com/repos/srmullen/taipir/releases/latest
   ```
4. Build the download URL:
   ```
   https://github.com/srmullen/taipir/releases/download/<tag>/taipir_<version>_<os>_<arch>.tar.gz
   ```
5. Download, extract, and move the binary to `/usr/local/bin/taipir` (prompt with `sudo` if needed)
6. Verify installation by running `taipir --version` (once `--version` is wired up) or `taipir --help`

Keep the script dependency-light — `curl`, `tar`, and standard POSIX tools only. No `jq`.

Example skeleton:

```sh
#!/usr/bin/env sh
set -e

OS=$(uname -s | tr '[:upper:]' '[:lower:]')
ARCH=$(uname -m)
case "$ARCH" in
  x86_64)  ARCH="amd64" ;;
  arm64|aarch64) ARCH="arm64" ;;
  *) echo "Unsupported architecture: $ARCH"; exit 1 ;;
esac

LATEST=$(curl -fsSL https://api.github.com/repos/srmullen/taipir/releases/latest \
  | grep '"tag_name"' | sed 's/.*"tag_name": "\(.*\)".*/\1/')

VERSION=${LATEST#v}
URL="https://github.com/srmullen/taipir/releases/download/${LATEST}/taipir_${VERSION}_${OS}_${ARCH}.tar.gz"

TMP=$(mktemp -d)
curl -fsSL "$URL" | tar -xz -C "$TMP"
sudo mv "$TMP/taipir" /usr/local/bin/taipir
rm -rf "$TMP"

echo "taipir ${LATEST} installed to /usr/local/bin/taipir"
```

Handle Windows separately: since `curl | sh` doesn't work on Windows, the README
should direct Windows users to download the `.zip` manually from the Releases page.

## README.md updates

Add an **Installation** section near the top of `README.md`:

```markdown
## Installation

### Linux / macOS (one-liner)

```sh
curl -fsSL https://raw.githubusercontent.com/srmullen/taipir/main/install.sh | sh
```

### Windows

Download the latest `.zip` from the
[Releases page](https://github.com/srmullen/taipir/releases), extract it, and
add `taipir.exe` to your `PATH`.

### Build from source

Requires Go 1.23+.

```sh
go install srmullen/taipir@latest
```

Or clone and build:

```sh
git clone https://github.com/srmullen/taipir.git
cd taipir
go build -o taipir .
```
```

# Acceptance Criteria

- `install.sh` is present at the repo root and passes `shellcheck` with no errors
- Running the script on Linux (amd64) and macOS (arm64) installs the binary correctly (manual test after a real release exists)
- `README.md` has an Installation section covering script, Windows manual, and source build paths
- The one-liner in the README actually works end-to-end once a release is published

---

## Execution Report

**Date:** 2026-02-23

### Changes

- `install.sh`: Replaced the previous local build-and-install script with a proper curl-based installer. Detects OS (`linux`/`darwin`) and arch (`amd64`/`arm64`), fetches the latest GitHub release tag via the API using `grep`/`sed` (no `jq`), downloads the matching `.tar.gz`, extracts it to a temp dir, and moves the binary to `/usr/local/bin/taipir` (with `sudo` only when needed). Uses `trap` for temp dir cleanup.
- `README.md`: Added an **Installation** section near the top covering: one-liner curl install for Linux/macOS, manual `.zip` download for Windows, and `git clone` + `go build` for building from source.

### Decisions & Trade-offs

- Replaced the existing `install.sh` (which ran `go build` locally) rather than creating a second file, since the new script supersedes it for the release workflow.
- `shellcheck` was not available locally; the script is written to strict POSIX sh (`#!/usr/bin/env sh`) and avoids bashisms.
- The `go install srmullen/taipir@latest` shortcut was omitted from the README because the module path uses a bare username without a host (not a valid Go module proxy path); `git clone && go build` is used instead.

### Follow-up Tasks

- Run `shellcheck install.sh` in CI once shellcheck is available (e.g. via the CI workflow).
- End-to-end test of the install script against a real published release.
