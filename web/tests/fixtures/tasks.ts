import type { Board, Lane, Task, User } from '../../src/lib/api/types'

export const mockTasks: Task[] = [
  {
    name: 'task-alpha',
    description: 'First backlog item',
    lane: 'backlog',
    board: 'main',
    status: 'open',
    priority: 'low',
    assigned_to: '',
    tags: 'infra',
    created_at: '2026-01-01',
    created_by: 'alice',
    parent: '',
    depends_on: '',
    related: '',
    body: '# Task Alpha\n\nSome body text.',
  },
  {
    name: 'task-beta',
    description: 'In progress item',
    lane: 'in-progress',
    board: 'main',
    status: 'open',
    priority: 'high',
    assigned_to: 'bob',
    tags: 'feature',
    created_at: '2026-01-02',
    created_by: 'bob',
    parent: '',
    depends_on: '',
    related: 'task-alpha',
    body: '# Task Beta\n\nDepends on alpha.',
  },
  {
    name: 'task-gamma',
    description: 'Completed task',
    lane: 'done',
    board: 'main',
    status: 'complete',
    priority: 'medium',
    assigned_to: 'alice',
    tags: '',
    created_at: '2026-01-03',
    created_by: 'alice',
    parent: '',
    depends_on: '',
    related: '',
    body: '# Task Gamma\n\nAll done.',
  },
]

// A task exercising all three link fields at once, for TaskPage link-row tests.
export const mockTasksWithLinks: Task[] = [
  ...mockTasks,
  {
    name: 'task-delta',
    description: 'Links to alpha/beta/gamma',
    lane: 'todo',
    board: 'main',
    status: 'open',
    priority: 'medium',
    assigned_to: '',
    tags: '',
    created_at: '2026-01-05',
    created_by: 'carol',
    parent: 'task-alpha',
    depends_on: 'task-beta',
    related: 'task-gamma',
    body: '# Task Delta',
  },
]

// Names deliberately overlap mockTasks' pre-existing assigned_to values
// (alice/bob) so picker-selection tests and pre-populated-value tests share
// the same fixture data.
export const mockUsers: User[] = [
  { name: 'alice', kind: 'human', description: 'Backend engineer', created_at: '2026-01-01', created_by: 'admin' },
  { name: 'bob', kind: 'human', description: 'Frontend engineer', created_at: '2026-01-02', created_by: 'admin' },
  { name: 'agent-1', kind: 'agent', description: 'Triage agent', created_at: '2026-01-03', created_by: 'admin' },
]

// GET /api/users/{name}/bundle's skills, keyed by user name — only agent-1
// has any, matching the "agents may have skills, humans never do" shape.
export const mockUserBundles: Record<string, { name: string }[]> = {
  'agent-1': [{ name: 'triage' }],
}

// Builds a lane in GET /api/boards' wire shape. Lanes arrive already in
// display order; `order` is null for a lane whose Lane file sets none.
export function lane(name: string, order: number | null = null, completed = false): Lane {
  return { name, order, completed }
}

export const mockLanes: Lane[] = [
  lane('backlog', 1),
  lane('todo', 2),
  lane('in-progress', 3),
  lane('review', 4),
  lane('done', 5, true),
  lane('cancelled', 6, true),
]

// There is no unnamed default board (ADR-0028): every board is a real, named
// directory under boards_dir, so every fixture board has a name.
export const mockBoards: Board[] = [
  { name: 'main', prefix: 'MAIN', description: '', lanes: mockLanes },
]

export const mockBoardsMulti: Board[] = [
  { name: 'main', prefix: 'MAIN', description: '', lanes: mockLanes },
  {
    name: 'proja',
    prefix: 'PROJA',
    description: 'Project A',
    lanes: [lane('triage', 1), lane('shipped', null, true)],
  },
]

export const mockTasksMulti: Task[] = [
  ...mockTasks,
  {
    name: 'proja-task',
    description: 'Task in the proja board',
    lane: 'triage',
    board: 'proja',
    status: 'open',
    priority: 'medium',
    assigned_to: '',
    tags: '',
    created_at: '2026-01-04',
    created_by: 'carol',
    parent: '',
    depends_on: '',
    related: '',
    body: '# Proja Task',
  },
]
