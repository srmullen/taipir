package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

var DefaultLanes = []string{"backlog", "todo", "in-progress", "review", "done", "cancelled"}

// ExecutorConfig holds configuration for a named executor.
type ExecutorConfig struct {
	ScriptDir string `toml:"script_dir"`
}

// NATSConfig holds NATS connection settings.
type NATSConfig struct {
	URL      string   `toml:"url"`      // e.g. "nats://localhost:4222"
	Stream   string   `toml:"stream"`   // JetStream stream name
	Subjects []string `toml:"subjects"` // subjects the stream captures
}

// AgentConfig declares an agent that subscribes to a NATS subject and runs
// a command when a matching state event arrives.
type AgentConfig struct {
	Name      string `toml:"name"`
	Subscribe string `toml:"subscribe"` // NATS subject pattern
	Command   string `toml:"command"`   // shell command; supports {{task.*}} tokens
}

// Config holds the project configuration.
type Config struct {
	RootDir   string                    `toml:"-"`          // absolute path to project root; set by Load, not from file
	TasksDir  string                    `toml:"tasks_dir"`
	DBPath    string                    `toml:"db_path"`
	Lanes     []string                  `toml:"lanes"`
	Executors map[string]ExecutorConfig `toml:"executors"`
	TaskTypes map[string]string         `toml:"task_types"` // task type name → statechart file path
	NATS      NATSConfig                `toml:"nats"`
	Agents    []AgentConfig             `toml:"agents"`
}

// Load reads .taipir.toml from the given root directory.
// Returns defaults if the file doesn't exist.
func Load(rootDir string) (*Config, error) {
	cfg := &Config{
		RootDir:   rootDir,
		TasksDir:  "tasks",
		DBPath:    filepath.Join(".taipir", "index.db"),
		Lanes:     DefaultLanes,
		TaskTypes: map[string]string{"default": "statecharts/default.yaml"},
		NATS: NATSConfig{
			URL:      "nats://localhost:4222",
			Stream:   "taipir",
			Subjects: []string{"taipir.tasks.>"},
		},
	}

	path := filepath.Join(rootDir, ".taipir.toml")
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
		cfg.TasksDir = "tasks"
	}
	if cfg.DBPath == "" {
		cfg.DBPath = filepath.Join(".taipir", "index.db")
	}
	if len(cfg.Lanes) == 0 {
		cfg.Lanes = DefaultLanes
	}
	if len(cfg.TaskTypes) == 0 {
		cfg.TaskTypes = map[string]string{"default": "statecharts/default.yaml"}
	}

	return cfg, nil
}

// StatechartPath returns the statechart file path for a given task type.
// Falls back to the "default" type if the named type is not configured.
// rootDir is used to resolve relative paths. Returns false if neither the
// named type nor "default" is configured.
func (c *Config) StatechartPath(taskType string) (string, bool) {
	if path, ok := c.TaskTypes[taskType]; ok {
		return path, true
	}
	if path, ok := c.TaskTypes["default"]; ok {
		return path, true
	}
	return "", false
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
