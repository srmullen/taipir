export interface Project {
  title: string
}

export interface Lane {
  name: string
  hidden: boolean
  // Optional, not omitted from the real GET /api/boards response — kept
  // optional here only so fixtures/tests written before this field existed
  // don't all need updating; a missing value should be treated as false.
  has_workflow?: boolean
}

export interface Board {
  name: string
  lanes: Lane[]
  prefix: string
}

export function lanesForBoard(boards: Board[], board: string): string[] {
  return boards.find(b => b.name === board)?.lanes.map(l => l.name) ?? []
}

export function laneObjectsForBoard(boards: Board[], board: string): Lane[] {
  return boards.find(b => b.name === board)?.lanes ?? []
}

export function visibleLanesForBoard(boards: Board[], board: string): string[] {
  return laneObjectsForBoard(boards, board).filter(l => !l.hidden).map(l => l.name)
}

export function hiddenLanesForBoard(boards: Board[], board: string): string[] {
  return laneObjectsForBoard(boards, board).filter(l => l.hidden).map(l => l.name)
}

export function boardLabel(name: string): string {
  return name === '' ? 'Default' : name
}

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
  lane: string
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

export interface PatchTaskRequest {
  description?: string | null
  lane?: string | null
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

// LaneWorkflow is the shape of GET /api/lanes/{name}/workflow.
export interface LaneWorkflow {
  lane: string
  board?: string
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
