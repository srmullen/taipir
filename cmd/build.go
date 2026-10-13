package cmd

import (
	"fmt"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"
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

			check, _ := cmd.Flags().GetBool("check")
			return buildIndex(cmd, cfg, check)
		},
	}

	cmd.Flags().Bool("check", false, "validate only, do not write database")
	return cmd
}

// buildIndex parses and validates every task and user of the project, then
// discards and rebuilds the index from them. With check set it stops after
// validating and writes nothing.
func buildIndex(cmd *cobra.Command, cfg *config.Config, check bool) error {
	users, err := parseAndValidateUsers(cmd, cfg)
	if err != nil {
		return err
	}

	tasks, err := parseAndValidateTasks(cmd, cfg, users)
	if err != nil {
		return err
	}

	if check {
		fmt.Fprintf(cmd.OutOrStdout(), "Validated %d tasks from %s\n", len(tasks), cfg.TasksDir)
		fmt.Fprintf(cmd.OutOrStdout(), "Validated %d users from %s\n", len(users), cfg.UsersDir)
		return nil
	}

	s, err := openStoreForRebuild(cfg)
	if err != nil {
		return err
	}
	defer s.Close()

	if err := s.Build(tasks); err != nil {
		return fmt.Errorf("building database: %w", err)
	}
	if err := s.UserStore().Build(users); err != nil {
		return fmt.Errorf("building database: %w", err)
	}

	fmt.Fprintf(cmd.OutOrStdout(), "Parsed %d tasks from %s\nParsed %d users from %s\nBuilt database at %s\n",
		len(tasks), cfg.TasksDir, len(users), cfg.UsersDir, cfg.DBPath)
	return nil
}

// parseAndValidateTasks parses every task under cfg.TasksDir, validates each
// task, the cross-task links between them, and each task's assigned-to
// against the known users, and reports warnings/errors to cmd's stderr. It
// returns an error if validation fails, in which case the database must not
// be written.
func parseAndValidateTasks(cmd *cobra.Command, cfg *config.Config, users []*user.User) ([]*task.Task, error) {
	tasks, err := task.ParseDir(cfg.TasksDir)
	if err != nil {
		return nil, fmt.Errorf("parsing tasks: %w", err)
	}

	if dupErrs := validate.DuplicateNames(tasks); len(dupErrs) > 0 {
		for _, e := range dupErrs {
			fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
		}
		return nil, fmt.Errorf("validation failed, database not updated")
	}

	hasErrors := false
	for _, t := range tasks {
		errs, warnings := t.ValidateWithWarnings()
		for _, w := range warnings {
			fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", w)
		}
		for _, e := range errs {
			fmt.Fprintf(cmd.ErrOrStderr(), "error: %s: %s\n", t.FilePath, e)
			hasErrors = true
		}
	}

	if hasErrors {
		return nil, fmt.Errorf("validation failed, database not updated")
	}

	linkErrs, linkWarnings := validate.Links(tasks)
	for _, w := range linkWarnings {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", w)
	}
	if len(linkErrs) > 0 {
		for _, e := range linkErrs {
			fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
		}
		return nil, fmt.Errorf("link validation failed, database not updated")
	}

	for _, w := range validate.AssignedTo(tasks, users) {
		fmt.Fprintf(cmd.ErrOrStderr(), "warning: %s\n", w)
	}

	return tasks, nil
}

// parseAndValidateUsers parses every user under cfg.UsersDir and validates
// each one, reporting errors to cmd's stderr. It returns an error if
// validation fails, in which case the database must not be written. A
// missing users_dir is not an error (see user.ParseDir) — most projects
// won't have created one yet.
func parseAndValidateUsers(cmd *cobra.Command, cfg *config.Config) ([]*user.User, error) {
	users, err := user.ParseDir(cfg.UsersDir)
	if err != nil {
		return nil, fmt.Errorf("parsing users: %w", err)
	}

	hasErrors := false
	for _, u := range users {
		for _, e := range u.Validate() {
			fmt.Fprintf(cmd.ErrOrStderr(), "error: %s: %s\n", u.FilePath, e)
			hasErrors = true
		}
	}

	if hasErrors {
		return nil, fmt.Errorf("validation failed, database not updated")
	}

	return users, nil
}
