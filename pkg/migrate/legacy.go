package migrate

import (
	"fmt"

	"github.com/BurntSushi/toml"
)

// legacyConfig is the part of a pre-ADR-0028 taipir.toml that migration
// needs: where tasks live, and the boards and lanes the file declared. It
// is the only reader of that shape; config.Load refuses it.
type legacyConfig struct {
	TasksDir  string                 `toml:"tasks_dir"`
	BoardsDir string                 `toml:"boards_dir"`
	Lanes     legacyLanes            `toml:"lanes"`
	Boards    map[string]legacyBoard `toml:"boards"`

	// hasLanes and hasBoards record whether the file defines each legacy
	// key at all, as opposed to defining it empty.
	hasLanes  bool
	hasBoards bool
}

// legacyBoard is one [boards.<name>] table. Dir is relative to tasks_dir
// unless absolute, and defaults to the board's name; Prefix defaults to
// Dir's base name.
type legacyBoard struct {
	Dir    string      `toml:"dir"`
	Lanes  legacyLanes `toml:"lanes"`
	Prefix string      `toml:"prefix"`
}

// legacyLanes is an ordered lane list. taipir.toml wrote it either as an
// array of names or as an array of { name, hidden } tables, freely mixed.
// The hidden flag is accepted and dropped: a hidden lane migrates to an
// ordinary one.
type legacyLanes []string

func (ls *legacyLanes) UnmarshalTOML(data any) error {
	items, ok := data.([]any)
	if !ok {
		return fmt.Errorf("lanes: expected an array, got %T", data)
	}
	result := make(legacyLanes, 0, len(items))
	for _, item := range items {
		switch v := item.(type) {
		case string:
			result = append(result, v)
		case map[string]any:
			name, _ := v["name"].(string)
			if name == "" {
				return fmt.Errorf("lanes: entry %v missing a \"name\" string", v)
			}
			result = append(result, name)
		default:
			return fmt.Errorf("lanes: entry must be a string or a table, got %T", item)
		}
	}
	*ls = result
	return nil
}

// legacyDefaultLanes are the lanes the default board had when taipir.toml
// declared none.
var legacyDefaultLanes = legacyLanes{"backlog", "todo", "in-progress", "review", "done", "cancelled"}

// legacyDefaultTasksDir is the tasks_dir a taipir.toml without one meant.
const legacyDefaultTasksDir = "tasks"

// readLegacy parses a legacy taipir.toml, applying the defaults the old
// loader applied.
func readLegacy(path string, data []byte) (legacyConfig, error) {
	var cfg legacyConfig
	md, err := toml.Decode(string(data), &cfg)
	if err != nil {
		return legacyConfig{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	cfg.hasLanes = md.IsDefined("lanes")
	cfg.hasBoards = md.IsDefined("boards")

	if cfg.TasksDir == "" {
		cfg.TasksDir = legacyDefaultTasksDir
	}
	if len(cfg.Lanes) == 0 {
		cfg.Lanes = legacyDefaultLanes
	}
	for name, b := range cfg.Boards {
		if len(b.Lanes) == 0 {
			return legacyConfig{}, fmt.Errorf("%s: board %q: lanes are required", path, name)
		}
		if b.Dir == "" {
			b.Dir = name
		}
		cfg.Boards[name] = b
	}
	return cfg, nil
}

// legacyCompletedLanes is the set of lane names the old 'taipir execute'
// treated as finished. It was always computed from the default board's
// lanes and then applied, by name, to a blocker on any board: the lanes
// called done, complete, finished or shipped, or — when there was none —
// the second-to-last lane.
func legacyCompletedLanes(defaultLanes []string) map[string]bool {
	set := map[string]bool{}
	for _, l := range defaultLanes {
		if l == "done" || l == "complete" || l == "finished" || l == "shipped" {
			set[l] = true
		}
	}
	if len(set) == 0 && len(defaultLanes) >= 2 {
		set[defaultLanes[len(defaultLanes)-2]] = true
	}
	return set
}
