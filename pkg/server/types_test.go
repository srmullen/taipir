package server

import (
	"testing"

	"srmullen/taipir/pkg/task"
)

func strPtr(s string) *string { return &s }

func TestApplyPatch_allFields(t *testing.T) {
	tk := &task.Task{
		Name:        "t1",
		Description: "orig-desc",
		Lane:        "backlog",
		Status:      "orig-status",
		Tags:        "orig-tags",
		AssignedTo:  "orig-assignee",
		Priority:    "orig-priority",
		Estimate:    "orig-estimate",
		DueDate:     "orig-due",
		UpdatedAt:   "orig-updated",
		Parent:      "orig-parent",
		DependsOn:   "orig-depends",
		Related:     "orig-related",
		BodyMD:      "orig-body",
	}

	patch := PatchRequest{
		Description: strPtr("new-desc"),
		Lane:        strPtr("todo"),
		Status:      strPtr("new-status"),
		Tags:        strPtr("new-tags"),
		AssignedTo:  strPtr("new-assignee"),
		Priority:    strPtr("new-priority"),
		Estimate:    strPtr("new-estimate"),
		DueDate:     strPtr("new-due"),
		UpdatedAt:   strPtr("new-updated"),
		Parent:      strPtr("new-parent"),
		DependsOn:   strPtr("new-depends"),
		Related:     strPtr("new-related"),
		Body:        strPtr("new-body"),
	}

	applyPatch(tk, patch)

	want := task.Task{
		Name:        "t1",
		Description: "new-desc",
		Lane:        "todo",
		Status:      "new-status",
		Tags:        "new-tags",
		AssignedTo:  "new-assignee",
		Priority:    "new-priority",
		Estimate:    "new-estimate",
		DueDate:     "new-due",
		UpdatedAt:   "new-updated",
		Parent:      "new-parent",
		DependsOn:   "new-depends",
		Related:     "new-related",
		BodyMD:      "new-body",
	}
	if *tk != want {
		t.Errorf("applyPatch result = %+v, want %+v", *tk, want)
	}
}

func TestApplyPatch_nilFieldsPreserveExisting(t *testing.T) {
	orig := task.Task{
		Name:        "t1",
		Description: "orig-desc",
		Lane:        "backlog",
		Status:      "orig-status",
		Tags:        "orig-tags",
		AssignedTo:  "orig-assignee",
		Priority:    "orig-priority",
		Estimate:    "orig-estimate",
		DueDate:     "orig-due",
		UpdatedAt:   "orig-updated",
		Parent:      "orig-parent",
		DependsOn:   "orig-depends",
		Related:     "orig-related",
		BodyMD:      "orig-body",
	}
	tk := orig

	applyPatch(&tk, PatchRequest{})

	if tk != orig {
		t.Errorf("applyPatch with empty patch changed task: got %+v, want %+v", tk, orig)
	}
}
