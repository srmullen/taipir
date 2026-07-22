// Package web embeds the built Svelte UI so pkg/server can serve it directly
// from the taipir binary.
//
// go:embed requires dist/ to exist at compile time. It is a gitignored build
// artifact, not committed to the repo, so a bare `go build ./...` on a fresh
// clone fails with a clear compile error until the web assets are built. Run
// `make build` (or `npm --prefix web ci && npm --prefix web run build`) first
// — see CONTRIBUTING.md and docs/adr/0009-web-ui-embedded-in-binary.md.
package web

import "embed"

//go:embed all:dist
var Dist embed.FS
