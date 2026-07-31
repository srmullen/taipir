package task

import (
	"testing"
	"unsafe"
)

func names(tasks []*Task) []string {
	result := make([]string, len(tasks))
	for i, t := range tasks {
		result[i] = t.Name
	}
	return result
}

func assertNames(t *testing.T, got []*Task, want []string) {
	t.Helper()
	gotNames := names(got)
	if len(gotNames) != len(want) {
		t.Fatalf("got %v, want %v", gotNames, want)
	}
	for i := range want {
		if gotNames[i] != want[i] {
			t.Fatalf("got %v, want %v", gotNames, want)
		}
	}
}

func sampleTasks() []*Task {
	return []*Task{
		{Name: "a", Status: "open", AssignedTo: "alice", Tags: "backend, urgent", Priority: "high", Parent: "epic-1", Board: "proja"},
		{Name: "b", Status: "closed", AssignedTo: "bob", Tags: "frontend", Priority: "low", Parent: "epic-2", Board: "projb"},
		{Name: "c", Status: "open", AssignedTo: "alice", Tags: "backend", Priority: "low", Parent: "epic-1", Board: "proja"},
	}
}

func TestFilter_ZeroValueReturnsInputUnchanged(t *testing.T) {
	tasks := sampleTasks()
	var f Filter
	result := f.Apply(tasks)

	if unsafe.SliceData(result) != unsafe.SliceData(tasks) {
		t.Error("expected zero-value Filter to return the same underlying slice (no allocation)")
	}
	assertNames(t, result, []string{"a", "b", "c"})
}

func TestFilter_Status(t *testing.T) {
	f := Filter{Status: "open"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "c"})
}

func TestFilter_Status_NoMatch(t *testing.T) {
	f := Filter{Status: "cancelled"}
	assertNames(t, f.Apply(sampleTasks()), []string{})
}

func TestFilter_AssignedTo(t *testing.T) {
	f := Filter{AssignedTo: "bob"}
	assertNames(t, f.Apply(sampleTasks()), []string{"b"})
}

func TestFilter_Priority(t *testing.T) {
	f := Filter{Priority: "low"}
	assertNames(t, f.Apply(sampleTasks()), []string{"b", "c"})
}

func TestFilter_Parent(t *testing.T) {
	f := Filter{Parent: "epic-1"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "c"})
}

func TestFilter_Board(t *testing.T) {
	f := Filter{Board: "proja"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "c"})
}

func TestFilter_Tags(t *testing.T) {
	f := Filter{Tags: "backend"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "c"})
}

func TestFilter_Tags_CaseInsensitive(t *testing.T) {
	f := Filter{Tags: "BACKEND"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "c"})
}

func TestFilter_Tags_NoMatch(t *testing.T) {
	f := Filter{Tags: "nonexistent"}
	assertNames(t, f.Apply(sampleTasks()), []string{})
}

func TestFilter_Tags_MultiValueOrMatch(t *testing.T) {
	f := Filter{Tags: "urgent,frontend"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "b"})
}

func TestFilter_Tags_MultiValueOrMatch_CaseInsensitive(t *testing.T) {
	f := Filter{Tags: "URGENT, FRONTEND"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "b"})
}

func TestFilter_Tags_MultiValueOrMatch_NoneMatch(t *testing.T) {
	f := Filter{Tags: "nonexistent,alsomissing"}
	assertNames(t, f.Apply(sampleTasks()), []string{})
}

func TestFilter_MultiField(t *testing.T) {
	f := Filter{Status: "open", AssignedTo: "alice", Board: "proja"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a", "c"})
}

func TestFilter_MultiField_NarrowsToOne(t *testing.T) {
	f := Filter{Status: "open", Priority: "high"}
	assertNames(t, f.Apply(sampleTasks()), []string{"a"})
}

func TestFilter_MultiField_NoOverlap(t *testing.T) {
	f := Filter{Status: "open", AssignedTo: "bob"}
	assertNames(t, f.Apply(sampleTasks()), []string{})
}
