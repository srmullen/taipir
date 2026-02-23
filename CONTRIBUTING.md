# Contributing to taipir

## Development setup

Requires Go 1.23+.

```sh
git clone https://github.com/srmullen/taipir.git
cd taipir
go build ./...
go test ./...
```

## Running checks locally

Before opening a PR, run the same checks that CI runs:

```sh
go build ./...   # must compile cleanly
go vet ./...     # must produce no warnings
go test ./...    # all tests must pass
```

## Opening a pull request

1. Create a branch from `main`.
2. Make your changes and push to your branch.
3. Open a PR against `main`.
4. CI must pass (all matrix jobs green) before the PR can be merged.
5. At least one approving review is required before merge.
6. Direct pushes to `main` are not allowed.

## Branch protection

The `main` branch has the following protection rules applied:

| Setting | Value |
|---------|-------|
| Require a pull request before merging | ✅ |
| Required approvals | 1 |
| Require status checks to pass before merging | ✅ |
| Required status check | `Test (ubuntu-latest, Go 1.23.4)` |
| Require branches to be up to date before merging | ✅ |
| Do not allow bypassing the above settings | ✅ |

### Applying / re-applying via GitHub CLI

A repo admin can apply these rules with:

```sh
gh api repos/srmullen/taipir/branches/main/protection \
  --method PUT \
  --field 'required_status_checks={"strict":true,"contexts":["Test (ubuntu-latest, Go 1.23.4)"]}' \
  --field enforce_admins=true \
  --field 'required_pull_request_reviews={"required_approving_review_count":1}' \
  --field restrictions=null
```

> **Note:** the exact status check name (`Test (ubuntu-latest, Go 1.23.4)`) comes
> from the `name` field of the job in `.github/workflows/ci.yml`. After CI has
> run at least once, GitHub will also offer the check names as autocomplete in the
> branch protection settings UI under **Settings → Branches**.
