package cmd

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newShowCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "show <name>",
		Short: "Show details of a single task",
		Args:  cobra.ExactArgs(1),
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, err := loadConfig(cmd)
			if err != nil {
				return err
			}

			s, err := openStore(cfg)
			if err != nil {
				return fmt.Errorf("opening database: %w", err)
			}
			defer s.Close()

			t, err := s.QueryByName(args[0])
			if err != nil {
				return err
			}

			board, _ := cmd.Flags().GetString("board")
			if board != "" && t.Board != board {
				return fmt.Errorf("task %q not found in board %q", args[0], board)
			}

			out := cmd.OutOrStdout()
			fmt.Fprintf(out, "Name:        %s\n", t.Name)
			fmt.Fprintf(out, "Lane:        %s\n", t.Lane)
			if t.Board != "" {
				fmt.Fprintf(out, "Board:       %s\n", t.Board)
			}
			if t.Status != "" {
				fmt.Fprintf(out, "Status:      %s\n", t.Status)
			}
			if t.Description != "" {
				fmt.Fprintf(out, "Description: %s\n", t.Description)
			}
			if t.Tags != "" {
				fmt.Fprintf(out, "Tags:        %s\n", t.Tags)
			}
			if t.Priority != "" {
				fmt.Fprintf(out, "Priority:    %s\n", t.Priority)
			}
			if t.AssignedTo != "" {
				fmt.Fprintf(out, "Assigned:    %s\n", t.AssignedTo)
			}
			if t.CreatedAt != "" {
				fmt.Fprintf(out, "Created:     %s\n", t.CreatedAt)
			}
			if t.CreatedBy != "" {
				fmt.Fprintf(out, "Created By:  %s\n", t.CreatedBy)
			}
			if t.DueDate != "" {
				fmt.Fprintf(out, "Due:         %s\n", t.DueDate)
			}
			if t.Estimate != "" {
				fmt.Fprintf(out, "Estimate:    %s\n", t.Estimate)
			}
			if t.Parent != "" {
				fmt.Fprintf(out, "Parent:      %s\n", t.Parent)
			}
			if t.DependsOn != "" {
				fmt.Fprintf(out, "Depends On:  %s\n", t.DependsOn)
			}
			if t.Related != "" {
				fmt.Fprintf(out, "Related:     %s\n", t.Related)
			}
			fmt.Fprintf(out, "File:        %s\n", t.FilePath)

			return nil
		},
	}

	cmd.Flags().String("board", "", "verify the task belongs to this board")
	return cmd
}
