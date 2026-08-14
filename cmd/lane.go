package cmd

import (
	"fmt"
	"slices"

	"srmullen/taipir/pkg/laneworkflow"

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

// newLaneWorkflowCmd reads a lane's workflow doc directly via
// pkg/laneworkflow, the same way 'taipir show' reads a task directly against
// the filesystem/store rather than through 'taipir server'. See
// docs/adr/0026-lane-workflow-docs.md.
func newLaneWorkflowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "workflow <lane-name>",
		Short: "Print a lane's workflow doc",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			lane := args[0]
			board, _ := cmd.Flags().GetString("board")

			bc, ok := cfg.ResolveBoard(board)
			if !ok {
				return fmt.Errorf("board %q is not configured", board)
			}

			lanes := bc.Lanes.Names()
			if len(lanes) > 0 && !slices.Contains(lanes, lane) {
				return fmt.Errorf("lane %q is not configured; valid lanes: %v", lane, lanes)
			}

			content, found, err := laneworkflow.Read(bc.Dir, lane)
			if err != nil {
				return fmt.Errorf("reading workflow: %w", err)
			}
			if !found {
				if board == "" {
					return fmt.Errorf("no workflow doc for lane %q", lane)
				}
				return fmt.Errorf("no workflow doc for lane %q on board %q", lane, board)
			}

			fmt.Fprint(cmd.OutOrStdout(), content)
			return nil
		},
	}

	cmd.Flags().String("board", "", "read the workflow from this board (default board if omitted)")
	return cmd
}
