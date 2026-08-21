package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/user"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/writepath"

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
			interactive, _ := flags.GetBool("interactive")

			reader := bufio.NewReader(cmd.InOrStdin())

			if interactive && board == "" && len(cfg.Boards) > 0 {
				board, err = promptBoard(cmd, reader, cfg.Boards)
				if err != nil {
					return err
				}
			}

			bc, ok := cfg.ResolveBoard(board)
			if !ok {
				return fmt.Errorf("board %q is not configured", board)
			}
			targetDir, lanes := bc.Dir, bc.Lanes.Names()

			if name == "" {
				suggested, err := task.SuggestName(targetDir, bc.Prefix)
				if err != nil {
					return fmt.Errorf("suggesting name: %w", err)
				}
				if interactive {
					fmt.Fprintf(cmd.OutOrStdout(), "Name [%s]: ", suggested)
					line, err := reader.ReadString('\n')
					if err != nil {
						return fmt.Errorf("reading name: %w", err)
					}
					if trimmed := strings.TrimSpace(line); trimmed != "" {
						name = trimmed
					} else {
						name = suggested
					}
				} else {
					name = suggested
				}
			}

			if interactive && description == "" {
				fmt.Fprint(cmd.OutOrStdout(), "Description (optional): ")
				line, err := reader.ReadString('\n')
				if err != nil && err != io.EOF {
					return fmt.Errorf("reading description: %w", err)
				}
				description = strings.TrimSpace(line)
			}

			if lane == "" {
				if interactive {
					lane, err = promptLane(cmd, reader, lanes)
					if err != nil {
						return err
					}
				} else {
					lane = lanes[0]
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

			s, err := openStore(cfg)
			if err != nil {
				return err
			}
			defer s.Close()

			if err := writepath.Create(targetDir, t, s); err != nil {
				if errors.Is(err, writepath.ErrTaskExists) {
					return fmt.Errorf("task file already exists: %s", filepath.Join(targetDir, name+".md"))
				}
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "Created task %q at %s\n", name, t.FilePath)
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
	cmd.Flags().BoolP("interactive", "i", false, "prompt for any fields not given as flags, instead of using defaults")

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

// promptBoard shows a numbered list of boards ("Default" first, followed by
// each configured named board sorted by name) and returns the selected
// board name, or "" for the default board.
func promptBoard(cmd *cobra.Command, reader *bufio.Reader, boards map[string]config.BoardConfig) (string, error) {
	names := make([]string, 0, len(boards))
	for name := range boards {
		names = append(names, name)
	}
	sort.Strings(names)

	out := cmd.OutOrStdout()
	fmt.Fprintln(out, "Board:")
	fmt.Fprintln(out, "  1. Default")
	for i, n := range names {
		fmt.Fprintf(out, "  %d. %s\n", i+2, n)
	}
	fmt.Fprint(out, "Select: ")

	input, err := reader.ReadString('\n')
	if err != nil {
		return "", fmt.Errorf("reading board: %w", err)
	}
	input = strings.TrimSpace(input)

	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(names)+1 {
		return "", fmt.Errorf("invalid selection %q, enter a number between 1 and %d", input, len(names)+1)
	}
	if n == 1 {
		return "", nil
	}
	return names[n-2], nil
}
