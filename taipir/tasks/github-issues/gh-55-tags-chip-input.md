---
name: gh-55-tags-chip-input
description: Tags chip input with free-entry autocomplete
lane: review
tags: frontend
created-at: "2026-07-23"
created-by: Claude
priority: medium
parent: gh-49-task-detail-page
depends-on: gh-51-task-detail-edit-mode,gh-54-link-pickers
---

Source: https://github.com/srmullen/taipir/issues/55

## What to build

Replace the plain comma-separated text input for `tags` in `TaskPage` edit mode (from #51) with a chip-style input that suggests existing tag values but still accepts brand-new, free-typed tags.

- Suggestions come from the set of distinct tag values found across the same client-side task list fetch used for the link pickers (#54) — splitting each task's comma-separated `tags` field into individual values.
- Unlike the link pickers, this is an open vocabulary: typing a value that doesn't match any suggestion is still accepted as a new tag.
- Saving joins the chip values back into the comma-separated string format the existing API expects, unchanged on the wire.

## Acceptance criteria

- [x] Typing into the Tags field suggests tag values already used on other tasks
- [x] Selecting a suggestion adds it as a chip; multiple tags can be added
- [x] Typing a value not matching any suggestion is still accepted as a new tag chip on confirm (e.g. Enter/comma)
- [x] Existing comma-separated tags on a task load correctly as pre-populated chips when entering edit mode
- [x] Saving joins chip values back into the comma-separated string format the existing API expects
- [x] Playwright e2e coverage: tag suggestion filtering, selecting a suggested tag, free-typing a brand-new tag not in the suggestion list, round-trip save as the correct comma-separated payload

## Blocked by

- #51 (gh-51-task-detail-edit-mode)
