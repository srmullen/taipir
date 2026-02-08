package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "taipir",
		Short: "A task manager for agents and humans",
		Long:  "Taipir is a task manager for agents and humans. Tasks are represented as Markdown files with Git-based persistence and Kanban-style states.",
	}
}

func Execute() {
	if err := NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}
