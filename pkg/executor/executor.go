package executor

import (
	"context"
	"srmullen/taipir/pkg/task"
)

// Result describes the outcome of an executor run.
type Result int

const (
	ResultDone    Result = iota // task completed successfully
	ResultBlocked               // task is blocked and cannot proceed
	ResultFailed                // task failed (non-recoverable)
)

func (r Result) String() string {
	switch r {
	case ResultDone:
		return "done"
	case ResultBlocked:
		return "blocked"
	default:
		return "failed"
	}
}

// Executor runs a task in some execution environment.
type Executor interface {
	Execute(ctx context.Context, t *task.Task) (Result, error)
}
