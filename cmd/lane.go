package cmd

import (
	"fmt"

	"srmullen/taipir/pkg/boards"

	"github.com/spf13/cobra"
)

// newLaneCmd groups lane-scoped operations under a nested command, mirroring
// newUserCmd's noun-then-verb grouping so later lane operations have
// somewhere to live alongside this first one.
func newLaneCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "lane",
		Short: "Lane-scoped operations",
	}
	cmd.AddCommand(newLaneWorkflowCmd())
	return cmd
}

// newLaneWorkflowCmd prints a Lane workflow: the body of the lane's Lane
// file, read through pkg/boards the same way 'taipir show' reads a task
// directly rather than through 'taipir server'. A lane belongs to a board,
// so --board is required. See
// docs/adr/0028-filesystem-defined-boards-and-lanes.md.
func newLaneWorkflowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow <lane-name>",
		Short: "Print a lane's workflow",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			lane := args[0]
			board, _ := cmd.Flags().GetString("board")

			l, found, err := boards.GetLane(cfg.BoardsDir, board, lane)
			if err != nil {
				return fmt.Errorf("reading workflow: %w", err)
			}
			if !found {
				return fmt.Errorf("no lane %q on board %q", lane, board)
			}

			fmt.Fprint(cmd.OutOrStdout(), l.Workflow)
			return nil
		},
	}

	cmd.Flags().String("board", "", "the board the lane belongs to (required)")
	cmd.MarkFlagRequired("board")
	return cmd
}
