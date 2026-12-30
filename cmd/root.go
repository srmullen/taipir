package cmd

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"srmullen/taipir/pkg/config"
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
	rootCmd.PersistentFlags().String("boards-dir", "", "override boards directory")
	rootCmd.PersistentFlags().String("users-dir", "", "override users directory")
	rootCmd.PersistentFlags().String("db-path", "", "override database path")
	rootCmd.PersistentFlags().String("root", "", "start directory for locating taipir.toml (like git -C); for init, the directory to create the project in")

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
	rootCmd.AddCommand(newUserCmd())
	rootCmd.AddCommand(newLaneCmd())
	rootCmd.AddCommand(newSkillCmd())
	rootCmd.AddCommand(newMigrateCmd())

	return rootCmd
}

func Execute() {
	if err := NewRootCommand().Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// loadConfig resolves the project (walking up from cwd or --root to find
// taipir.toml, following one pointer hop if the file found is one), loads
// its config, and resolves paths relative to the resolved project root. If
// --tasks-dir/--boards-dir/--users-dir/--db-path are set, they override the
// config value,
// resolved relative to cwd like any other path-accepting flag.
func loadConfig(cmd *cobra.Command) (*config.Config, error) {
	cfg, _, err := loadConfigResolved(cmd)
	return cfg, err
}

// absFrom resolves a path given on the command line against cwd, the
// directory the command was run from, unless it is already absolute.
func absFrom(cwd, path string) string {
	if filepath.IsAbs(path) {
		return path
	}
	return filepath.Join(cwd, path)
}

// loadConfigResolved is loadConfig plus a configReloader describing where
// the project was found (its Resolved field is used by 'taipir config' to
// show the user which project is in effect and whether a pointer was
// followed) and capturing the same root and flag overrides, so a caller
// that needs to re-read config later (currently only 'taipir server', for
// hot reload) can call reloader.Load again with identical precedence
// without re-parsing flags or revisiting cwd.
func loadConfigResolved(cmd *cobra.Command) (*config.Config, configReloader, error) {
	cwd, resolved, err := findProject(cmd)
	if err != nil {
		return nil, configReloader{}, err
	}

	reloader := configReloader{resolved: resolved}
	if dir, _ := cmd.Flags().GetString("tasks-dir"); dir != "" {
		reloader.tasksDirOverride = absFrom(cwd, dir)
	}
	if dir, _ := cmd.Flags().GetString("boards-dir"); dir != "" {
		reloader.boardsDirOverride = absFrom(cwd, dir)
	}
	if dir, _ := cmd.Flags().GetString("users-dir"); dir != "" {
		reloader.usersDirOverride = absFrom(cwd, dir)
	}
	if dbPath, _ := cmd.Flags().GetString("db-path"); dbPath != "" {
		reloader.dbPathOverride = absFrom(cwd, dbPath)
	}

	cfg, err := reloader.Load()
	if err != nil {
		return nil, configReloader{}, err
	}

	return cfg, reloader, nil
}

// findProject locates the project a command runs against: it walks up from
// cwd, or from --root when that is set, to the nearest taipir.toml and
// follows one pointer hop. It does not load the config, so it also finds a
// project config.Load would refuse. cwd is returned for resolving the other
// path-accepting flags.
func findProject(cmd *cobra.Command) (cwd string, resolved config.ResolvedRoot, err error) {
	cwd, start, err := startDir(cmd)
	if err != nil {
		return "", config.ResolvedRoot{}, err
	}
	resolved, err = config.FindProjectRoot(start)
	return cwd, resolved, err
}

// startDir returns cwd and the directory a command starts from: --root,
// made absolute against cwd, if it is set, else cwd itself.
func startDir(cmd *cobra.Command) (cwd, start string, err error) {
	cwd, err = os.Getwd()
	if err != nil {
		return "", "", fmt.Errorf("getting cwd: %w", err)
	}
	if root, _ := cmd.Flags().GetString("root"); root != "" {
		return cwd, filepath.Clean(absFrom(cwd, root)), nil
	}
	return cwd, cwd, nil
}

// configReloader captures how a project's config was resolved — its
// ResolvedRoot plus any --tasks-dir/--boards-dir/--users-dir/--db-path overrides,
// already made absolute — so Load can be called again later and reproduce
// the exact same precedence (flags always win over the file) without
// re-reading flags or cwd, which may no longer match what was in effect at
// the original call. Because resolved.Dir is captured once here, a pointer
// file's target directory stays fixed for the reloader's lifetime even if
// the pointer itself is later edited to point elsewhere (see ADR-0025).
type configReloader struct {
	resolved          config.ResolvedRoot
	tasksDirOverride  string
	boardsDirOverride string
	usersDirOverride  string
	dbPathOverride    string
}

// Load re-reads config from the resolved root and re-applies the captured
// overrides.
func (r configReloader) Load() (*config.Config, error) {
	cfg, err := config.Load(r.resolved.Dir)
	if err != nil {
		return nil, err
	}
	if r.tasksDirOverride != "" {
		cfg.TasksDir = r.tasksDirOverride
	}
	if r.boardsDirOverride != "" {
		cfg.BoardsDir = r.boardsDirOverride
	}
	if r.usersDirOverride != "" {
		cfg.UsersDir = r.usersDirOverride
	}
	if r.dbPathOverride != "" {
		cfg.DBPath = r.dbPathOverride
	}
	cfg.Resolve(r.resolved.Dir)
	return cfg, nil
}

// openStore creates a store from the config for read/write commands that
// don't own rebuilding the index (list, show, create, sync, execute,
// server, user create/list/show/sync). If the on-disk schema is stale, it
// returns an error pointing the user at 'taipir build' rather than
// attempting to repair the index itself — only 'taipir build' and 'taipir
// init' do that, via openStoreForRebuild. The returned *sqlite.SQLiteStore
// satisfies store.Store directly and exposes store.UserStore via its
// UserStore() method, both backed by the one connection this opens.
func openStore(cfg *config.Config) (*sqlite.SQLiteStore, error) {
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
// and recreates the tasks and users tables, self-healing a stale schema for
// free since these commands already discard and reinsert every row on
// every run.
func openStoreForRebuild(cfg *config.Config) (*sqlite.SQLiteStore, error) {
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
