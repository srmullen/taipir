package server

import (
	"srmullen/taipir/pkg/boards"
	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"
)

// laneResponse is the JSON representation of a single lane within a board's
// lane list for GET /api/boards. Order is null for a lane whose Lane file
// sets none.
type laneResponse struct {
	Name      string `json:"name"`
	Order     *int   `json:"order"`
	Completed bool   `json:"completed"`
}

// boardResponse is the JSON representation of a single board for GET
// /api/boards. Lanes are in display order.
type boardResponse struct {
	Name        string         `json:"name"`
	Prefix      string         `json:"prefix"`
	Description string         `json:"description"`
	Lanes       []laneResponse `json:"lanes"`
}

// projectResponse is the JSON representation of project-wide metadata for
// GET /api/project.
type projectResponse struct {
	Title string `json:"title"`
}

// boardToResponse converts a board read from boards_dir into its JSON
// representation.
func boardToResponse(b boards.Board) boardResponse {
	lanes := make([]laneResponse, len(b.Lanes))
	for i, l := range b.Lanes {
		lanes[i] = laneResponse{Name: l.Name, Order: l.Order, Completed: l.Completed}
	}
	return boardResponse{Name: b.Name, Prefix: b.Prefix, Description: b.Description, Lanes: lanes}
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
// All fields are pointers so absent fields are distinguishable from empty
// strings; an explicit "" for board or lane clears it.
type PatchRequest struct {
	Description *string `json:"description"`
	Lane        *string `json:"lane"`
	Board       *string `json:"board"`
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
	if p.Board != nil {
		t.Board = *p.Board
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

// UserResponse is the JSON representation of a User sent to clients.
type UserResponse struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Description string `json:"description,omitempty"`
	CreatedAt   string `json:"created_at,omitempty"`
	CreatedBy   string `json:"created_by,omitempty"`
	Dir         string `json:"dir,omitempty"`
	Body        string `json:"body,omitempty"`
}

// CreateUserRequest is the body for POST /api/users.
type CreateUserRequest struct {
	Name        string `json:"name"`
	Kind        string `json:"kind"`
	Description string `json:"description"`
	CreatedAt   string `json:"created_at"`
	CreatedBy   string `json:"created_by"`
	Body        string `json:"body"`
}

// UpdateUserRequest is the body for PUT /api/users/{name} (full replacement).
type UpdateUserRequest = CreateUserRequest

// PatchUserRequest is the body for PATCH /api/users/{name}. All fields are
// pointers so absent fields are distinguishable from empty strings. name is
// deliberately excluded — renaming a user means moving its directory, a
// different kind of operation than a field update (docs/adr/0022-user-http-api-surface.md).
type PatchUserRequest struct {
	Description *string `json:"description"`
	Kind        *string `json:"kind"`
	Body        *string `json:"body"`
}

// userToResponse converts a user.User to its JSON representation.
func userToResponse(u *user.User) UserResponse {
	return UserResponse{
		Name:        u.Name,
		Kind:        u.Kind,
		Description: u.Description,
		CreatedAt:   u.CreatedAt,
		CreatedBy:   u.CreatedBy,
		Dir:         u.Dir,
		Body:        u.BodyMD,
	}
}

// applyUserPatch applies non-nil fields from a PatchUserRequest onto a user.User.
func applyUserPatch(u *user.User, p PatchUserRequest) {
	if p.Description != nil {
		u.Description = *p.Description
	}
	if p.Kind != nil {
		u.Kind = *p.Kind
	}
	if p.Body != nil {
		u.BodyMD = *p.Body
	}
}
