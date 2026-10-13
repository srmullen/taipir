package store

import "srmullen/taipir/pkg/task"

// BoardLane names one lane of one board. A lane belongs to a single board,
// so a lane name means nothing without the board it is on.
type BoardLane struct {
	Board string
	Lane  string
}

// Store defines the contract for task persistence backends.
type Store interface {
	// Close releases any resources held by the store.
	Close() error

	// Build drops all existing data and inserts the provided tasks.
	Build(tasks []*task.Task) error

	// Upsert inserts or updates a single task.
	Upsert(t *task.Task) error

	// QueryAll returns all tasks.
	QueryAll() ([]*task.Task, error)

	// QueryByName returns a single task by name, or an error if not found.
	QueryByName(name string) (*task.Task, error)

	// QueryByLane returns all tasks in the given lane.
	QueryByLane(lane string) ([]*task.Task, error)

	// QueryByBoard returns all tasks whose board is the given name. An
	// empty name matches the tasks that name no board.
	QueryByBoard(board string) ([]*task.Task, error)

	// Children returns all tasks whose parent is the given name.
	Children(parentName string) ([]*task.Task, error)

	// Blockers returns the tasks that block the given task (its depends-on list resolved).
	Blockers(taskName string) ([]*task.Task, error)

	// Unblocked returns tasks with no dependencies or whose dependencies
	// are all complete. A dependency is complete when its own board and
	// lane are one of the completed pairs; one with no board, no lane, a
	// pair not listed, or no task behind its name is not. The caller reads
	// the pairs from the boards module, so the store stays unaware of the
	// filesystem.
	Unblocked(completed []BoardLane) ([]*task.Task, error)

	// Unassigned returns the tasks that are on no column: those with no
	// board, no lane, or a board and lane that are not one of the existing
	// pairs. The caller reads the pairs from the boards module, so the
	// store stays unaware of the filesystem.
	Unassigned(existing []BoardLane) ([]*task.Task, error)

	// Delete removes a task by name. Returns nil if the task did not exist.
	Delete(name string) error
}
