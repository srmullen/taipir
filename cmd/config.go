package cmd

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"

	"srmullen/taipir/pkg/config"

	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Print the resolved configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cwd, err := os.Getwd()
			if err != nil {
				return fmt.Errorf("getting cwd: %w", err)
			}
			cfg, err := config.Load(cwd)
			if err != nil {
				return err
			}
			if dir, _ := cmd.Flags().GetString("tasks-dir"); dir != "" {
				cfg.TasksDir = dir
			}
			if dbPath, _ := cmd.Flags().GetString("db-path"); dbPath != "" {
				cfg.DBPath = dbPath
			}
			asJSON, _ := cmd.Flags().GetBool("json")
			if asJSON {
				return printConfigJSON(cmd, cfg)
			}
			return printConfigText(cmd, cfg)
		},
	}
	cmd.Flags().Bool("json", false, "output as JSON")
	return cmd
}

func printConfigText(cmd *cobra.Command, cfg *config.Config) error {
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "%-12s%s\n", "tasks_dir", cfg.TasksDir)
	fmt.Fprintf(out, "%-12s%s\n", "db_path", cfg.DBPath)
	fmt.Fprintf(out, "%-12s%s\n", "lanes", strings.Join(cfg.Lanes, ", "))
	return nil
}

func printConfigJSON(cmd *cobra.Command, cfg *config.Config) error {
	type configJSON struct {
		TasksDir string   `json:"tasks_dir"`
		DBPath   string   `json:"db_path"`
		Lanes    []string `json:"lanes"`
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(configJSON{
		TasksDir: cfg.TasksDir,
		DBPath:   cfg.DBPath,
		Lanes:    cfg.Lanes,
	})
}
