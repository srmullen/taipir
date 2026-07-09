package cmd

import (
	"fmt"

	"srmullen/taipir/pkg/task"

	"github.com/spf13/cobra"
)

func newSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync <file>",
		Short: "Sync a single task file to the database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			if err := requireDB(cfg); err != nil {
				return err
			}

			t, err := task.ParseFile(args[0])
			if err != nil {
				return fmt.Errorf("parsing file: %w", err)
			}

			board, err := cfg.BoardForFile(args[0])
			if err != nil {
				return fmt.Errorf("resolving board: %w", err)
			}
			t.Board = board

			errs := t.Validate()
			if len(errs) > 0 {
				for _, e := range errs {
					fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
				}
				return fmt.Errorf("validation failed")
			}

			s, err := openStore(cfg)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer s.Close()

			if err := s.Upsert(t); err != nil {
				return fmt.Errorf("syncing task: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Synced task %q to database\n", t.Name)
			return nil
		},
	}
}
