---
name: cli-should-error-if-no-build
description: If no db exists sync/create/list command should error.
lane: todo
tags: enhancement
created-at: "2026-02-24"
created-by: srmullen
---

# Description

I ran `taipir list` in a directory that was not configured for taipir. It created a db file and showed my an empty list. Instead it should have given me an error that I wasn't in a taipir project.

## Requirements

- Error when `sync` is called in non taipir directory.
- Error when `list` is called in non taipir directory.
- Error when `create` is called in non taipir directory.

## Considerations

- Where can the taipir tool be run? Is it only in the directory with the .taipir.toml config file? It would be best if it could be run in any subdirectory of the taipir project.
