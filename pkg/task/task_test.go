package task

import (
	"os"
	"path/filepath"
	"testing"
)

func TestParse_ValidTask(t *testing.T) {
	content := `---
name: task-01
lane: backlog
description: A test task
status: blocked
tags: backend, database
created-at: "2026-02-16"
created-by: Sean Mullen
assigned-to: agent-1
priority: high
parent: epic-01
depends-on: task-00, task-02
related: task-05
due-date: "2026-03-01"
estimate: 3h
---

# Task Body

Some details here.
`
	task, err := Parse(content, "test.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if task.Name != "task-01" {
		t.Errorf("Name = %q, want %q", task.Name, "task-01")
	}
	if task.Lane != "backlog" {
		t.Errorf("Lane = %q, want %q", task.Lane, "backlog")
	}
	if task.Description != "A test task" {
		t.Errorf("Description = %q, want %q", task.Description, "A test task")
	}
	if task.Status != "blocked" {
		t.Errorf("Status = %q, want %q", task.Status, "blocked")
	}
	if task.Priority != "high" {
		t.Errorf("Priority = %q, want %q", task.Priority, "high")
	}
	if task.Parent != "epic-01" {
		t.Errorf("Parent = %q, want %q", task.Parent, "epic-01")
	}
	if task.Estimate != "3h" {
		t.Errorf("Estimate = %q, want %q", task.Estimate, "3h")
	}
	if task.FilePath != "test.md" {
		t.Errorf("FilePath = %q, want %q", task.FilePath, "test.md")
	}

	tags := task.TagList()
	if len(tags) != 2 || tags[0] != "backend" || tags[1] != "database" {
		t.Errorf("TagList() = %v, want [backend database]", tags)
	}

	deps := task.DependsOnList()
	if len(deps) != 2 || deps[0] != "task-00" || deps[1] != "task-02" {
		t.Errorf("DependsOnList() = %v, want [task-00 task-02]", deps)
	}

	related := task.RelatedList()
	if len(related) != 1 || related[0] != "task-05" {
		t.Errorf("RelatedList() = %v, want [task-05]", related)
	}

	if task.BodyMD == "" {
		t.Error("BodyMD should not be empty")
	}
}

func TestParse_MissingName(t *testing.T) {
	content := `---
lane: backlog
---
`
	task, err := Parse(content, "test.md")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	errs := task.Validate()
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(errs), errs)
	}
	if errs[0].Error() != `"name" is required` {
		t.Errorf("unexpected error: %v", errs[0])
	}
}

func TestParse_MissingLane(t *testing.T) {
	content := `---
name: task-01
---
`
	task, err := Parse(content, "test.md")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	errs := task.Validate()
	if len(errs) != 1 {
		t.Fatalf("expected 1 error, got %d: %v", len(errs), errs)
	}
	if errs[0].Error() != `"lane" is required` {
		t.Errorf("unexpected error: %v", errs[0])
	}
}

func TestParse_MissingBothRequired(t *testing.T) {
	content := `---
description: just a desc
---
`
	task, err := Parse(content, "test.md")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	errs := task.Validate()
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d: %v", len(errs), errs)
	}
}

func TestParse_BadYAML(t *testing.T) {
	content := `---
name: [invalid yaml
---
`
	_, err := Parse(content, "test.md")
	if err == nil {
		t.Fatal("expected error for bad YAML")
	}
}

func TestParse_NoFrontmatter(t *testing.T) {
	content := `# Just a markdown file`
	_, err := Parse(content, "test.md")
	if err == nil {
		t.Fatal("expected error for missing frontmatter")
	}
}

func TestValidateWithLanes(t *testing.T) {
	task := &Task{Name: "task-01", Lane: "doing"}
	lanes := []string{"backlog", "todo", "in-progress", "done"}

	errs, warnings := task.ValidateWithLanes(lanes)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
	if len(warnings) != 1 {
		t.Fatalf("expected 1 warning, got %d: %v", len(warnings), warnings)
	}
}

func TestValidateWithLanes_ValidLane(t *testing.T) {
	task := &Task{Name: "task-01", Lane: "backlog"}
	lanes := []string{"backlog", "todo", "done"}

	errs, warnings := task.ValidateWithLanes(lanes)
	if len(errs) != 0 {
		t.Errorf("expected no errors, got %v", errs)
	}
	if len(warnings) != 0 {
		t.Errorf("expected no warnings, got %v", warnings)
	}
}

func TestSplitCSV(t *testing.T) {
	tests := []struct {
		input string
		want  int
	}{
		{"", 0},
		{"  ", 0},
		{"a", 1},
		{"a, b, c", 3},
		{"a,,b", 2},
	}
	for _, tt := range tests {
		got := splitCSV(tt.input)
		if len(got) != tt.want {
			t.Errorf("splitCSV(%q) = %v (len %d), want len %d", tt.input, got, len(got), tt.want)
		}
	}
}

func TestParseDir(t *testing.T) {
	dir := t.TempDir()

	// Write two valid task files
	task1 := `---
name: task-a
lane: backlog
---
Body A
`
	task2 := `---
name: task-b
lane: done
---
Body B
`
	notMD := `this is not a markdown task`

	os.WriteFile(filepath.Join(dir, "task-a.md"), []byte(task1), 0644)
	os.WriteFile(filepath.Join(dir, "task-b.md"), []byte(task2), 0644)
	os.WriteFile(filepath.Join(dir, "readme.txt"), []byte(notMD), 0644)

	tasks, err := ParseDir(dir)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
}
