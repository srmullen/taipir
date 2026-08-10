package server

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"unicode/utf8"

	"srmullen/taipir/pkg/user"
)

// SkillFileResponse is a single file within a skill, for
// GET /api/users/{name}/bundle.
type SkillFileResponse struct {
	Path     string `json:"path"`
	Content  string `json:"content"`
	Encoding string `json:"encoding"` // "text" or "base64"
}

// SkillResponse is a single skill — one <users_dir>/<name>/skills/
// subdirectory — for GET /api/users/{name}/bundle.
type SkillResponse struct {
	Name  string              `json:"name"`
	Files []SkillFileResponse `json:"files"`
}

// UserBundleResponse is the JSON representation for
// GET /api/users/{name}/bundle: an agent-kind user's identity plus its
// skills' content inlined, per docs/adr/0022-user-http-api-surface.md.
type UserBundleResponse struct {
	Name        string          `json:"name"`
	Kind        string          `json:"kind"`
	Description string          `json:"description,omitempty"`
	Body        string          `json:"body,omitempty"`
	Skills      []SkillResponse `json:"skills"`
}

func (s *Server) handleGetUserBundle(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	u, err := s.userStore.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("user %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if u.Kind != user.KindAgent {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("user %q is not an agent", name))
		return
	}

	// Read the file to recover BodyMD (not stored in SQLite, see ADR-0020)
	full, err := user.ParseFile(u.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read user file")
		return
	}

	skills, err := loadSkills(filepath.Join(u.Dir, "skills"))
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, UserBundleResponse{
		Name:        full.Name,
		Kind:        full.Kind,
		Description: full.Description,
		Body:        full.BodyMD,
		Skills:      skills,
	})
}

// loadSkills walks skillsDir (an agent user's <dir>/skills/), returning one
// SkillResponse per direct subdirectory with its files' content inlined,
// sorted by name for deterministic output. A missing skillsDir (an agent
// with no skills yet) returns an empty slice, not an error.
func loadSkills(skillsDir string) ([]SkillResponse, error) {
	entries, err := os.ReadDir(skillsDir)
	if err != nil {
		if os.IsNotExist(err) {
			return []SkillResponse{}, nil
		}
		return nil, fmt.Errorf("reading skills directory: %w", err)
	}

	skills := make([]SkillResponse, 0, len(entries))
	for _, entry := range entries {
		if !entry.IsDir() {
			continue
		}
		files, err := loadSkillFiles(filepath.Join(skillsDir, entry.Name()))
		if err != nil {
			return nil, err
		}
		skills = append(skills, SkillResponse{Name: entry.Name(), Files: files})
	}

	sort.Slice(skills, func(i, j int) bool { return skills[i].Name < skills[j].Name })
	return skills, nil
}

// loadSkillFiles walks skillDir recursively, returning one
// SkillFileResponse per file with its path relative to skillDir (slash-
// separated) and its content inlined, sorted by path. Symlinks are skipped
// rather than followed — this endpoint's whole purpose is inlining file
// bytes into an HTTP response, so silently following a symlink out of
// skillDir would exfiltrate whatever it points at.
func loadSkillFiles(skillDir string) ([]SkillFileResponse, error) {
	var files []SkillFileResponse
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
		content, encoding := encodeSkillFile(data)
		files = append(files, SkillFileResponse{
			Path:     filepath.ToSlash(rel),
			Content:  content,
			Encoding: encoding,
		})
		return nil
	})
	if err != nil {
		return nil, fmt.Errorf("reading skill files: %w", err)
	}

	sort.Slice(files, func(i, j int) bool { return files[i].Path < files[j].Path })
	return files, nil
}

// encodeSkillFile returns data as "text" if it's valid, NUL-free UTF-8, or
// base64-encodes it otherwise so a binary asset in a skill bundle degrades
// gracefully instead of corrupting the response.
func encodeSkillFile(data []byte) (content, encoding string) {
	if utf8.Valid(data) && !bytes.ContainsRune(data, 0) {
		return string(data), "text"
	}
	return base64.StdEncoding.EncodeToString(data), "base64"
}
