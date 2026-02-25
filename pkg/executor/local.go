package executor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"srmullen/taipir/pkg/task"
)

// LocalExecutor runs a task by invoking a shell script on the local machine.
type LocalExecutor struct {
	// ScriptDir is the directory containing the run script.
	// Defaults to ".taipir/executors/local" relative to the working directory.
	ScriptDir string

	// DoneLane is the lane to move the task to on success.
	DoneLane string

	// BlockedLane is the lane to move the task to on exit code 2.
	BlockedLane string

	// WriteTask persists an updated task file and syncs the DB.
	// Callers inject this to avoid circular imports.
	WriteTask func(t *task.Task) error
}

func (e *LocalExecutor) Execute(ctx context.Context, t *task.Task) (Result, error) {
	script, err := e.findScript()
	if err != nil {
		return ResultFailed, err
	}

	cmd := exec.CommandContext(ctx, script)
	cmd.Env = append(os.Environ(), TaskEnv(t)...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	runErr := cmd.Run()

	if runErr == nil {
		// exit 0 — done
		if e.WriteTask != nil && e.DoneLane != "" {
			t.Lane = e.DoneLane
			_ = e.WriteTask(t)
		}
		return ResultDone, nil
	}

	if exitErr, ok := runErr.(*exec.ExitError); ok {
		if exitErr.ExitCode() == 2 {
			// exit 2 — blocked
			if e.WriteTask != nil && e.BlockedLane != "" {
				t.Lane = e.BlockedLane
				_ = e.WriteTask(t)
			}
			return ResultBlocked, nil
		}
	}

	return ResultFailed, fmt.Errorf("script exited with error: %w", runErr)
}

func (e *LocalExecutor) findScript() (string, error) {
	dir := e.ScriptDir
	if dir == "" {
		dir = filepath.Join(".taipir", "executors", "local")
	}

	candidates := []string{filepath.Join(dir, "run.sh")}
	if runtime.GOOS == "windows" {
		candidates = append(candidates, filepath.Join(dir, "run.bat"))
	}

	for _, p := range candidates {
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("no run script found in %s (looked for run.sh / run.bat)", dir)
}
