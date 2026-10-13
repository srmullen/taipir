import type { Task, PatchTaskRequest } from './api/types'

// The subset of Task fields editable via TaskPage's edit mode. Excludes
// `name` (immutable after create). `board` and `lane` may each be '' (none).
export interface EditableFields {
  board: string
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

// `parent`/`depends_on`/`related`/`tags` are comma-separated strings on the
// wire (CreateTaskRequest/PatchTaskRequest, mirroring the backend's own
// splitCSV in pkg/task/task.go); split/join here is the single boundary
// between that format and in-memory string[] lists.
export function splitCSV(val?: string): string[] {
  if (!val) return []
  return val.split(',').map(s => s.trim()).filter(Boolean)
}

export function joinCSV(values: string[]): string {
  return values.join(', ')
}

// The distinct, sorted set of tags across `tasks` — used to seed a TagInput's
// autocomplete candidates (TaskPage, BoardView, ListView all derive this the
// same way from an unfiltered task list, per ADR-0017).
export function distinctTags(tasks: Task[]): string[] {
  return Array.from(new Set(tasks.flatMap(t => splitCSV(t.tags)))).sort()
}

// Diffs `fields` against `initial`, producing a PatchTaskRequest containing
// only the fields that actually changed. `board` and `lane` are sent as-is,
// so clearing either one patches it to '' (which the server treats as
// "clear") and an untouched dangling value is never rewritten.
export function buildPatch(initial: Partial<Task>, fields: EditableFields): PatchTaskRequest {
  const patch: PatchTaskRequest = {}
  if (fields.board       !== (initial.board       ?? '')) patch.board       = fields.board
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
