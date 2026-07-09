package cmd

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"srmullen/taipir/pkg/task"

	"github.com/spf13/cobra"
)

func newCreateCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "create",
		Short: "Create a new task",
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
			description, _ := flags.GetString("description")
			lane, _ := flags.GetString("lane")
			createdBy, _ := flags.GetString("created-by")
			tags, _ := flags.GetString("tags")
			priority, _ := flags.GetString("priority")
			assignedTo, _ := flags.GetString("assigned-to")
			parent, _ := flags.GetString("parent")
			dependsOn, _ := flags.GetString("depends-on")
			related, _ := flags.GetString("related")
			estimate, _ := flags.GetString("estimate")
			dueDate, _ := flags.GetString("due-date")
			board, _ := flags.GetString("board")

			bc, ok := cfg.ResolveBoard(board)
			if !ok {
				return fmt.Errorf("board %q is not configured", board)
			}
			targetDir, lanes := bc.Dir, bc.Lanes

			if board != "" && name == "" {
				name, err = task.SuggestName(targetDir, bc.Prefix)
				if err != nil {
					return fmt.Errorf("suggesting name: %w", err)
				}
			}

			reader := bufio.NewReader(cmd.InOrStdin())

			if name == "" {
				fmt.Fprint(cmd.OutOrStdout(), "Name: ")
				name, err = reader.ReadString('\n')
				if err != nil {
					return fmt.Errorf("reading name: %w", err)
				}
				name = strings.TrimSpace(name)
			}

			if description == "" {
				fmt.Fprint(cmd.OutOrStdout(), "Description (optional): ")
				line, err := reader.ReadString('\n')
				if err != nil && err != io.EOF {
					return fmt.Errorf("reading description: %w", err)
				}
				description = strings.TrimSpace(line)
			}

			if lane == "" {
				lane, err = promptLane(cmd, reader, lanes)
				if err != nil {
					return err
				}
			}

			// Validate lane is in the configured set
			if len(lanes) > 0 {
				valid := false
				for _, l := range lanes {
					if l == lane {
						valid = true
						break
					}
				}
				if !valid {
					return fmt.Errorf("lane %q is not configured; valid lanes: %v", lane, lanes)
				}
			}

			// Default created-by to current OS username
			if createdBy == "" {
				if u, err := user.Current(); err == nil {
					createdBy = u.Username
				}
			}

			t := &task.Task{
				Name:        name,
				Description: description,
				Lane:        lane,
				Board:       board,
				CreatedBy:   createdBy,
				Tags:        tags,
				Priority:    priority,
				AssignedTo:  assignedTo,
				Parent:      parent,
				DependsOn:   dependsOn,
				Related:     related,
				Estimate:    estimate,
				DueDate:     dueDate,
				CreatedAt:   time.Now().Format("2006-01-02"),
			}

			if errs := t.Validate(); len(errs) > 0 {
				for _, e := range errs {
					fmt.Fprintf(cmd.ErrOrStderr(), "error: %s\n", e)
				}
				return fmt.Errorf("validation failed")
			}

			if err := os.MkdirAll(targetDir, 0755); err != nil {
				return fmt.Errorf("creating board directory: %w", err)
			}

			filePath := filepath.Join(targetDir, name+".md")
			if _, err := os.Stat(filePath); err == nil {
				return fmt.Errorf("task file already exists: %s", filePath)
			}

			content := task.Format(*t)
			if err := os.WriteFile(filePath, []byte(content), 0644); err != nil {
				return fmt.Errorf("writing task file: %w", err)
			}
			t.FilePath = filePath

			s, err := openStore(cfg)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer s.Close()

			if err := s.Upsert(t); err != nil {
				return fmt.Errorf("syncing task to database: %w", err)
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created task %q at %s\n", name, filePath)
			return nil
		},
	}

	cmd.Flags().StringP("name", "n", "", "task name")
	cmd.Flags().StringP("description", "d", "", "short description")
	cmd.Flags().StringP("lane", "l", "", "kanban lane")
	cmd.Flags().String("created-by", "", "task creator (defaults to current user)")
	cmd.Flags().String("tags", "", "comma-separated tags")
	cmd.Flags().String("priority", "", "priority level")
	cmd.Flags().String("assigned-to", "", "assignee")
	cmd.Flags().String("parent", "", "parent task name")
	cmd.Flags().String("depends-on", "", "comma-separated dependency task names")
	cmd.Flags().String("related", "", "comma-separated related task names")
	cmd.Flags().String("estimate", "", "time estimate (e.g. 3h)")
	cmd.Flags().String("due-date", "", "due date in ISO format")
	cmd.Flags().String("board", "", "board to create the task in (suggests a name and uses the board's lanes)")

	return cmd
}

// promptLane shows a numbered list of lanes and returns the selected one.
func promptLane(cmd *cobra.Command, reader *bufio.Reader, lanes []string) (string, error) {
	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "Lane:")
	for i, l := range lanes {
		fmt.Fprintf(out, "  %d. %s\n", i+1, l)
	}
	fmt.Fprint(out, "Select: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("reading lane: %w", err)
	}
	input = strings.TrimSpace(input)

	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(lanes) {
		return "", fmt.Errorf("invalid selection %q, enter a number between 1 and %d", input, len(lanes))
	}
	return lanes[n-1], nil
}
