package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// DefaultTasksDir is the tasks_dir used when a project has no config file
// or leaves the field unset.
const DefaultTasksDir = "tasks"

// DefaultUsersDir is the users_dir used when a project has no config file
// or leaves the field unset.
const DefaultUsersDir = "users"

// DefaultBoardsDir is the boards_dir used when a project has no config file
// or leaves the field unset.
const DefaultBoardsDir = "boards"

// DefaultDBPath is the db_path used when a project has no config file or
// leaves the field unset.
var DefaultDBPath = filepath.Join(".taipir", "index.db")

// ExecutorConfig holds configuration for a named executor.
type ExecutorConfig struct {
	ScriptDir string `toml:"script_dir"`
}

// Config holds the project configuration: a title, the index location, and
// where each kind of entity lives. Boards and lanes are not configuration —
// they are read from BoardsDir by pkg/boards (ADR-0028).
type Config struct {
	Title     string                    `toml:"title"`
	TasksDir  string                    `toml:"tasks_dir"`
	BoardsDir string                    `toml:"boards_dir"`
	UsersDir  string                    `toml:"users_dir"`
	DBPath    string                    `toml:"db_path"`
	Executors map[string]ExecutorConfig `toml:"executors"`
}

// legacyKeys are the top-level taipir.toml keys that defined boards and
// lanes before they moved to the filesystem. Load refuses a file that still
// has any of them rather than half-reading it.
var legacyKeys = []string{"lanes", "boards"}

// Load reads taipir.toml from the given root directory.
// Returns defaults if the file doesn't exist.
func Load(rootDir string) (*Config, error) {
	cfg := &Config{
		TasksDir:  DefaultTasksDir,
		BoardsDir: DefaultBoardsDir,
		UsersDir:  DefaultUsersDir,
		DBPath:    DefaultDBPath,
	}

	path := filepath.Join(rootDir, "taipir.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	md, err := toml.Decode(string(data), cfg)
	if err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}
	for _, key := range legacyKeys {
		if md.IsDefined(key) {
			return nil, fmt.Errorf("%s defines %q, but boards and lanes are now defined by the files in boards_dir; run 'taipir migrate' to convert this project", path, key)
		}
	}

	// Apply defaults for empty fields
	if cfg.TasksDir == "" {
		cfg.TasksDir = DefaultTasksDir
	}
	if cfg.BoardsDir == "" {
		cfg.BoardsDir = DefaultBoardsDir
	}
	if cfg.UsersDir == "" {
		cfg.UsersDir = DefaultUsersDir
	}
	if cfg.DBPath == "" {
		cfg.DBPath = DefaultDBPath
	}

	return cfg, nil
}

// Resolve makes relative paths absolute relative to rootDir.
func (c *Config) Resolve(rootDir string) {
	if !filepath.IsAbs(c.TasksDir) {
		c.TasksDir = filepath.Join(rootDir, c.TasksDir)
	}
	if !filepath.IsAbs(c.BoardsDir) {
		c.BoardsDir = filepath.Join(rootDir, c.BoardsDir)
	}
	if !filepath.IsAbs(c.UsersDir) {
		c.UsersDir = filepath.Join(rootDir, c.UsersDir)
	}
	if !filepath.IsAbs(c.DBPath) {
		c.DBPath = filepath.Join(rootDir, c.DBPath)
	}
}
