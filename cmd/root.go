package cmd

import (
	"errors"
	"fmt"
	"os"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/store/sqlite"

	"github.com/spf13/cobra"
)

func NewRootCommand() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:     "taipir",
		Short:   "A task manager for agents and humans",
		Long:    "Taipir is a task manager for agents and humans. Tasks are represented as Markdown files with Git-based persistence and Kanban-style lanes.",
		Version: Version,
	}

	rootCmd.PersistentFlags().String("tasks-dir", "", "override tasks directory")
	rootCmd.PersistentFlags().String("db-path", "", "override database path")

	rootCmd.AddCommand(newInitCmd())
	rootCmd.AddCommand(newBuildCmd())
	rootCmd.AddCommand(newSyncCmd())
	rootCmd.AddCommand(newListCmd())
	rootCmd.AddCommand(newShowCmd())
	rootCmd.AddCommand(newCreateCmd())
	rootCmd.AddCommand(newServerCmd())
	rootCmd.AddCommand(newConfigCmd())
	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newExecuteCmd())

	return rootCmd
}

func Execute() {
	if err := NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// loadConfig loads the config and resolves paths relative to cwd.
// If --tasks-dir is set, it overrides the config value.
func loadConfig(cmd *cobra.Command) (*config.Config, error) {
	cwd, err := os.Getwd()
	if err != nil {
		return nil, fmt.Errorf("getting cwd: %w", err)
	}

	cfg, err := config.Load(cwd)
	if err != nil {
		return nil, err
	}

	if dir, _ := cmd.Flags().GetString("tasks-dir"); dir != "" {
		cfg.TasksDir = dir
	}
	if dbPath, _ := cmd.Flags().GetString("db-path"); dbPath != "" {
		cfg.DBPath = dbPath
	}

	cfg.Resolve(cwd)
	return cfg, nil
}

// openStore creates a store from the config for read/write commands that
// don't own rebuilding the index (list, show, create, sync, execute,
// server). If the on-disk schema is stale, it returns an error pointing the
// user at 'taipir build' rather than attempting to repair the index itself
// — only 'taipir build' and 'taipir init' do that, via openStoreForRebuild.
func openStore(cfg *config.Config) (store.Store, error) {
	s, err := sqlite.Open(cfg.DBPath)
	if err != nil {
		if errors.Is(err, sqlite.ErrStaleSchema) {
			return nil, fmt.Errorf("taipir database at %s has a stale schema; run 'taipir build' to rebuild the index", cfg.DBPath)
		}
		return nil, fmt.Errorf("opening database: %w", err)
	}
	return s, nil
}

// openStoreForRebuild creates a store for the commands that own rebuilding
// the whole index from markdown (build, init). It unconditionally discards
// and recreates the tasks table, self-healing a stale schema for free since
// these commands already discard and reinsert every row on every run.
func openStoreForRebuild(cfg *config.Config) (store.Store, error) {
	s, err := sqlite.OpenReset(cfg.DBPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	return s, nil
}

// requireDB returns an error if the database file does not exist.
// Commands that query or write to the index require the DB to have been
// initialised by running 'taipir build'. In-memory databases (used in
// tests) are always considered present.
func requireDB(cfg *config.Config) error {
	if cfg.DBPath == ":memory:" {
		return nil
	}
	if _, err := os.Stat(cfg.DBPath); os.IsNotExist(err) {
		return fmt.Errorf("taipir database not found at %s; run 'taipir build' to create the index", cfg.DBPath)
	}
	return nil
}
