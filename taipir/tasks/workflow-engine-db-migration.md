---
name: workflow-engine-db-migration
description: Add state and type columns to the SQLite schema so statechart state is stored separately from the legacy lane column.
lane: backlog
tags: database, workflow
created-at: 2026-03-16
created-by: Claude
parent: workflow-engine-epic
---

# Goals

- Add `state TEXT` and `type TEXT` columns to the `tasks` table.
- Write a migration that populates `state` from `lane` for existing rows.
- Update `toUpsertParams` and `fromRow` to use the new columns.
- Deprecate the `lane` column (keep it for backward compat with existing tooling; populate it from `state` on write).
