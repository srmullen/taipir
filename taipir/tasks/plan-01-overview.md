---
name: plan-01-overview
description: Implementation plan overview for task markdown file structure
board: main
lane: done
status: complete
tags: plan, task-01
created-at: 2026-02-16
created-by: Claude
parent: task-01
---

# Plan: Task Markdown File Structure - Overview

This plan implements the goals described in `task-01.md`. It is broken into 5 phases, each with its own plan file:

| Phase | File | Summary |
|-------|------|---------|
| 1 | `plan-01a-frontmatter.md` | Define the task markdown format and frontmatter schema |
| 2 | `plan-01b-parser.md` | Build the Go package that parses task markdown files |
| 3 | `plan-01c-database.md` | SQLite schema and database layer |
| 4 | `plan-01d-cli.md` | CLI commands (`build`, `sync`, config) |
| 5 | `plan-01e-linking.md` | Task linking (parent/child/related) |

## Guiding Principles

- **Markdown is the source of truth.** The SQLite database is a derived index; it can always be rebuilt from the files.
- **Keep frontmatter minimal but sufficient.** Required fields are few; optional fields are many.
- **Links are expressed in frontmatter**, not parsed from markdown body text. This keeps parsing simple and the database schema clean.
- **Configuration lives in a `.taipir.toml` file** at the project root, keeping CLI flags to a minimum.
