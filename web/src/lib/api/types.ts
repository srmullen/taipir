export interface Lane {
  name: string
  hidden: boolean
}

export interface Board {
  name: string
  lanes: Lane[]
  prefix: string
}

export function lanesForBoard(boards: Board[], board: string): string[] {
  return boards.find(b => b.name === board)?.lanes.map(l => l.name) ?? []
}

export function visibleLanesForBoard(boards: Board[], board: string): string[] {
  return boards.find(b => b.name === board)?.lanes.filter(l => !l.hidden).map(l => l.name) ?? []
}

export function hiddenLanesForBoard(boards: Board[], board: string): string[] {
  return boards.find(b => b.name === board)?.lanes.filter(l => l.hidden).map(l => l.name) ?? []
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
