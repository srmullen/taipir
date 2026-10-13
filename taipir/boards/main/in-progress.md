---
order: 3
---

# In-Progress Lane Workflow

A task in this lane is actively being worked.

## Steps

1. Use the `implement` skill to carry out the task's requirements.
2. On successful completion:
   - Move the task to the `review` lane: edit `lane: review` in the task's
     frontmatter and run `taipir sync <file>` — or `PATCH
     /api/tasks/{name}` with `{"lane": "review"}`.
   - Commit the task file and the implementation changes to git.
   - Stop working. Do not pick up another task automatically.
3. If the task cannot be completed, or requires input you don't have:
   - Add `blocked` to the task's `tags` field (comma-separated; keep any
     existing tags).
   - Append a note under a `## Comments` heading in the task body
     explaining specifically what's blocking it and what's needed to
     unblock it.
   - Run `taipir sync <file>` (or `PATCH /api/tasks/{name}`) and stop
     working. Leave the task in `in-progress` — do not move it to
     `review`.
4. If you discover an issue unrelated to this task while implementing it,
   don't act on it. Instead, record it as a new backlog task:
   `taipir create --name <slug> --board main --lane backlog --description
   "..."` (or `POST /api/tasks` with `"board": "main"`), so it can be
   triaged separately.
