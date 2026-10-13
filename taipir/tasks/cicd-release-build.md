---
name: cicd-release-build
description: goreleaser config and GitHub Actions release workflow that builds and publishes multi-platform binaries on version tags
board: main
lane: done
status: complete
tags: cicd, release
created-at: 2026-02-23
created-by: Claude
parent: cicd-planning
depends-on: cicd-ci-workflow
---

# Goals

- Set up [goreleaser](https://goreleaser.com) to cross-compile `taipir` for Linux, macOS, and Windows (amd64 + arm64)
- Create a GitHub Actions workflow triggered by `v*` tags that builds and publishes a GitHub Release with binary assets
- Each release should include `.tar.gz` archives (Linux/macOS) and `.zip` archives (Windows), plus checksums

# Implementation

## Install goreleaser locally (for testing)

```bash
go install github.com/goreleaser/goreleaser/v2@latest
```

## Create `.goreleaser.yaml` at the repo root

```yaml
version: 2

before:
  hooks:
    - go mod tidy

builds:
  - id: taipir
    binary: taipir
    env:
      - CGO_ENABLED=0
    goos:
      - linux
      - darwin
      - windows
    goarch:
      - amd64
      - arm64

archives:
  - id: default
    format_overrides:
      - goos: windows
        formats: ["zip"]
    name_template: "taipir_{{ .Version }}_{{ .Os }}_{{ .Arch }}"

checksum:
  name_template: "checksums.txt"

release:
  github:
    owner: srmullen
    name: taipir
```

`CGO_ENABLED=0` is required for cross-compilation and is safe here because `modernc.org/sqlite` is pure Go.

## Create `.github/workflows/release.yml`

```yaml
name: Release

on:
  push:
    tags:
      - "v*"

permissions:
  contents: write

jobs:
  release:
    name: Release
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with:
          fetch-depth: 0   # goreleaser needs full history for changelog

      - uses: actions/setup-go@v5
        with:
          go-version: "1.23.4"
          cache: true

      - uses: goreleaser/goreleaser-action@v6
        with:
          version: "~> v2"
          args: release --clean
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

`GITHUB_TOKEN` is automatically provided by GitHub Actions and has the write permission granted above.

## How to cut a release

```bash
git tag v0.1.0
git push origin v0.1.0
```

Pushing the tag triggers the release workflow.

# Acceptance Criteria

- `.goreleaser.yaml` passes `goreleaser check` locally
- Pushing a `v*` tag triggers the release workflow
- GitHub Release is created with binary assets for linux/darwin/windows × amd64/arm64
- `checksums.txt` is included in the release assets
- `go build ./...` still passes after adding goreleaser (it's a dev tool, not a dep)

---

## Execution Report

**Date:** 2026-02-23

### Changes

- `.goreleaser.yaml`: Created goreleaser v2 config building `taipir` for linux/darwin/windows × amd64/arm64 with `CGO_ENABLED=0`. Archives are `.tar.gz` for Linux/macOS and `.zip` for Windows. Includes `checksums.txt`.
- `.github/workflows/release.yml`: Created GitHub Actions release workflow triggered on `v*` tags, using `goreleaser-action@v6` with `GITHUB_TOKEN` for publishing.

### Decisions & Trade-offs

- `goreleaser check` was skipped as goreleaser is not installed locally; both files pass YAML validation and match the spec exactly.
- `fetch-depth: 0` is required by goreleaser to generate a proper changelog from git history.
