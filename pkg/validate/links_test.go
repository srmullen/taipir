package validate

import (
	"testing"

	"srmullen/taipir/pkg/task"
)

func TestLinks_ValidGraph(t *testing.T) {
	tasks := []*task.Task{
		{Name: "epic", Lane: "backlog"},
		{Name: "child-a", Lane: "todo", Parent: "epic", DependsOn: "epic"},
		{Name: "child-b", Lane: "todo", Parent: "epic", Related: "child-a"},
	}

	errs, warnings := Links(tasks)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
}

func TestLinks_MissingReferences(t *testing.T) {
	tasks := []*task.Task{
		{Name: "task-a", Lane: "backlog", Parent: "nonexistent", DependsOn: "also-missing", Related: "gone"},
	}

	errs, warnings := Links(tasks)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
	if len(warnings) != 3 {
		t.Errorf("expected 3 warnings, got %d: %v", len(warnings), warnings)
	}
}

func TestLinks_CircularDependency(t *testing.T) {
	tasks := []*task.Task{
		{Name: "a", Lane: "backlog", DependsOn: "b"},
		{Name: "b", Lane: "backlog", DependsOn: "a"},
	}

	errs, _ := Links(tasks)
	if len(errs) == 0 {
		t.Error("expected circular dependency error")
	}
}

func TestLinks_CircularParent(t *testing.T) {
	tasks := []*task.Task{
		{Name: "a", Lane: "backlog", Parent: "b"},
		{Name: "b", Lane: "backlog", Parent: "a"},
	}

	errs, _ := Links(tasks)
	if len(errs) == 0 {
		t.Error("expected circular parent error")
	}
}
