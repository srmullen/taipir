---
name: edit-tags-from-task
description: Edit a tasks tags without needing to open the edit modal.
board: main
lane: backlog
created-at: "2026-12-21"
created-by: seanmullen
assigned-to: sean
priority: low
---

Currently if a user wants to edit a task they need to click the edit button which opens a modal edit screen.

The individual fields on the task should be editable individually without opening the edit modal. By default each field should be read-only as it is right now, but an edit icon should be added next to each input. When the icon is clicked the field should convert to the correct style input. It should be focused. When the focus leaves the input the value should be saved if it is a valid input.
