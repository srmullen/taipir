package cmd

import (
	"encoding/json"
	"fmt"
	"strings"

	"srmullen/taipir/pkg/config"

	"github.com/spf13/cobra"
)

func newConfigCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "config",
		Short: "Print the resolved configuration",
		RunE: func(cmd *cobra.Command, args []string) error {
			cfg, reloader, err := loadConfigResolved(cmd)
			if err != nil {
				return err
			}
			asJSON, _ := cmd.Flags().GetBool("json")
			if asJSON {
				return printConfigJSON(cmd, cfg, reloader.resolved)
			}
			return printConfigText(cmd, cfg, reloader.resolved)
		},
	}
	cmd.Flags().Bool("json", false, "output as JSON")
	return cmd
}

func printConfigText(cmd *cobra.Command, cfg *config.Config, resolved config.ResolvedRoot) error {
	out := cmd.OutOrStdout()
	fmt.Fprintf(out, "%-12s%s\n", "root", resolved.Dir)
	if resolved.PointerPath != "" {
		fmt.Fprintf(out, "%-12s%s\n", "pointer", resolved.PointerPath)
	}
	fmt.Fprintf(out, "%-12s%s\n", "tasks_dir", cfg.TasksDir)
	fmt.Fprintf(out, "%-12s%s\n", "users_dir", cfg.UsersDir)
	fmt.Fprintf(out, "%-12s%s\n", "db_path", cfg.DBPath)
	fmt.Fprintf(out, "%-12s%s\n", "lanes", strings.Join(cfg.Lanes.Names(), ", "))
	return nil
}

func printConfigJSON(cmd *cobra.Command, cfg *config.Config, resolved config.ResolvedRoot) error {
	type configJSON struct {
		Root     string   `json:"root"`
		Pointer  string   `json:"pointer,omitempty"`
		TasksDir string   `json:"tasks_dir"`
		UsersDir string   `json:"users_dir"`
		DBPath   string   `json:"db_path"`
		Lanes    []string `json:"lanes"`
	}
	enc := json.NewEncoder(cmd.OutOrStdout())
	enc.SetIndent("", "  ")
	return enc.Encode(configJSON{
		Root:     resolved.Dir,
		Pointer:  resolved.PointerPath,
		TasksDir: cfg.TasksDir,
		UsersDir: cfg.UsersDir,
		DBPath:   cfg.DBPath,
		Lanes:    cfg.Lanes.Names(),
	})
}
