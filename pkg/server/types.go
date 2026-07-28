package server

import (
	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/task"
)

// laneResponse is the JSON representation of a single lane within a board's
// lane list for GET /api/boards.
type laneResponse struct {
	Name   string `json:"name"`
	Hidden bool   `json:"hidden"`
}

// boardResponse is the JSON representation of a single board for GET /api/boards.
type boardResponse struct {
	Name   string         `json:"name"`
	Lanes  []laneResponse `json:"lanes"`
	Prefix string         `json:"prefix"`
}

// lanesToResponse converts a config.Lanes into its JSON representation.
func lanesToResponse(lanes config.Lanes) []laneResponse {
	out := make([]laneResponse, len(lanes))
	for i, l := range lanes {
		out[i] = laneResponse{Name: l.Name, Hidden: l.Hidden}
	}
	return out
}

// TaskResponse is the JSON representation sent to clients.
type TaskResponse struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
	Lane        string `json:"lane"`
	Board       string `json:"board,omitempty"`
	Status      string `json:"status,omitempty"`
	Tags        string `json:"tags,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	CreatedBy   string `json:"created_by,omitempty"`
	AssignedTo  string `json:"assigned_to,omitempty"`
	Priority    string `json:"priority,omitempty"`
	Estimate    string `json:"estimate,omitempty"`
	DueDate     string `json:"due_date,omitempty"`
	UpdatedAt   string `json:"updated_at,omitempty"`
	Parent      string `json:"parent,omitempty"`
	DependsOn   string `json:"depends_on,omitempty"`
	Related     string `json:"related,omitempty"`
	FilePath    string `json:"file_path,omitempty"`
	Body        string `json:"body,omitempty"`
}

// CreateRequest is the body for POST /api/tasks.
type CreateRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	Lane        string `json:"lane"`
	Board       string `json:"board"`
	Status      string `json:"status"`
	Tags        string `json:"tags"`
	CreatedAt   string `json:"created_at"`
	CreatedBy   string `json:"created_by"`
	AssignedTo  string `json:"assigned_to"`
	Priority    string `json:"priority"`
	Estimate    string `json:"estimate"`
	DueDate     string `json:"due_date"`
	Parent      string `json:"parent"`
	DependsOn   string `json:"depends_on"`
	Related     string `json:"related"`
	Body        string `json:"body"`
}

// UpdateRequest is the body for PUT /api/tasks/{name} (full replacement).
type UpdateRequest = CreateRequest

// PatchRequest is the body for PATCH /api/tasks/{name}.
// All fields are pointers so absent fields are distinguishable from empty strings.
type PatchRequest struct {
	Description *string `json:"description"`
	Lane        *string `json:"lane"`
	Status      *string `json:"status"`
	Tags        *string `json:"tags"`
	AssignedTo  *string `json:"assigned_to"`
	Priority    *string `json:"priority"`
	Estimate    *string `json:"estimate"`
	DueDate     *string `json:"due_date"`
	UpdatedAt   *string `json:"updated_at"`
	Parent      *string `json:"parent"`
	DependsOn   *string `json:"depends_on"`
	Related     *string `json:"related"`
	Body        *string `json:"body"`
}

// taskToResponse converts a task.Task to its JSON representation.
func taskToResponse(t *task.Task) TaskResponse {
	return TaskResponse{
		Name:        t.Name,
		Description: t.Description,
		Lane:        t.Lane,
		Board:       t.Board,
		Status:      t.Status,
		Tags:        t.Tags,
		CreatedAt:   t.CreatedAt,
		CreatedBy:   t.CreatedBy,
		AssignedTo:  t.AssignedTo,
		Priority:    t.Priority,
		Estimate:    t.Estimate,
		DueDate:     t.DueDate,
		UpdatedAt:   t.UpdatedAt,
		Parent:      t.Parent,
		DependsOn:   t.DependsOn,
		Related:     t.Related,
		FilePath:    t.FilePath,
		Body:        t.BodyMD,
	}
}

// applyPatch applies non-nil fields from a PatchRequest onto a task.Task.
func applyPatch(t *task.Task, p PatchRequest) {
	if p.Description != nil {
		t.Description = *p.Description
	}
	if p.Lane != nil {
		t.Lane = *p.Lane
	}
	if p.Status != nil {
		t.Status = *p.Status
	}
	if p.Tags != nil {
		t.Tags = *p.Tags
	}
	if p.AssignedTo != nil {
		t.AssignedTo = *p.AssignedTo
	}
	if p.Priority != nil {
		t.Priority = *p.Priority
	}
	if p.Estimate != nil {
		t.Estimate = *p.Estimate
	}
	if p.DueDate != nil {
		t.DueDate = *p.DueDate
	}
	if p.UpdatedAt != nil {
		t.UpdatedAt = *p.UpdatedAt
	}
	if p.Parent != nil {
		t.Parent = *p.Parent
	}
	if p.DependsOn != nil {
		t.DependsOn = *p.DependsOn
	}
	if p.Related != nil {
		t.Related = *p.Related
	}
	if p.Body != nil {
		t.BodyMD = *p.Body
	}
}
