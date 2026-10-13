package cmd

import (
	"bufio"
	"errors"
	"fmt"
	"io"
	"os/user"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"srmullen/taipir/pkg/boards"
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

			if interactive && board == "" {
				all, err := boards.List(cfg.BoardsDir)
				if err != nil {
					return fmt.Errorf("reading boards: %w", err)
				}
				if len(all) > 0 {
					board, err = promptBoard(cmd, reader, all)
					if err != nil {
						return err
					}
				}
			}

			// Tasks always live flat in tasks_dir; the board is recorded in
			// frontmatter and never validated (ADR-0028). A board that
			// exists in boards_dir only contributes conveniences: its name
			// prefix and the lanes offered by the interactive prompt. A
			// task with no board has no prefix to suggest a name from.
			targetDir := cfg.TasksDir
			prefix, lanes := board, []string(nil)
			if board != "" {
				b, ok, err := boards.Get(cfg.BoardsDir, board)
				if err != nil {
					return fmt.Errorf("reading board %q: %w", board, err)
				}
				if ok {
					prefix = b.Prefix
					for _, l := range b.Lanes {
						lanes = append(lanes, l.Name)
					}
				}
			}

			switch {
			case name != "":
			case prefix == "" && !interactive:
				return errors.New("--name is required when no --board is given: only a board has a prefix to suggest a name from")
			case prefix == "":
				fmt.Fprint(cmd.OutOrStdout(), "Name: ")
				line, err := reader.ReadString('\n')
				if err != nil && err != io.EOF {
					return fmt.Errorf("reading name: %w", err)
				}
				if name = strings.TrimSpace(line); name == "" {
					return errors.New("a name is required for a task with no board")
				}
			default:
				suggested, err := task.SuggestName(targetDir, prefix)
				if err != nil {
					return fmt.Errorf("suggesting name: %w", err)
				}
				name = suggested
				if interactive {
					fmt.Fprintf(cmd.OutOrStdout(), "Name [%s]: ", suggested)
					line, err := reader.ReadString('\n')
					if err != nil {
						return fmt.Errorf("reading name: %w", err)
					}
					if trimmed := strings.TrimSpace(line); trimmed != "" {
						name = trimmed
					}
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

			// Lane is optional and, like board, never validated.
			if lane == "" && interactive {
				lane, err = promptLane(cmd, reader, lanes)
				if err != nil {
					return err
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

	cmd.Flags().StringP("name", "n", "", "task name (required unless --board is given)")
	cmd.Flags().StringP("description", "d", "", "short description")
	cmd.Flags().StringP("lane", "l", "", "kanban lane (optional, not validated)")
	cmd.Flags().String("created-by", "", "task creator (defaults to current user)")
	cmd.Flags().String("tags", "", "comma-separated tags")
	cmd.Flags().String("priority", "", "priority level")
	cmd.Flags().String("assigned-to", "", "assignee")
	cmd.Flags().String("parent", "", "parent task name")
	cmd.Flags().String("depends-on", "", "comma-separated dependency task names")
	cmd.Flags().String("related", "", "comma-separated related task names")
	cmd.Flags().String("estimate", "", "time estimate (e.g. 3h)")
	cmd.Flags().String("due-date", "", "due date in ISO format")
	cmd.Flags().String("board", "", "board to record in the task's frontmatter (optional, not validated; suggests a name from the board's prefix)")
	cmd.Flags().BoolP("interactive", "i", false, "prompt for any fields not given as flags, instead of using defaults")

	return cmd
}

// promptLane asks for the task's lane, offering lanes as a numbered list.
// The lane is optional: a blank answer returns "". When no lanes are known
// (the task has no board, or one that matches nothing), the answer is taken
// as the lane name itself.
func promptLane(cmd *cobra.Command, reader *bufio.Reader, lanes []string) (string, error) {
	return promptOptional(cmd, reader, "lane", lanes)
}

// promptBoard asks for the task's board, offering every board (already
// sorted by name) as a numbered list. The board is optional: a blank answer
// returns "".
func promptBoard(cmd *cobra.Command, reader *bufio.Reader, all []boards.Board) (string, error) {
	names := make([]string, len(all))
	for i, b := range all {
		names[i] = b.Name
	}
	return promptOptional(cmd, reader, "board", names)
}

// promptOptional asks for an optional field (field is its lowercase name).
// With options it shows them as a numbered list and returns the selected
// one; without, it returns the typed text as-is. A blank answer, or EOF,
// skips the field and returns "".
func promptOptional(cmd *cobra.Command, reader *bufio.Reader, field string, options []string) (string, error) {
	out := cmd.OutOrStdout()
	label := strings.ToUpper(field[:1]) + field[1:]
	if len(options) == 0 {
		fmt.Fprintf(out, "%s (optional): ", label)
	} else {
		fmt.Fprintf(out, "%s:\n", label)
		for i, o := range options {
			fmt.Fprintf(out, "  %d. %s\n", i+1, o)
		}
		fmt.Fprint(out, "Select (blank for none): ")
	}

	input, err := reader.ReadString('\n')
	if err != nil && err != io.EOF {
		return "", fmt.Errorf("reading %s: %w", field, err)
	}
	input = strings.TrimSpace(input)
	if input == "" || len(options) == 0 {
		return input, nil
	}

	n, err := strconv.Atoi(input)
	if err != nil || n < 1 || n > len(options) {
		return "", fmt.Errorf("invalid selection %q, enter a number between 1 and %d, or leave blank for none", input, len(options))
	}
	return options[n-1], nil
}
