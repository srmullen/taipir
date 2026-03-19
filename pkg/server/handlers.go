package server

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"os/user"
	"path/filepath"
	"strings"
	"time"

	"srmullen/taipir/pkg/bus"
	"srmullen/taipir/pkg/statechart"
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

	if statusFilter != "" || assignedFilter != "" || tagsFilter != "" || priorityFilter != "" || parentFilter != "" {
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
	if !laneValid(req.Lane, s.cfg.Lanes) {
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

	filePath := filepath.Join(s.cfg.TasksDir, req.Name+".md")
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
	if !laneValid(req.Lane, s.cfg.Lanes) {
		writeError(w, http.StatusBadRequest, fmt.Sprintf("lane %q is not configured", req.Lane))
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

	t := &task.Task{
		Name:        req.Name,
		Description: req.Description,
		Lane:        req.Lane,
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

	var patch PatchRequest
	if err := json.NewDecoder(r.Body).Decode(&patch); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}

	applyPatch(full, patch)

	if patch.Lane != nil && !laneValid(full.Lane, s.cfg.Lanes) {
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

func (s *Server) handleTaskEvent(w http.ResponseWriter, r *http.Request) {
	name := r.PathValue("name")

	// 1. Load the task. Query the store for FilePath, then parse the markdown
	// file for the full task (Type, State, Verify etc. are not stored in the DB).
	stub, err := s.store.QueryByName(name)
	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, fmt.Sprintf("task %q not found", name))
			return
		}
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}
	t, err := task.ParseFile(stub.FilePath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "failed to read task file")
		return
	}

	var req SendEventRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return
	}
	if strings.TrimSpace(req.Event) == "" {
		writeError(w, http.StatusBadRequest, `"event" is required`)
		return
	}

	// 2. Resolve the statechart.
	taskType := t.Type
	if taskType == "" {
		taskType = "default"
	}
	scPath, ok := s.cfg.StatechartPath(taskType)
	if !ok {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("no statechart configured for task type %q", taskType))
		return
	}
	// Resolve relative path from the project root.
	if !filepath.IsAbs(scPath) {
		scPath = filepath.Join(s.cfg.RootDir, scPath)
	}

	sc, err := s.loadStatechart(scPath)
	if err != nil {
		writeError(w, http.StatusInternalServerError, fmt.Sprintf("loading statechart: %v", err))
		return
	}

	// 3. Build template vars.
	taskVars := map[string]string{
		"task.name":     t.Name,
		"task.state":    t.State,
		"task.type":     t.Type,
		"task.verify":   t.Verify,
		"task.assigned": t.AssignedTo,
	}

	// 4. Evaluate the transition.
	m := statechart.NewMachine(sc)
	fromState := t.State
	result := m.Send(r.Context(), fromState, req.Event, taskVars)

	evt := bus.TaskEvent{
		TaskName:  name,
		FromState: fromState,
		ToState:   result.NextState,
		Trigger:   req.Event,
		Timestamp: time.Now().UTC(),
	}

	if !result.Accepted {
		evt.Type = bus.EventTaskTransitionRejected
		evt.Error = result.GuardError
		publishEvent(r.Context(), s.bus, "taipir.tasks."+name+".state", evt)
		writeJSON(w, http.StatusUnprocessableEntity, SendEventResponse{
			Task:     name,
			From:     fromState,
			Accepted: false,
			Error:    result.GuardError,
		})
		return
	}

	// 5. Persist the new state.
	t.State = result.NextState
	t.Lane = result.NextState // keep Lane in sync for backward compat

	if err := os.WriteFile(t.FilePath, []byte(task.Format(*t)), 0644); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to write task file")
		return
	}
	if err := s.store.Upsert(t); err != nil {
		writeError(w, http.StatusInternalServerError, "failed to sync task to database")
		return
	}

	// 6. Publish state-changed event.
	evt.Type = bus.EventTaskStateChanged
	publishEvent(r.Context(), s.bus, "taipir.tasks."+name+".state", evt)
	// Per-destination-state convenience subject.
	publishEvent(r.Context(), s.bus, "taipir.tasks."+name+".state."+result.NextState, evt)

	// 7. Execute actions asynchronously.
	go executeActions(result.Actions, taskVars, s.bus)

	writeJSON(w, http.StatusOK, SendEventResponse{
		Task:     name,
		From:     fromState,
		To:       result.NextState,
		Accepted: true,
	})
}

// publishEvent marshals evt and publishes it to subject, logging on error.
func publishEvent(ctx context.Context, b bus.EventBus, subject string, evt bus.TaskEvent) {
	data, err := marshalJSON(evt)
	if err != nil {
		return
	}
	_ = b.Publish(ctx, subject, data)
}

// executeActions runs all statechart actions after a transition, non-blocking.
func executeActions(actions []statechart.Action, taskVars map[string]string, b bus.EventBus) {
	for _, a := range actions {
		switch a.Type {
		case "publish":
			data := []byte(a.Payload)
			_ = b.Publish(context.Background(), a.Subject, data)
		case "run":
			cmd := exec.CommandContext(context.Background(), "sh", "-c", a.Command)
			_ = cmd.Run()
		}
	}
}

// marshalJSON encodes v to JSON bytes.
func marshalJSON(v any) ([]byte, error) {
	var buf strings.Builder
	enc := json.NewEncoder(&buf)
	if err := enc.Encode(v); err != nil {
		return nil, err
	}
	return []byte(buf.String()), nil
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
