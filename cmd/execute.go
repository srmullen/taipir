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
			// Stop-gap until fs-boards-execute-completed-lanes: the old
			// lane-name and lane-position conventions, applied to the lanes
			// of the task's own board now that taipir.toml has none.
			lanes, err := boardLaneNames(cfg, t.Board)
			if err != nil {
				return err
			}
			completedLanes := completedLaneSet(lanes)
			for _, b := range blockers {
				if !completedLanes[b.Lane] {
					return fmt.Errorf("task %q is blocked by %q (lane: %s)", name, b.Name, b.Lane)
				}
			}

			// Move to in-progress
			if len(lanes) > 2 {
				t.Lane = lanes[2] // third lane by convention
				if err := writeAndSync(t, st); err != nil {
					return fmt.Errorf("moving task to in-progress: %w", err)
				}
			}

			// Resolve executor type
			execType := t.Executor
			if execType == "" {
				execType = "local"
			}

			// Build the executor
			ex, err := buildExecutor(execType, cfg, st, lanes)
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

// boardLaneNames returns the names of board's lanes in lane order, or none
// when the task has no board or names one that does not exist.
func boardLaneNames(cfg *config.Config, board string) ([]string, error) {
	b, ok, err := boards.Get(cfg.BoardsDir, board)
	if err != nil {
		return nil, fmt.Errorf("reading board %q: %w", board, err)
	}
	if !ok {
		return nil, nil
	}
	names := make([]string, len(b.Lanes))
	for i, l := range b.Lanes {
		names[i] = l.Name
	}
	return names, nil
}

// buildExecutor constructs the right Executor from config. lanes are the
// lanes of the task's board; with too few of them the executor leaves the
// task's lane alone.
func buildExecutor(execType string, cfg *config.Config, st store.Store, lanes []string) (executor.Executor, error) {
	switch execType {
	case "local":
		ec := cfg.Executors[execType] // zero value if absent
		blockedLane := ""
		if len(lanes) > 1 {
			blockedLane = lanes[1] // second lane = todo / ready
		}
		return &executor.LocalExecutor{
			ScriptDir:   ec.ScriptDir,
			DoneLane:    resolveDoneLane(lanes),
			BlockedLane: blockedLane,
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

// completedLaneSet returns a set of lane names that are considered "done".
func completedLaneSet(lanes []string) map[string]bool {
	set := make(map[string]bool)
	for _, l := range lanes {
		if l == "done" || l == "complete" || l == "finished" || l == "shipped" {
			set[l] = true
		}
	}
	// Fallback: treat the second-to-last lane as done if no match
	if len(set) == 0 && len(lanes) >= 2 {
		set[lanes[len(lanes)-2]] = true
	}
	return set
}

// resolveDoneLane returns the first lane whose name looks like "done".
func resolveDoneLane(lanes []string) string {
	for _, l := range lanes {
		if l == "done" || l == "complete" || l == "finished" || l == "shipped" {
			return l
		}
	}
	if len(lanes) >= 2 {
		return lanes[len(lanes)-2]
	}
	if len(lanes) == 1 {
		return lanes[0]
	}
	return ""
}
