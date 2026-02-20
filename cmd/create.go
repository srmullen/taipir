package cmd

import (
	"bufio"
	"fmt"
	"os"
	"path/filepath"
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

			flags := cmd.Flags()
			name, _ := flags.GetString("name")
			description, _ := flags.GetString("description")
			lane, _ := flags.GetString("lane")
			tags, _ := flags.GetString("tags")
			priority, _ := flags.GetString("priority")
			assignedTo, _ := flags.GetString("assigned-to")
			parent, _ := flags.GetString("parent")
			dependsOn, _ := flags.GetString("depends-on")
			related, _ := flags.GetString("related")
			estimate, _ := flags.GetString("estimate")
			dueDate, _ := flags.GetString("due-date")

			reader := bufio.NewReader(cmd.InOrStdin())

			if name == "" {
				fmt.Fprint(cmd.OutOrStdout(), "Name: ")
				name, err = reader.ReadString('\n')
				if err != nil {
					return fmt.Errorf("reading name: %w", err)
				}
				name = strings.TrimSpace(name)
			}

			if lane == "" {
				fmt.Fprintf(cmd.OutOrStdout(), "Lane %v: ", cfg.Lanes)
				lane, err = reader.ReadString('\n')
				if err != nil {
					return fmt.Errorf("reading lane: %w", err)
				}
				lane = strings.TrimSpace(lane)
			}

			// Validate lane is in the configured set
			if len(cfg.Lanes) > 0 {
				valid := false
				for _, l := range cfg.Lanes {
					if l == lane {
						valid = true
						break
					}
				}
				if !valid {
					return fmt.Errorf("lane %q is not configured; valid lanes: %v", lane, cfg.Lanes)
				}
			}

			t := &task.Task{
				Name:        name,
				Description: description,
				Lane:        lane,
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

			filePath := filepath.Join(cfg.TasksDir, name+".md")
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
	cmd.Flags().String("tags", "", "comma-separated tags")
	cmd.Flags().String("priority", "", "priority level")
	cmd.Flags().String("assigned-to", "", "assignee")
	cmd.Flags().String("parent", "", "parent task name")
	cmd.Flags().String("depends-on", "", "comma-separated dependency task names")
	cmd.Flags().String("related", "", "comma-separated related task names")
	cmd.Flags().String("estimate", "", "time estimate (e.g. 3h)")
	cmd.Flags().String("due-date", "", "due date in ISO format")

	return cmd
}
