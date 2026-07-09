package cmd

import (
	"fmt"
	"text/tabwriter"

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
				return fmt.Errorf("opening database: %w", err)
			}
			defer s.Close()

			var tasks []*task.Task

			lane, _ := cmd.Flags().GetString("lane")
			if lane != "" {
				tasks, err = s.QueryByLane(lane)
			} else {
				tasks, err = s.QueryAll()
			}
			if err != nil {
				return fmt.Errorf("querying tasks: %w", err)
			}

			// Filter by any specified attributes
			statusFilter, _ := cmd.Flags().GetString("status")
			assignedFilter, _ := cmd.Flags().GetString("assigned")
			tagsFilter, _ := cmd.Flags().GetString("tags")
			priorityFilter, _ := cmd.Flags().GetString("priority")
			parentFilter, _ := cmd.Flags().GetString("parent")
			boardFilter, _ := cmd.Flags().GetString("board")
			if statusFilter != "" || assignedFilter != "" || tagsFilter != "" || priorityFilter != "" || parentFilter != "" || boardFilter != "" {
				var filtered []*task.Task
				for _, t := range tasks {
					if statusFilter != "" && t.Status != statusFilter {
						continue
					}
					if assignedFilter != "" && t.AssignedTo != assignedFilter {
						continue
					}
					if tagsFilter != "" && !task.ContainsValue(t.Tags, tagsFilter) {
						continue
					}
					if priorityFilter != "" && t.Priority != priorityFilter {
						continue
					}
					if parentFilter != "" && t.Parent != parentFilter {
						continue
					}
					if boardFilter != "" && t.Board != boardFilter {
						continue
					}
					filtered = append(filtered, t)
				}
				tasks = filtered
			}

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
	cmd.Flags().String("board", "", "filter by board (omit to combine all boards)")
	return cmd
}
