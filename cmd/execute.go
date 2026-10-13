package cmd

import (
	"context"
	"fmt"
	"os"

	"srmullen/taipir/pkg/boards"
	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/executor"
	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/task"

	"github.com/spf13/cobra"
)

func newExecuteCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "execute <task-name>",
		Short: "Execute a task using its configured executor",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}
			if err := requireDB(cfg); err != nil {
				return err
			}

			st, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer st.Close()

			name := args[0]
			t, err := st.QueryByName(name)
			if err != nil {
				return err
			}

			// Check blockers
			blockers, err := st.Blockers(name)
			if err != nil {
				return err
			}
			completed, err := completedLanes(cfg)
			if err != nil {
				return err
			}
			for _, b := range blockers {
				if !completed[store.BoardLane{Board: b.Board, Lane: b.Lane}] {
					return fmt.Errorf("task %q is blocked by %q (board: %s, lane: %s)", name, b.Name, b.Board, b.Lane)
				}
			}

			doneLane, err := firstCompletedLane(cfg, t.Board)
			if err != nil {
				return err
			}

			// Resolve executor type
			execType := t.Executor
			if execType == "" {
				execType = "local"
			}

			// Build the executor
			ex, err := buildExecutor(execType, cfg, st, doneLane)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Executing task %q with executor %q\n", name, execType)

			result, err := ex.Execute(context.Background(), t)

			fmt.Fprintf(cmd.OutOrStdout(), "Result: %s\n", result)
			if err != nil {
				fmt.Fprintf(cmd.OutOrStdout(), "Error: %v\n", err)
			}
			return err
		},
	}
	return cmd
}

// completedLanes returns every lane marked `completed` across the project's
// boards. A task is finished when its own board and lane are one of them,
// which a task with no board, no lane, or a dangling reference never is.
func completedLanes(cfg *config.Config) (map[store.BoardLane]bool, error) {
	all, err := boards.List(cfg.BoardsDir)
	if err != nil {
		return nil, fmt.Errorf("reading boards: %w", err)
	}
	completed := make(map[store.BoardLane]bool)
	for _, b := range all {
		for _, l := range b.Lanes {
			if l.Completed {
				completed[store.BoardLane{Board: b.Name, Lane: l.Name}] = true
			}
		}
	}
	return completed, nil
}

// firstCompletedLane returns the name of board's first `completed` lane in
// lane order. It is empty when the task has no board, names one that does
// not exist, or the board has no completed lane.
func firstCompletedLane(cfg *config.Config, board string) (string, error) {
	if board == "" {
		return "", nil
	}
	b, ok, err := boards.Get(cfg.BoardsDir, board)
	if err != nil {
		return "", fmt.Errorf("reading board %q: %w", board, err)
	}
	if !ok {
		return "", nil
	}
	for _, l := range b.Lanes {
		if l.Completed {
			return l.Name, nil
		}
	}
	return "", nil
}

// buildExecutor constructs the right Executor from config. doneLane is the
// lane a successfully executed task moves to; when empty the executor leaves
// the task's lane alone.
func buildExecutor(execType string, cfg *config.Config, st store.Store, doneLane string) (executor.Executor, error) {
	switch execType {
	case "local":
		ec := cfg.Executors[execType] // zero value if absent
		return &executor.LocalExecutor{
			ScriptDir: ec.ScriptDir,
			DoneLane:  doneLane,
			WriteTask: func(t *task.Task) error {
				return writeAndSync(t, st)
			},
		}, nil
	default:
		return nil, fmt.Errorf("unknown executor type %q", execType)
	}
}

// writeAndSync writes the task's .md file and syncs it to the DB.
func writeAndSync(t *task.Task, st store.Store) error {
	content := task.Format(*t)
	if err := os.WriteFile(t.FilePath, []byte(content), 0644); err != nil {
		return fmt.Errorf("writing task file: %w", err)
	}
	return st.Upsert(t)
}
