package cmd

import (
	"fmt"
	"text/tabwriter"

	"srmullen/taipir/pkg/boards"
	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/task"

	"github.com/spf13/cobra"
)

func newListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List tasks from the database",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			if err := requireDB(cfg); err != nil {
				return err
			}

			s, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			var tasks []*task.Task

			lane, _ := cmd.Flags().GetString("lane")
			boardFilter, _ := cmd.Flags().GetString("board")
			unassigned, _ := cmd.Flags().GetBool("unassigned")
			switch {
			case unassigned:
				var existing []store.BoardLane
				existing, err = existingLanes(cfg)
				if err != nil {
					return err
				}
				tasks, err = s.Unassigned(existing)
			case lane != "":
				tasks, err = s.QueryByLane(lane)
			case boardFilter != "":
				tasks, err = s.QueryByBoard(boardFilter)
			default:
				tasks, err = s.QueryAll()
			}
			if err != nil {
				return fmt.Errorf("querying tasks: %w", err)
			}

			statusFilter, _ := cmd.Flags().GetString("status")
			assignedFilter, _ := cmd.Flags().GetString("assigned")
			tagsFilter, _ := cmd.Flags().GetString("tags")
			priorityFilter, _ := cmd.Flags().GetString("priority")
			parentFilter, _ := cmd.Flags().GetString("parent")

			f := task.Filter{
				Status:     statusFilter,
				AssignedTo: assignedFilter,
				Tags:       tagsFilter,
				Priority:   priorityFilter,
				Parent:     parentFilter,
				Board:      boardFilter,
				Lane:       lane,
			}
			tasks = f.Apply(tasks)

			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tLANE\tBOARD\tSTATUS\tASSIGNED\tPRIORITY")
			for _, t := range tasks {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\t%s\t%s\n",
					t.Name, t.Lane, t.Board, t.Status, t.AssignedTo, t.Priority)
			}
			w.Flush()

			return nil
		},
	}

	cmd.Flags().String("lane", "", "filter by lane")
	cmd.Flags().String("status", "", "filter by status")
	cmd.Flags().String("assigned", "", "filter by assigned person")
	cmd.Flags().String("tags", "", "filter by tag (CSV-aware, e.g. --tags planning)")
	cmd.Flags().String("priority", "", "filter by priority (exact match)")
	cmd.Flags().String("parent", "", "filter by parent task name (exact match)")
	cmd.Flags().String("board", "", "filter by board (omit to list every task)")
	cmd.Flags().Bool("unassigned", false, "only tasks on no column: no board, no lane, or a board or lane that does not exist")
	return cmd
}

// existingLanes returns every lane of every board in boards_dir. A task is
// on a column when its own board and lane are one of them.
func existingLanes(cfg *config.Config) ([]store.BoardLane, error) {
	all, err := boards.List(cfg.BoardsDir)
	if err != nil {
		return nil, fmt.Errorf("reading boards: %w", err)
	}
	var existing []store.BoardLane
	for _, b := range all {
		for _, l := range b.Lanes {
			existing = append(existing, store.BoardLane{Board: b.Name, Lane: l.Name})
		}
	}
	return existing, nil
}
