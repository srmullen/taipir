package config

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/BurntSushi/toml"
)

// ErrProjectNotFound indicates FindProjectRoot walked up to the filesystem
// root without finding a taipir.toml anywhere above the start directory.
var ErrProjectNotFound = errors.New("no taipir.toml found")

// ResolvedRoot describes the outcome of walking up to find a project.
type ResolvedRoot struct {
	// Dir is the absolute path to the directory containing the real
	// (non-pointer) taipir.toml in effect.
	Dir string
	// PointerPath is the absolute path to the pointer file that redirected
	// resolution to Dir, or "" if no pointer was involved.
	PointerPath string
}

// rawConfig is used to sniff a taipir.toml's shape before deciding whether
// it's a pointer or a real config, without applying Load's defaults (which
// would make every field look "set"). It embeds Config rather than
// redeclaring its fields, so a new Config field only needs a check added to
// hasOtherFields, not a second field declaration to keep in sync. legacy
// records whether the file carries a legacy board/lane key, which Config no
// longer has a field for: such a file is still a project (so it can be found
// and migrated), and still cannot be a pointer.
type rawConfig struct {
	ProjectDir string `toml:"project_dir"`
	Config
	legacy bool
}

func (r rawConfig) isPointer() bool {
	return r.ProjectDir != ""
}

func (r rawConfig) hasOtherFields() bool {
	return r.Title != "" || r.TasksDir != "" || r.DBPath != "" || r.BoardsDir != "" || r.legacy || len(r.Executors) > 0
}

// FindProjectRoot walks up the directory tree from startDir (inclusive),
// checking each directory in turn for a taipir.toml, up to and including the
// filesystem root. There is no repo-boundary stop (no .git, no $HOME) —
// taipir has no dependency on git, so a git-aware boundary would introduce
// one. If the taipir.toml found is a pointer (contains only project_dir), it
// is followed exactly one hop to the directory it names; that directory
// must contain a real (non-pointer) taipir.toml, or resolution fails.
//
// Returns ErrProjectNotFound if no taipir.toml exists anywhere from startDir
// up to the filesystem root.
func FindProjectRoot(startDir string) (ResolvedRoot, error) {
	abs, err := filepath.Abs(startDir)
	if err != nil {
		return ResolvedRoot{}, fmt.Errorf("resolving %s: %w", startDir, err)
	}

	dir := abs
	for {
		configPath := filepath.Join(dir, "taipir.toml")
		data, err := os.ReadFile(configPath)
		if err == nil {
			return resolveFound(dir, configPath, data)
		}
		if !os.IsNotExist(err) {
			return ResolvedRoot{}, fmt.Errorf("reading %s: %w", configPath, err)
		}

		parent := filepath.Dir(dir)
		if parent == dir {
			return ResolvedRoot{}, fmt.Errorf("%w: searched from %s up to the filesystem root; run 'taipir init' to create a project, or pass --root to point at an existing one", ErrProjectNotFound, abs)
		}
		dir = parent
	}
}

// resolveFound decides whether the taipir.toml just found at configPath (in
// directory dir) is a real config or a pointer, following exactly one hop if
// it's the latter.
func resolveFound(dir, configPath string, data []byte) (ResolvedRoot, error) {
	raw, err := parseRawConfig(configPath, data)
	if err != nil {
		return ResolvedRoot{}, err
	}
	if !raw.isPointer() {
		return ResolvedRoot{Dir: dir}, nil
	}

	target := raw.ProjectDir
	if !filepath.IsAbs(target) {
		target = filepath.Join(dir, target)
	}
	target = filepath.Clean(target)

	targetConfigPath := filepath.Join(target, "taipir.toml")
	targetData, err := os.ReadFile(targetConfigPath)
	if err != nil {
		if os.IsNotExist(err) {
			return ResolvedRoot{}, fmt.Errorf("pointer %s targets %s, which has no taipir.toml", configPath, target)
		}
		return ResolvedRoot{}, fmt.Errorf("reading %s: %w", targetConfigPath, err)
	}

	targetRaw, err := parseRawConfig(targetConfigPath, targetData)
	if err != nil {
		return ResolvedRoot{}, err
	}
	if targetRaw.isPointer() {
		return ResolvedRoot{}, fmt.Errorf("pointer %s targets %s, which is itself a pointer; pointer chains are not supported", configPath, targetConfigPath)
	}

	return ResolvedRoot{Dir: target, PointerPath: configPath}, nil
}

func parseRawConfig(path string, data []byte) (rawConfig, error) {
	var raw rawConfig
	md, err := toml.Decode(string(data), &raw)
	if err != nil {
		return rawConfig{}, fmt.Errorf("parsing %s: %w", path, err)
	}
	for _, key := range legacyKeys {
		raw.legacy = raw.legacy || md.IsDefined(key)
	}
	if raw.isPointer() && raw.hasOtherFields() {
		return rawConfig{}, fmt.Errorf("%s: project_dir cannot be combined with other config fields (tasks_dir, boards_dir, db_path, executors)", path)
	}
	return raw, nil
}
