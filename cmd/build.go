package cmd

import (
	"fmt"

	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/validate"

	"github.com/spf13/cobra"
)

func newBuildCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "build",
		Short: "Build the task index database from markdown files",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			tasks, err := task.ParseDir(cfg.TasksDir)
			if err != nil {
				return fmt.Errorf("parsing tasks: %w", err)
			}

			// Validate all tasks
			hasErrors := false
			for _, t := range tasks {
				errs, warnings := t.ValidateWithLanes(cfg.Lanes)
				for _, w := range warnings {
					fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", w)
				}
				for _, e := range errs {
					fmt.Fprintf(cmd.ErrOrStderr(), "error: %s: %s\n", t.FilePath, e)
					hasErrors = true
				}
			}

			if hasErrors {
				return fmt.Errorf("validation failed, database not updated")
			}

			// Validate links
			linkErrs, linkWarnings := validate.Links(tasks)
			for _, w := range linkWarnings {
				fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", w)
			}
			if len(linkErrs) > 0 {
				for _, e := range linkErrs {
					fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
				}
				return fmt.Errorf("link validation failed, database not updated")
			}

			check, _ := cmd.Flags().GetBool("check")
			if check {
				fmt.Fprintf(cmd.OutOrStdout(), "Validated %d tasks from %s\n", len(tasks), cfg.TasksDir)
				return nil
			}

			s, err := openStore(cfg)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer s.Close()

			if err := s.Build(tasks); err != nil {
				return fmt.Errorf("building database: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Parsed %d tasks from %s\nBuilt database at %s\n", len(tasks), cfg.TasksDir, cfg.DBPath)
			return nil
		},
	}

	cmd.Flags().Bool("check", false, "validate only, do not write database")
	return cmd
}
