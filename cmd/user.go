package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"os"
	osuser "os/user"
	"path/filepath"
	"strconv"
	"strings"
	"text/tabwriter"
	"time"

	"srmullen/taipir/pkg/user"
	"srmullen/taipir/pkg/writepath"

	"github.com/spf13/cobra"
)

// newUserCmd groups user management under a nested command, mirroring
// docs/adr/0021-user-cli-surface.md: User is a genuinely second noun in the
// domain, not a variant of Task, so it gets its own noun-then-verb group
// rather than flags bolted onto the existing task verbs.
func newUserCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "user",
		Short: "Manage users (human and agent)",
	}
	cmd.AddCommand(newUserCreateCmd())
	cmd.AddCommand(newUserListCmd())
	cmd.AddCommand(newUserShowCmd())
	cmd.AddCommand(newUserSyncCmd())
	return cmd
}

func newUserCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new user",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}
			if err := requireDB(cfg); err != nil {
				return err
			}

			flags := cmd.Flags()
			name, _ := flags.GetString("name")
			kind, _ := flags.GetString("kind")
			description, _ := flags.GetString("description")
			createdBy, _ := flags.GetString("created-by")

			if strings.TrimSpace(name) == "" {
				return fmt.Errorf(`"name" is required`)
			}

			if kind == "" {
				reader := bufio.NewReader(cmd.InOrStdin())
				kind, err = promptKind(cmd, reader)
				if err != nil {
					return err
				}
			}

			if createdBy == "" {
				if osu, err := osuser.Current(); err == nil {
					createdBy = osu.Username
				}
			}

			u := &user.User{
				Name:        name,
				Kind:        kind,
				Description: description,
				CreatedBy:   createdBy,
				CreatedAt:   time.Now().Format("2006-01-02"),
			}

			if errs := u.Validate(); len(errs) > 0 {
				for _, e := range errs {
					fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
				}
				return fmt.Errorf("validation failed")
			}

			s, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			dir := filepath.Join(cfg.UsersDir, name)
			filePath := filepath.Join(dir, user.FileName)
			u.Dir = dir
			u.FilePath = filePath

			userStore := s.UserStore()
			if err := writepath.CreateFile(dir, filePath, user.Format(*u), func() error { return userStore.Upsert(u) }); err != nil {
				if errors.Is(err, writepath.ErrExists) {
					return fmt.Errorf("user already exists: %s", filePath)
				}
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created user %q at %s\n", name, u.FilePath)
			return nil
		},
	}

	cmd.Flags().StringP("name", "n", "", "user name (required)")
	cmd.Flags().String("kind", "", "user kind: human or agent")
	cmd.Flags().StringP("description", "d", "", "short description")
	cmd.Flags().String("created-by", "", "user creator (defaults to current user)")

	return cmd
}

// promptKind shows a numbered list of the fixed kind vocabulary and returns
// the selected one, mirroring promptLane's treatment of another small
// fixed vocabulary (see docs/adr/0021-user-cli-surface.md).
func promptKind(cmd *cobra.Command, reader *bufio.Reader) (string, error) {
	kinds := []string{user.KindHuman, user.KindAgent}

	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "Kind:")
	for i, k := range kinds {
		fmt.Fprintf(out, "  %d. %s\n", i+1, k)
	}
	fmt.Fprint(out, "Select: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("reading kind: %w", err)
	}
	input = strings.TrimSpace(input)

	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(kinds) {
		return "", fmt.Errorf("invalid selection %q, enter a number between 1 and %d", input, len(kinds))
	}
	return kinds[n-1], nil
}

func newUserListCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List users from the database",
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

			users, err := s.UserStore().QueryAll()
			if err != nil {
				return fmt.Errorf("querying users: %w", err)
			}

			kindFilter, _ := cmd.Flags().GetString("kind")
			users = (user.Filter{Kind: kindFilter}).Apply(users)

			w := tabwriter.NewWriter(cmd.OutOrStdout(), 0, 4, 2, ' ', 0)
			fmt.Fprintln(w, "NAME\tKIND\tDESCRIPTION\tCREATED-BY")
			for _, u := range users {
				fmt.Fprintf(w, "%s\t%s\t%s\t%s\n", u.Name, u.Kind, u.Description, u.CreatedBy)
			}
			w.Flush()

			return nil
		},
	}

	cmd.Flags().String("kind", "", "filter by kind: human or agent")
	return cmd
}

func newUserShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Show details of a single user",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			s, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			u, err := s.UserStore().QueryByName(args[0])
			if err != nil {
				return err
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Name:        %s\n", u.Name)
			fmt.Fprintf(out, "Kind:        %s\n", u.Kind)
			if u.Description != "" {
				fmt.Fprintf(out, "Description: %s\n", u.Description)
			}
			if u.CreatedAt != "" {
				fmt.Fprintf(out, "Created:     %s\n", u.CreatedAt)
			}
			if u.CreatedBy != "" {
				fmt.Fprintf(out, "Created By:  %s\n", u.CreatedBy)
			}
			fmt.Fprintf(out, "File:        %s\n", u.FilePath)

			if u.Kind == user.KindAgent {
				skillsDir := filepath.Join(u.Dir, "skills")
				entries, err := os.ReadDir(skillsDir)
				switch {
				case err == nil:
					fmt.Fprintf(out, "Skills:      %d (%s)\n", len(entries), skillsDir)
				case os.IsNotExist(err):
					fmt.Fprintln(out, "Skills:      none")
				default:
					return fmt.Errorf("reading skills directory: %w", err)
				}
			}

			return nil
		},
	}

	return cmd
}

func newUserSyncCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "sync <file>",
		Short: "Sync a single user file to the database",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}
			if err := requireDB(cfg); err != nil {
				return err
			}

			u, err := user.ParseFile(args[0])
			if err != nil {
				return fmt.Errorf("parsing file: %w", err)
			}

			if errs := u.Validate(); len(errs) > 0 {
				for _, e := range errs {
					fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
				}
				return fmt.Errorf("validation failed")
			}

			s, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			if err := s.UserStore().Upsert(u); err != nil {
				return fmt.Errorf("syncing user: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Synced user %q to database\n", u.Name)
			return nil
		},
	}
}
