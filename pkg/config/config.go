package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

var DefaultLanes = []string{"backlog", "todo", "in-progress", "review", "done", "cancelled"}

// DefaultTasksDir is the tasks_dir used when a project has no config file
// or leaves the field unset.
const DefaultTasksDir = "tasks"

// DefaultDBPath is the db_path used when a project has no config file or
// leaves the field unset.
var DefaultDBPath = filepath.Join(".taipir", "index.db")

// ExecutorConfig holds configuration for a named executor.
type ExecutorConfig struct {
	ScriptDir string `toml:"script_dir"`
}

// Config holds the project configuration.
type Config struct {
	TasksDir  string                    `toml:"tasks_dir"`
	DBPath    string                    `toml:"db_path"`
	Lanes     []string                  `toml:"lanes"`
	Executors map[string]ExecutorConfig `toml:"executors"`
}

// Load reads taipir.toml from the given root directory.
// Returns defaults if the file doesn't exist.
func Load(rootDir string) (*Config, error) {
	cfg := &Config{
		TasksDir: DefaultTasksDir,
		DBPath:   DefaultDBPath,
		Lanes:    DefaultLanes,
	}

	path := filepath.Join(rootDir, "taipir.toml")
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return cfg, nil
		}
		return nil, fmt.Errorf("reading config: %w", err)
	}

	if err := toml.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing %s: %w", path, err)
	}

	// Apply defaults for empty fields
	if cfg.TasksDir == "" {
		cfg.TasksDir = DefaultTasksDir
	}
	if cfg.DBPath == "" {
		cfg.DBPath = DefaultDBPath
	}
	if len(cfg.Lanes) == 0 {
		cfg.Lanes = DefaultLanes
	}

	return cfg, nil
}

// Resolve makes relative paths absolute relative to rootDir.
func (c *Config) Resolve(rootDir string) {
	if !filepath.IsAbs(c.TasksDir) {
		c.TasksDir = filepath.Join(rootDir, c.TasksDir)
	}
	if !filepath.IsAbs(c.DBPath) {
		c.DBPath = filepath.Join(rootDir, c.DBPath)
	}
}
