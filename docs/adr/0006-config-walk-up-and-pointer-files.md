# Project resolution walks up the directory tree and supports pointer files

Every command but `init` used to require running from the exact directory containing `taipir.toml`; anywhere else, `config.Load` silently fell back to defaults relative to cwd rather than erroring. We changed resolution to walk up from cwd (or an explicit `--root`) to the filesystem root looking for `taipir.toml`, and made "nothing found" a hard error — matching how `git` behaves outside a repo, and preventing commands from silently operating on the wrong `./tasks`. We deliberately climb all the way to `/` with no repo-boundary stop: taipir has no actual git dependency anywhere in the code, so stopping at `.git` would introduce one and break usage without git.

We also added pointer files: a `taipir.toml` containing only `project_dir` redirects resolution to another directory's `taipir.toml`, letting a project's config and tasks live in a separate repo from the code that references it (e.g. a code repo holds a pointer at its root; the tasks repo holds the real config). We reused the `taipir.toml` filename rather than inventing a second one — modeled on git's `.git`-file-as-worktree-pointer — so walk-up only ever searches for one name. Pointers resolve exactly one hop (a pointer to a pointer is an error, so no cycle detection is needed), `project_dir` is relative to the pointer file's own directory, and a file mixing `project_dir` with real config fields is rejected rather than guessing intent.

We considered a global fallback (env var or `~/.config/taipir/default`) for running taipir from a directory with no ancestor config at all, but left it out of scope — walk-up plus a single pointer hop already covers the stated use case, and a fallback can be added later if it turns out to be needed.

## Status

accepted
