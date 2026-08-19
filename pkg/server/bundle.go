package server

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"net/http"
	"path/filepath"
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
	names, err := user.ListSkillDirs(skillsDir)
	if err != nil {
		return nil, err
	}

	skills := make([]SkillResponse, 0, len(names))
	for _, name := range names {
		files, err := user.WalkSkillFiles(filepath.Join(skillsDir, name))
		if err != nil {
			return nil, err
		}
		skillFiles := make([]SkillFileResponse, len(files))
		for i, f := range files {
			content, encoding := encodeSkillFile(f.Data)
			skillFiles[i] = SkillFileResponse{Path: f.Path, Content: content, Encoding: encoding}
		}
		skills = append(skills, SkillResponse{Name: name, Files: skillFiles})
	}

	return skills, nil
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
