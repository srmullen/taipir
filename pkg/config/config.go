package config

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// Lane is a single stage in a board's ordered Kanban-style workflow. Hidden
// lanes remain ordinary lanes — tasks can be filed to and queried by them —
// they are just excluded from the board view's rendered columns.
type Lane struct {
	Name   string
	Hidden bool
}

// Lanes is a board's ordered lane list. It parses from taipir.toml as either
// the legacy flat array of strings (every lane defaults to not-hidden) or an
// array of per-lane tables with "name" and optional "hidden" fields, e.g.
// `lanes = [{ name = "backlog", hidden = true }, { name = "todo" }]`.
type Lanes []Lane

// UnmarshalTOML implements toml.Unmarshaler so Lanes accepts both the legacy
// flat-string shape and the new per-lane-table shape.
func (ls *Lanes) UnmarshalTOML(data any) error {
	items, ok := data.([]any)
	if !ok {
		return fmt.Errorf("lanes: expected an array, got %T", data)
	}

	result := make(Lanes, 0, len(items))
	for _, item := range items {
		switch v := item.(type) {
		case string:
			result = append(result, Lane{Name: v})
		case map[string]any:
			name, _ := v["name"].(string)
			if name == "" {
				return fmt.Errorf("lanes: entry %v missing a \"name\" string", v)
			}
			hidden, _ := v["hidden"].(bool)
			result = append(result, Lane{Name: name, Hidden: hidden})
		default:
			return fmt.Errorf("lanes: entry must be a string or a table, got %T", item)
		}
	}
	*ls = result
	return nil
}

// Names returns the ordered list of lane names, hidden or not. Returns nil
// for a nil receiver, so callers distinguishing "no lanes" from "board not
// configured" (e.g. LanesForBoard) don't need a separate nil check.
func (ls Lanes) Names() []string {
	if ls == nil {
		return nil
	}
	names := make([]string, len(ls))
	for i, l := range ls {
		names[i] = l.Name
	}
	return names
}

var DefaultLanes = Lanes{
	{Name: "backlog"},
	{Name: "todo"},
	{Name: "in-progress"},
	{Name: "review"},
	{Name: "done"},
	{Name: "cancelled"},
}

// DefaultTasksDir is the tasks_dir used when a project has no config file
// or leaves the field unset.
const DefaultTasksDir = "tasks"

// DefaultUsersDir is the users_dir used when a project has no config file
// or leaves the field unset.
const DefaultUsersDir = "users"

// DefaultDBPath is the db_path used when a project has no config file or
// leaves the field unset.
var DefaultDBPath = filepath.Join(".taipir", "index.db")

// ExecutorConfig holds configuration for a named executor.
type ExecutorConfig struct {
	ScriptDir string `toml:"script_dir"`
}

// BoardConfig holds configuration for a single named board: a partition of
// tasks with its own directory and lane list. Dir is relative to TasksDir
// unless it is an absolute path. Prefix is used only to suggest new task
// names (never enforced).
type BoardConfig struct {
	Dir    string `toml:"dir"`
	Lanes  Lanes  `toml:"lanes"`
	Prefix string `toml:"prefix"`
}

// Config holds the project configuration.
type Config struct {
	Title     string                    `toml:"title"`
	TasksDir  string                    `toml:"tasks_dir"`
	UsersDir  string                    `toml:"users_dir"`
	DBPath    string                    `toml:"db_path"`
	Lanes     Lanes                     `toml:"lanes"`
	Boards    map[string]BoardConfig    `toml:"boards"`
	Executors map[string]ExecutorConfig `toml:"executors"`
}

