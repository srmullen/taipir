import type { Task, PatchTaskRequest } from './api/types'

// The subset of Task fields editable via a plain-input form (TaskForm's edit
// mode, TaskPage's edit mode). Excludes `name` (immutable after create) and
// `board` (immutable via PATCH).
export interface EditableFields {
  lane: string
  description: string
  status: string
  priority: string
  tags: string
  assigned_to: string
  estimate: string
  due_date: string
  parent: string
  depends_on: string
  related: string
  body: string
}

export function optStr(val: string): string | undefined {
  return val.trim() || undefined
}

// Diffs `fields` against `initial`, producing a PatchTaskRequest containing
// only the fields that actually changed.
export function buildPatch(initial: Partial<Task>, fields: EditableFields): PatchTaskRequest {
  const patch: PatchTaskRequest = {}
  if (fields.lane        !== (initial.lane        ?? '')) patch.lane        = fields.lane
  if (fields.description !== (initial.description ?? '')) patch.description = optStr(fields.description) ?? null
  if (fields.status      !== (initial.status      ?? '')) patch.status      = optStr(fields.status) ?? null
  if (fields.priority    !== (initial.priority    ?? '')) patch.priority    = optStr(fields.priority) ?? null
  if (fields.tags        !== (initial.tags        ?? '')) patch.tags        = optStr(fields.tags) ?? null
  if (fields.assigned_to !== (initial.assigned_to ?? '')) patch.assigned_to = optStr(fields.assigned_to) ?? null
  if (fields.estimate    !== (initial.estimate    ?? '')) patch.estimate    = optStr(fields.estimate) ?? null
  if (fields.due_date    !== (initial.due_date    ?? '')) patch.due_date    = optStr(fields.due_date) ?? null
  if (fields.parent      !== (initial.parent      ?? '')) patch.parent      = optStr(fields.parent) ?? null
  if (fields.depends_on  !== (initial.depends_on  ?? '')) patch.depends_on  = optStr(fields.depends_on) ?? null
  if (fields.related     !== (initial.related     ?? '')) patch.related     = optStr(fields.related) ?? null
  if (fields.body        !== (initial.body        ?? '')) patch.body        = optStr(fields.body) ?? null
  return patch
}
