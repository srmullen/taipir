export interface Project {
  title: string
}

// Lane and Board mirror GET /api/boards (pkg/server/types.go). Boards and
// lanes are defined by the filesystem (ADR-0028): there is no unnamed
// default board, and every lane is a column.
export interface Lane {
  name: string
  // Display position from the Lane file; null when it sets none. Lanes
  // already arrive in display order, so the UI never sorts by this.
  order: number | null
  completed: boolean
}

export interface Board {
  name: string
  prefix: string
  description: string
  lanes: Lane[]
}

// The lane names of `board`, in display order — empty for no board ('') or
// a board name that matches no real board.
export function lanesForBoard(boards: Board[], board: string): string[] {
  return boards.find(b => b.name === board)?.lanes.map(l => l.name) ?? []
}

// `board` and `lane` are optional, unvalidated references: either may be
// empty, or name a board/lane that doesn't exist (ADR-0028).
export interface Task {
  name: string
  description?: string
  lane: string
  board?: string
  status?: string
  tags?: string
  created_at?: string
  created_by?: string
  assigned_to?: string
  priority?: string
  estimate?: string
  due_date?: string
  updated_at?: string
  parent?: string
  depends_on?: string
  related?: string
  file_path?: string
  body?: string
}

export interface CreateTaskRequest {
  name: string
  lane?: string
  board?: string
  description?: string
  status?: string
  tags?: string
  created_at?: string
  created_by?: string
  assigned_to?: string
  priority?: string
  estimate?: string
  due_date?: string
  parent?: string
  depends_on?: string
  related?: string
  body?: string
}

export type UpdateTaskRequest = CreateTaskRequest

// An explicit '' for `board` or `lane` clears it.
export interface PatchTaskRequest {
  description?: string | null
  lane?: string | null
  board?: string | null
  status?: string | null
  tags?: string | null
  assigned_to?: string | null
  priority?: string | null
  estimate?: string | null
  due_date?: string | null
  updated_at?: string | null
  parent?: string | null
  depends_on?: string | null
  related?: string | null
  body?: string | null
}

export interface TaskListFilters {
  lane?: string
  board?: string
  status?: string
  assigned?: string
  tags?: string
  priority?: string
  parent?: string
  // Only tasks on no existing lane: no board, no lane, or a board or lane that
  // does not exist.
  unassigned?: boolean
}

export interface User {
  name: string
  kind: string
  description?: string
  created_at?: string
  created_by?: string
  dir?: string
  body?: string
}

export interface CreateUserRequest {
  name: string
  kind: string
  description?: string
  created_at?: string
  created_by?: string
  body?: string
}

// PatchUserRequest deliberately excludes `name` — renaming a user means
// moving its directory, a different operation than a field update
// (mirrors pkg/server/types.go's PatchUserRequest, docs/adr/0022).
export interface PatchUserRequest {
  description?: string | null
  kind?: string | null
  body?: string | null
}

// LaneWorkflow is the shape of GET /api/lanes/{name}/workflow?board=<board>.
// `content` is the Lane file's body, and is empty for an empty Lane file.
export interface LaneWorkflow {
  lane: string
  board: string
  content: string
}

export interface Skill {
  name: string
}

// UserBundle is the shape of GET /api/users/{name}/bundle. Only `name` is
// used from each Skill on the web UI's read-only skills list — the bundle
// endpoint also inlines each skill's file contents, which this type doesn't
// model since nothing here renders them.
export interface UserBundle {
  name: string
  kind: string
  description?: string
  body?: string
  skills: Skill[]
}
