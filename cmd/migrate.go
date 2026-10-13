package cmd

import (
	"fmt"
	"path/filepath"

	"srmullen/taipir/pkg/migrate"

	"github.com/spf13/cobra"
)

func newMigrateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Convert a project whose taipir.toml declares lanes or boards to the boards_dir layout",
		Long: `Convert a legacy project — one whose taipir.toml has 'lanes' or 'boards'
keys — to the layout where boards and lanes are files under boards_dir.

Each old board becomes a directory under boards_dir and each of its lanes a
Lane file, in the same order, with the lane's workflows/<lane>.md as its
body. Lanes the old 'taipir execute' treated as done are marked
'completed: true'. Every task moves into the flat tasks_dir with 'board:'
set to its old board; no task's lane changes. 'lanes' and 'boards' are
removed from taipir.toml, 'boards_dir' is added, and the index is rebuilt.

The old default board (top-level 'lanes', and the tasks directly in
tasks_dir) needs a name: pass it with --default-board. boards_dir is a
'boards' directory beside tasks_dir unless --boards-dir says otherwise.

Everything is checked before anything is written. Commit or back up the
project first: the migration edits and moves files in place.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, resolved, err := findProject(cmd)
			if err != nil {
				return err
			}

			opts := migrate.Options{}
			opts.DefaultBoard, _ = cmd.Flags().GetString("default-board")
			if dir, _ := cmd.Flags().GetString("boards-dir"); dir != "" {
				if !filepath.IsAbs(dir) {
					dir = filepath.Join(cwd, dir)
				}
				opts.BoardsDir = dir
			}

			res, err := migrate.Run(resolved.Dir, opts)
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Migrated %s\n", res.ConfigPath)
			for _, b := range res.Boards {
				fmt.Fprintf(out, "  board %s: %d lanes, %d tasks\n", b.Name, b.Lanes, b.Tasks)
			}
			fmt.Fprintf(out, "Set board on %d tasks in %s\n", res.Tasks(), res.TasksDir)
			fmt.Fprintf(out, "Removed lanes and boards from taipir.toml; boards_dir = %q\n", res.BoardsDir)
			for _, n := range res.Notes {
				fmt.Fprintf(out, "note: %s\n", n)
			}

			cfg, err := loadConfig(cmd)
			if err != nil {
				return fmt.Errorf("the project was migrated, but its config does not load: %w", err)
			}
			if err := buildIndex(cmd, cfg, false); err != nil {
				return fmt.Errorf("the project was migrated, but the index could not be rebuilt; fix the problem and run 'taipir build': %w", err)
			}
			return nil
		},
	}

	cmd.Flags().String("default-board", "", "name for the board that receives the old default board's lanes and tasks")
	return cmd
}
