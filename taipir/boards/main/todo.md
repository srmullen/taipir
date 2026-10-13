---
order: 2
---

# Todo Lane Workflow

`todo` is a holding stage. A task sitting here has been triaged and is
ready to be picked up, but should not be implemented from this lane
directly.

## Steps

1. Move the task to the `in-progress` lane: edit `lane: in-progress` in the
   task's frontmatter and run `taipir sync <file>` — or
   `PATCH /api/tasks/{name}` with `{"lane": "in-progress"}` against a
   running `taipir server`.
2. Fetch the `in-progress` lane's workflow (`taipir lane workflow
   in-progress --board main`, or
   `GET /api/lanes/in-progress/workflow?board=main`) and follow it.

Do not start implementation work while the task is still in `todo`.
