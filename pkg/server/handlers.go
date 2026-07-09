package server

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"srmullen/taipir/pkg/task"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetLanes(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string][]string{"lanes": s.cfg.Lanes})
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lane           := q.Get("lane")
	statusFilter   := q.Get("status")
	assignedFilter := q.Get("assigned")
	tagsFilter     := q.Get("tags")
	priorityFilter := q.Get("priority")
	parentFilter   := q.Get("parent")
	boardFilter    := q.Get("board")

	var tasks []*task.Task
	var err error
	if lane != "" {
		tasks, err = s.store.QueryByLane(lane)
	} else {
		tasks, err = s.store.QueryAll()
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if statusFilter != "" || assignedFilter != "" || tagsFilter != "" || priorityFilter != "" || parentFilter != "" || boardFilter != "" {
		var filtered []*task.Task
		for _, t := range tasks {
			if statusFilter != "" && t.Status != statusFilter {
				continue
			}
			if assignedFilter != "" && t.AssignedTo != assignedFilter {
				continue
			}
			if tagsFilter != "" && !task.ContainsValue(t.Tags, tagsFilter) {
				continue
			}
			if priorityFilter != "" && t.Priority != priorityFilter {
				continue
			}
			if parentFilter != "" && t.Parent != parentFilter {
				continue
			}
			if boardFilter != "" && t.Board != boardFilter {
				continue
			}
			filtered = append(filtered, t)
		}
		tasks = filtered
	}

	responses := make([]TaskResponse, len(tasks))
	for i, t := range tasks {
		responses[i] = taskToResponse(t)
	}
	if responses == nil {
		responses = []TaskResponse{}
	}
	writeJSON(w, http.StatusOK, map[string][]TaskResponse{"tasks": responses})
}

func (s *Server) handleGetTask(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")
	t, err := s.store.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("task %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	writeJSON(w, http.StatusOK, taskToResponse(t))
}

func (s *Server) handleCreateTask(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if strings.TrimSpace(req.Name) == "" {
		writeError(w, http.StatusBadRequest, `"name" is required`)
		return
	}
	if strings.TrimSpace(req.Lane) == "" {
		writeError(w, http.StatusBadRequest, `"lane" is required`)
		return
	}

	bc, ok := s.cfg.ResolveBoard(req.Board)
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("board %q is not configured", req.Board))
		return
	}
	targetDir := bc.Dir

	if !laneValid(req.Lane, bc.Lanes) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", req.Lane))
		return
	}

	createdAt := req.CreatedAt
	if createdAt == "" {
		createdAt = time.Now().Format("2006-01-02")
	}
	createdBy := req.CreatedBy
	if createdBy == "" {
		if u, err := user.Current(); err == nil {
			createdBy = u.Username
		}
	}

	t := &task.Task{
		Name:        req.Name,
		Description: req.Description,
		Lane:        req.Lane,
		Board:       req.Board,
		Status:      req.Status,
		Tags:        req.Tags,
		CreatedAt:   createdAt,
		CreatedBy:   createdBy,
		AssignedTo:  req.AssignedTo,
		Priority:    req.Priority,
		Estimate:    req.Estimate,
		DueDate:     req.DueDate,
		Parent:      req.Parent,
		DependsOn:   req.DependsOn,
		Related:     req.Related,
		BodyMD:      req.Body,
	}

	if err := os.MkdirAll(targetDir, 0755); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to create board directory")
		return
	}

	filePath := filepath.Join(targetDir, req.Name+".md")
	if _, err := os.Stat(filePath); err == nil {
		writeError(w, http.StatusConflict, fmt.Sprintf("task %q already exists", req.Name))
		return
	}

	t.FilePath = filePath
	if err := os.WriteFile(filePath, []byte(task.Format(*t)), 0644); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write task file")
		return
	}

	if err := s.store.Upsert(t); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sync task to database")
		return
	}

	writeJSON(w, http.StatusCreated, taskToResponse(t))
}

func (s *Server) handleUpdateTask(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	var req UpdateRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Name != name {
		writeError(w, http.StatusBadRequest, "name in body does not match URL")
		return
	}
	if strings.TrimSpace(req.Lane) == "" {
		writeError(w, http.StatusBadRequest, `"lane" is required`)
		return
	}

	existing, err := s.store.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("task %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if !laneValid(req.Lane, s.cfg.LanesForBoard(existing.Board)) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", req.Lane))
		return
	}

	t := &task.Task{
		Name:        req.Name,
		Description: req.Description,
		Lane:        req.Lane,
		Board:       existing.Board,
		Status:      req.Status,
		Tags:        req.Tags,
		CreatedAt:   req.CreatedAt,
		CreatedBy:   req.CreatedBy,
		AssignedTo:  req.AssignedTo,
		Priority:    req.Priority,
		Estimate:    req.Estimate,
		DueDate:     req.DueDate,
		Parent:      req.Parent,
		DependsOn:   req.DependsOn,
		Related:     req.Related,
		BodyMD:      req.Body,
		FilePath:    existing.FilePath,
	}

	if err := os.WriteFile(t.FilePath, []byte(task.Format(*t)), 0644); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write task file")
		return
	}

	if err := s.store.Upsert(t); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sync task to database")
		return
	}

	writeJSON(w, http.StatusOK, taskToResponse(t))
}

func (s *Server) handlePatchTask(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	existing, err := s.store.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("task %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Read the file to recover BodyMD (not stored in SQLite)
	full, err := task.ParseFile(existing.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read task file")
		return
	}
	// Board is derived from file location, not part of frontmatter, so
	// ParseFile never populates it (see ADR-0001); carry it over from the DB.
	full.Board = existing.Board

	var patch PatchRequest
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	applyPatch(full, patch)

	if patch.Lane != nil && !laneValid(full.Lane, s.cfg.LanesForBoard(full.Board)) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", full.Lane))
		return
	}

	if err := os.WriteFile(full.FilePath, []byte(task.Format(*full)), 0644); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write task file")
		return
	}

	if err := s.store.Upsert(full); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sync task to database")
		return
	}

	writeJSON(w, http.StatusOK, taskToResponse(full))
}

func (s *Server) handleDeleteTask(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	existing, err := s.store.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("task %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := os.Remove(existing.FilePath); err != nil && !os.IsNotExist(err) {
		writeError(w, http.StatusInternalServerError, "failed to delete task file")
		return
	}

	if err := s.store.Delete(name); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove task from database")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}

// laneValid returns true if lane is in the configured lanes list.
func laneValid(lane string, lanes []string) bool {
	for _, l := range lanes {
		if l == lane {
			return true
		}
	}
	return false
}
