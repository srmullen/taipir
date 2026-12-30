# Contributing to taipir

## Development setup

Requires Go 1.23+ and Node.js (for building the web UI).

`taipir server` embeds the built web UI (`web/dist`) into the binary via
`go:embed`. `web/dist` is a gitignored build artifact, not committed, so it
must exist before `go build` can compile `pkg/server` — a bare `go build
./...` on a fresh clone fails with a compile error (`pattern all:dist: no
matching files found`) until it's built. Use `make build`, which builds the
web assets first:

```sh
git clone https://github.com/srmullen/taipir.git
cd taipir
git config core.hooksPath .githooks   # one-time, enables the pre-push CI gate below
make build
go test ./...
```

## Running checks locally

There is no cloud CI. Instead, a `pre-push` git hook (`.githooks/pre-push`)
runs `make ci` — build the web assets, `go build ./...`, `go vet ./...`,
`go test ./...` — before every `git push`, and aborts the push if any step
fails. `dev-install.sh` configures the hook (`git config core.hooksPath
.githooks`) automatically; if you didn't run it, do the one-time
`git config` above.

You can run the same checks manually at any time:

```sh
make ci
```

The hook runs on whatever OS/Go version is on your machine — it no longer
covers the ubuntu/macos/windows × Go 1.23.4/stable matrix the old GitHub
Actions workflow tested. See docs/adr/0012-local-pre-push-ci-gate.md.

## Opening a pull request

1. Create a branch from `main`.
2. Make your changes and push to your branch — the pre-push hook gates this,
   so anything that reaches GitHub has already passed `make ci`.
3. Open a PR against `main`.

## Branch protection

GitHub enforces a few rules on `main`, through both a repository ruleset and
classic branch protection:

- Changes go through a pull request; no approvals are required.
- Force-pushes to `main` and deleting it are blocked.

No status checks are required, because there is no cloud CI to report them:
a required check would leave every PR waiting forever. GitHub therefore does
not verify that a PR passes the tests. The `pre-push` hook (see above) does
that, and only in clones where it is enabled.
