package user

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"sort"
)

// SkillFile is a single file within a skill directory, with its path
// relative to the skill directory (slash-separated) and its raw content.
type SkillFile struct {
	Path string
	Data []byte
}

// ListSkillDirs returns the names of every skill subdirectory directly
// under skillsDir (an agent user's <dir>/skills/), sorted for deterministic
// output. A missing skillsDir (an agent with no skills authored yet)
// returns an empty slice, not an error.
func ListSkillDirs(skillsDir string) ([]string, error) {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []string{}, nil
		}
		return nil, fmt.Errorf("reading skills directory: %w", err)
	}

	var names []string
	for _, entry := range entries {
		if entry.IsDir() {
			names = append(names, entry.Name())
		}
	}
	sort.Strings(names)
	return names, nil
}

// WalkSkillFiles walks skillDir recursively, returning one SkillFile per
// file with its path relative to skillDir (slash-separated) and its raw
// content, sorted by path. Symlinks are skipped rather than followed —
// callers either inline file bytes into an HTTP response or copy them to a
// new location, and either way silently following a symlink out of
// skillDir would pull in whatever it points at.
func WalkSkillFiles(skillDir string) ([]SkillFile, error) {
	var files []SkillFile
	err := filepath.WalkDir(skillDir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		if d.Type()&fs.ModeSymlink != 0 {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, err := filepath.Rel(skillDir, path)
		if err != nil {
			return err
		}
		files = append(files, SkillFile{Path: filepath.ToSlash(rel), Data: data})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading skill files: %w", err)
	}

	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}
