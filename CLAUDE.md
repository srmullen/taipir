# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Taipir is a task manager for agents and humans. Tasks are represented as Markdown files, with a SQLite database built from those files to enable status querying. Tasks support linking, Git-based persistence, and multiple states/swim-lanes/columns (Kanban-style).

## Tech Stack

- **Language**: Go 1.23.4
- **Module**: `srmullen/taipir`
- **Database**: SQLite (planned)

## Build & Run Commands

```bash
go build ./...        # Build
go run ./main.go      # Run
go test ./...         # Run all tests
go test ./pkg/...     # Run tests in a specific package
go test -run TestName # Run a single test by name
go vet ./...          # Static analysis
```

## Architecture

Early-stage project. Current entry point is `main.go` at the repository root. No package structure has been established yet.

### Core Concepts (from README)

- **Tasks as Markdown**: Each task is a `.md` file
- **SQLite index**: A database built from markdown files for fast querying
- **Git integration**: Task files are committed to Git
- **Task linking**: Tasks can reference/depend on each other
- **States/columns**: Tasks can occupy multiple swim-lanes
