# Local pre-push hook replaces GitHub Actions as the CI gate

`main` was previously protected by a GitHub Actions workflow
(`.github/workflows/ci.yml`) whose status check was required by branch
protection before a PR could merge. Taipir has a single maintainer, so
there's no other contributor to police, and no need to pay for or wait on
cloud-hosted runners to get that guarantee.

We removed `ci.yml` and required-status-check branch protection, and
replaced them with a `pre-push` git hook (`.githooks/pre-push`, wired up via
`core.hooksPath`) that runs `make ci` (web build, `go build`, `go vet`,
`go test`) before every push, on any branch. The guarantee changed from
"GitHub blocks a bad merge" to "nothing bad reaches GitHub in the first
place" — PRs and the merge button still work exactly as before.

**Consequences:** the ubuntu/macos/windows × Go 1.23.4/stable test matrix is
gone — the hook only runs on the pusher's local OS/Go version. The hook is
also bypassable with `--no-verify`, an accepted risk for a solo maintainer.
If this repo gains other contributors, this decision should be revisited —
a local hook can't be centrally enforced on someone else's machine.

While applying this, we found GitHub's branch-protection API 403s on this
repo — it's private, and classic branch protection requires GitHub Pro for
private repos. So the "required status check" and "required PR review"
rules CONTRIBUTING.md previously documented were never actually enforceable
on the current plan. That makes this hook not just a replacement for the
Actions-based check, but the only real enforcement `main` has ever had.

**Update (2026-12-30):** the repo is now public, so GitHub does enforce rules
on `main`, and the previous paragraph no longer holds. The six
required status checks from the deleted `ci.yml` turned out to be still
configured, in both a repository ruleset and classic branch protection, and
blocked PRs waiting for results nothing would report. We removed them from
both places, as this decision intended. The remaining rules stay: changes to
`main` need a PR (no approvals required), and force-pushes and deletion are
blocked. The hook is still the only thing that runs the tests before a merge.
