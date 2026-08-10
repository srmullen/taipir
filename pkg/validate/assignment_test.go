package validate

import (
	"testing"

	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"
)

func TestAssignedTo_MatchingName(t *testing.T) {
	tasks := []*task.Task{
		{Name: "task-a", Lane: "backlog", AssignedTo: "alice"},
	}
	users := []*user.User{
		{Name: "alice", Kind: user.KindHuman},
	}

	warnings := AssignedTo(tasks, users)
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
}

func TestAssignedTo_NonMatchingName(t *testing.T) {
	tasks := []*task.Task{
		{Name: "task-a", Lane: "backlog", AssignedTo: "nobody"},
	}
	users := []*user.User{
		{Name: "alice", Kind: user.KindHuman},
	}

	warnings := AssignedTo(tasks, users)
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
	want := `task-a: assigned-to "nobody" does not match any user`
	if warnings[0] != want {
		t.Errorf("expected warning %q, got %q", want, warnings[0])
	}
}

func TestAssignedTo_Empty(t *testing.T) {
	tasks := []*task.Task{
		{Name: "task-a", Lane: "backlog"},
	}
	users := []*user.User{
		{Name: "alice", Kind: user.KindHuman},
	}

	warnings := AssignedTo(tasks, users)
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
}

func TestAssignedTo_NoKnownUsers(t *testing.T) {
	tasks := []*task.Task{
		{Name: "task-a", Lane: "backlog", AssignedTo: "alice"},
	}

	warnings := AssignedTo(tasks, nil)
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
}
