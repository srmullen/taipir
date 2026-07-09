package validate

import (
	"strings"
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

func TestLinks_CrossBoardReferencesResolve(t *testing.T) {
	tasks := []*task.Task{
		{Name: "epic", Lane: "backlog", Board: ""},
		{Name: "proja-1", Lane: "triage", Board: "proja", Parent: "epic", DependsOn: "epic", Related: "epic"},
	}

	errs, warnings := Links(tasks)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings for a valid cross-board reference, got %v", warnings)
	}
}

func TestDuplicateNames_None(t *testing.T) {
	tasks := []*task.Task{
		{Name: "task-a", Lane: "backlog", FilePath: "a.md"},
		{Name: "task-b", Lane: "backlog", FilePath: "b.md"},
	}

	errs := DuplicateNames(tasks)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
}

func TestDuplicateNames_AcrossBoards(t *testing.T) {
	tasks := []*task.Task{
		{Name: "shared-name", Lane: "backlog", Board: "", FilePath: "tasks/shared-name.md"},
		{Name: "shared-name", Lane: "triage", Board: "proja", FilePath: "tasks/proja/shared-name.md"},
	}

	errs := DuplicateNames(tasks)
	if len(errs) != 1 {
		t.Fatalf("expected 1 duplicate-name error, got %d: %v", len(errs), errs)
	}
	msg := errs[0].Error()
	for _, want := range []string{"shared-name", "tasks/shared-name.md", "tasks/proja/shared-name.md"} {
		if !strings.Contains(msg, want) {
			t.Errorf("expected error to mention %q, got: %s", want, msg)
		}
	}
}

func TestDuplicateNames_ThreeWay(t *testing.T) {
	tasks := []*task.Task{
		{Name: "dup", Lane: "backlog", FilePath: "a.md"},
		{Name: "dup", Lane: "backlog", FilePath: "b.md"},
		{Name: "dup", Lane: "backlog", FilePath: "c.md"},
	}

	errs := DuplicateNames(tasks)
	if len(errs) != 2 {
		t.Errorf("expected 2 duplicate-name errors (one per extra occurrence), got %d: %v", len(errs), errs)
	}
}
