package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"os"
	osuser "os/user"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"
	"srmullen/taipir/pkg/writepath"
)

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
}

func (s *Server) handleGetProject(w http.ResponseWriter, r *http.Request) {
	writeJSON(w, http.StatusOK, projectResponse{Title: s.config().Title})
}

func (s *Server) handleGetBoards(w http.ResponseWriter, r *http.Request) {
	cfg := s.config()
	boards := []boardResponse{
		{Name: "", Lanes: lanesToResponse(cfg.Lanes, cfg.TasksDir), Prefix: filepath.Base(cfg.TasksDir)},
	}
	for name, b := range cfg.Boards {
		boards = append(boards, boardResponse{Name: name, Lanes: lanesToResponse(b.Lanes, b.Dir), Prefix: b.Prefix})
	}
	sort.Slice(boards, func(i, j int) bool { return boards[i].Name < boards[j].Name })
	writeJSON(w, http.StatusOK, boards)
}

func (s *Server) handleListTasks(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	lane := q.Get("lane")
	boardFilter := q.Get("board")

	var tasks []*task.Task
	var err error
	switch {
	case lane != "":
		tasks, err = s.store.QueryByLane(lane)
	case q.Has("board"):
		// Has, not != "", so an explicit ?board= (empty value) scopes to the
		// default board rather than falling through to the no-filter case.
		tasks, err = s.store.QueryByBoard(boardFilter)
	default:
		tasks, err = s.store.QueryAll()
	}
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Known gap: when ?lane= is also set, the switch above takes the
	// QueryByLane path and skips QueryByBoard, so an explicit empty ?board=
	// (the default board) isn't enforced here — Filter.Board=="" is a no-op,
	// same as "no board filter" (see task.Filter.Apply). Only affects callers
	// combining lane and an explicit default-board filter; no current caller
	// does this. Revisit if/when a caller needs both scoped together.
	f := task.Filter{
		Status:     q.Get("status"),
		AssignedTo: q.Get("assigned"),
		Tags:       q.Get("tags"),
		Priority:   q.Get("priority"),
		Parent:     q.Get("parent"),
		Board:      boardFilter,
	}
	tasks = f.Apply(tasks)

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

	// Read the file to recover BodyMD (not stored in SQLite)
	full, err := task.ParseFile(t.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read task file")
		return
	}
	// Board is derived from file location, not part of frontmatter, so
	// ParseFile never populates it (see ADR-0001); carry it over from the DB.
	full.Board = t.Board

	writeJSON(w, http.StatusOK, taskToResponse(full))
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

	bc, ok := s.config().ResolveBoard(req.Board)
	if !ok {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("board %q is not configured", req.Board))
		return
	}
	targetDir := bc.Dir

	if !laneValid(req.Lane, bc.Lanes.Names()) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", req.Lane))
		return
	}

	createdAt := req.CreatedAt
	if createdAt == "" {
		createdAt = time.Now().Format("2006-01-02")
	}
	createdBy := req.CreatedBy
	if createdBy == "" {
		if u, err := osuser.Current(); err == nil {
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

	if err := writepath.Create(targetDir, t, s.store); err != nil {
		if errors.Is(err, writepath.ErrTaskExists) {
			writeError(w, http.StatusConflict, fmt.Sprintf("task %q already exists", req.Name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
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

	if !laneValid(req.Lane, s.config().LanesForBoard(existing.Board)) {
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

	if err := writepath.Update(t, s.store); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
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

	if patch.Lane != nil && !laneValid(full.Lane, s.config().LanesForBoard(full.Board)) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", full.Lane))
		return
	}

	if err := writepath.Update(full, s.store); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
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

// writeUserValidationErrors writes a 400 response joining u.Validate()'s
// errors and returns true if there were any, false (and writes nothing) if
// u is valid.
func writeUserValidationErrors(w http.ResponseWriter, u *user.User) bool {
	errs := u.Validate()
	if len(errs) == 0 {
		return false
	}
	msgs := make([]string, len(errs))
	for i, e := range errs {
		msgs[i] = e.Error()
	}
	writeError(w, http.StatusBadRequest, strings.Join(msgs, "; "))
	return true
}

func (s *Server) handleListUsers(w http.ResponseWriter, r *http.Request) {
	users, err := s.userStore.QueryAll()
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	responses := make([]UserResponse, len(users))
	for i, u := range users {
		responses[i] = userToResponse(u)
	}
	writeJSON(w, http.StatusOK, map[string][]UserResponse{"users": responses})
}

func (s *Server) handleGetUser(w http.ResponseWriter, r *http.Request) {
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

	// Read the file to recover BodyMD (not stored in SQLite, see ADR-0020)
	full, err := user.ParseFile(u.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read user file")
		return
	}

	writeJSON(w, http.StatusOK, userToResponse(full))
}

func (s *Server) handleCreateUser(w http.ResponseWriter, r *http.Request) {
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	createdAt := req.CreatedAt
	if createdAt == "" {
		createdAt = time.Now().Format("2006-01-02")
	}
	createdBy := req.CreatedBy
	if createdBy == "" {
		if u, err := osuser.Current(); err == nil {
			createdBy = u.Username
		}
	}

	dir := filepath.Join(s.config().UsersDir, req.Name)
	u := &user.User{
		Name:        req.Name,
		Kind:        req.Kind,
		Description: req.Description,
		CreatedAt:   createdAt,
		CreatedBy:   createdBy,
		BodyMD:      req.Body,
		Dir:         dir,
		FilePath:    filepath.Join(dir, user.FileName),
	}

	if writeUserValidationErrors(w, u) {
		return
	}

	if err := writepath.CreateFile(dir, u.FilePath, user.Format(*u), func() error { return s.userStore.Upsert(u) }); err != nil {
		if errors.Is(err, writepath.ErrExists) {
			writeError(w, http.StatusConflict, fmt.Sprintf("user %q already exists", req.Name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, userToResponse(u))
}

func (s *Server) handleUpdateUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	var req UpdateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	if req.Name != name {
		writeError(w, http.StatusBadRequest, "name in body does not match URL")
		return
	}

	existing, err := s.userStore.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("user %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	u := &user.User{
		Name:        req.Name,
		Kind:        req.Kind,
		Description: req.Description,
		CreatedAt:   req.CreatedAt,
		CreatedBy:   req.CreatedBy,
		BodyMD:      req.Body,
		Dir:         existing.Dir,
		FilePath:    existing.FilePath,
	}

	if writeUserValidationErrors(w, u) {
		return
	}

	if err := writepath.UpdateFile(u.FilePath, user.Format(*u), func() error { return s.userStore.Upsert(u) }); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, userToResponse(u))
}

func (s *Server) handlePatchUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	existing, err := s.userStore.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("user %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	// Read the file to recover BodyMD (not stored in SQLite, see ADR-0020)
	full, err := user.ParseFile(existing.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read user file")
		return
	}

	var patch PatchUserRequest
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	applyUserPatch(full, patch)

	if writeUserValidationErrors(w, full) {
		return
	}

	if err := writepath.UpdateFile(full.FilePath, user.Format(*full), func() error { return s.userStore.Upsert(full) }); err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, userToResponse(full))
}

func (s *Server) handleDeleteUser(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	existing, err := s.userStore.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("user %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	if err := os.Remove(existing.FilePath); err != nil && !os.IsNotExist(err) {
		writeError(w, http.StatusInternalServerError, "failed to delete user file")
		return
	}

	if err := s.userStore.Delete(name); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to remove user from database")
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