// Load reads taipir.toml from the given root directory.
// Returns defaults if the file doesn't exist.
func Load(rootDir string) (*Config, error) {
	cfg := &Config{
		TasksDir: DefaultTasksDir,
		UsersDir: DefaultUsersDir,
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
	if cfg.UsersDir == "" {
		cfg.UsersDir = DefaultUsersDir
	}
	if cfg.DBPath == "" {
		cfg.DBPath = DefaultDBPath
	}
	if len(cfg.Lanes) == 0 {
		cfg.Lanes = DefaultLanes
	}

	for name, b := range cfg.Boards {
		if len(b.Lanes) == 0 {
			return nil, fmt.Errorf("board %q: lanes are required", name)
		}
		if b.Dir == "" {
			b.Dir = name
		}
		if b.Prefix == "" {
			b.Prefix = filepath.Base(b.Dir)
		}
		cfg.Boards[name] = b
	}

	return cfg, nil
}

// Resolve makes relative paths absolute relative to rootDir.
func (c *Config) Resolve(rootDir string) {
	if !filepath.IsAbs(c.TasksDir) {
		c.TasksDir = filepath.Join(rootDir, c.TasksDir)
	}
	if !filepath.IsAbs(c.UsersDir) {
		c.UsersDir = filepath.Join(rootDir, c.UsersDir)
	}
	if !filepath.IsAbs(c.DBPath) {
		c.DBPath = filepath.Join(rootDir, c.DBPath)
	}
	for name, b := range c.Boards {
		if !filepath.IsAbs(b.Dir) {
			b.Dir = filepath.Join(c.TasksDir, b.Dir)
		}
		c.Boards[name] = b
	}
}

// LanesForBoard returns the ordered list of lane names (hidden or not) for
// the given board name, or the top-level (default board) lanes when board is
// empty. Returns nil if board is non-empty but not configured.
func (c *Config) LanesForBoard(board string) []string {
	return c.LaneDetails(board).Names()
}

// LaneDetails returns the lane list, including each lane's hidden flag, for
// the given board name, or the top-level (default board) lanes when board is
// empty. Returns nil if board is non-empty but not configured. This is the
// only accessor that exposes visibility; LanesForBoard remains the
// plain-names accessor every other consumer uses.
func (c *Config) LaneDetails(board string) Lanes {
	if board == "" {
		return c.Lanes
	}
	if b, ok := c.Boards[board]; ok {
		return b.Lanes
	}
	return nil
}

// ResolveBoard returns the effective BoardConfig for board: TasksDir/Lanes
// wrapped as a BoardConfig for the default board (an empty board name), or
// the named board's own config. The default board's Prefix defaults to
// filepath.Base(TasksDir), mirroring how Load defaults a named board's
// Prefix to filepath.Base(Dir). Returns ok=false if board is non-empty but
// not configured.
func (c *Config) ResolveBoard(board string) (BoardConfig, bool) {
	if board == "" {
		return BoardConfig{Dir: c.TasksDir, Lanes: c.Lanes, Prefix: filepath.Base(c.TasksDir)}, true
	}
	b, ok := c.Boards[board]
	return b, ok
}

// BoardDirs returns a map of board name to resolved directory, suitable for
// passing to task.ParseDir. Call after Resolve so directories are absolute.
func (c *Config) BoardDirs() map[string]string {
	dirs := make(map[string]string, len(c.Boards))
	for name, b := range c.Boards {
		dirs[name] = b.Dir
	}
	return dirs
}

// BoardForFile returns the name of the board whose directory directly
// contains path, or "" (the default board) if path isn't directly inside
// any configured board's directory. Call after Resolve so board Dirs are
// absolute.
func (c *Config) BoardForFile(path string) (string, error) {
	abs, err := filepath.Abs(path)
	if err != nil {
		return "", fmt.Errorf("resolving %s: %w", path, err)
	}
	dir := filepath.Dir(abs)
	for name, b := range c.Boards {
		if b.Dir == dir {
			return name, nil
		}
	}

	// Fall back to a symlink-resolved comparison: paths built from os.Getwd()
	// (which resolves symlinks, e.g. macOS's /var -> /private/var) can
	// otherwise mismatch a caller-supplied path that was never resolved.
	dirReal := resolveSymlinks(dir)
	for name, b := range c.Boards {
		if resolveSymlinks(b.Dir) == dirReal {
			return name, nil
		}
	}
	return "", nil
}

// resolveSymlinks returns the symlink-resolved form of path, or path
// unchanged if it doesn't exist or can't be resolved.
func resolveSymlinks(path string) string {
	if real, err := filepath.EvalSymlinks(path); err == nil {
		return real
	}
	return path
}
