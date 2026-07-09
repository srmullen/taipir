package task

import (
	"os"
	"path/filepath"
	"strings"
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

func TestContainsValue(t *testing.T) {
	tests := []struct {
		csv    string
		target string
		want   bool
	}{
		{"enhancement, planning", "planning", true},
		{"enhancement, planning", "Planning", true}, // case-insensitive
		{"enhancement, planning", "ENHANCEMENT", true},
		{"enhancement, planning", "bug", false},
		{"", "anything", false},
		{"solo", "solo", true},
		{"a, b, c", "", false}, // empty target
		{"a, b, c", "b", true},
		{"a, b, c", "d", false},
	}
	for _, tt := range tests {
		got := ContainsValue(tt.csv, tt.target)
		if got != tt.want {
			t.Errorf("ContainsValue(%q, %q) = %v, want %v", tt.csv, tt.target, got, tt.want)
		}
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

func TestFormat_MinimalTask(t *testing.T) {
	task := Task{Name: "my-task", Lane: "backlog"}
	out := Format(task)

	if !strings.Contains(out, "name: my-task") {
		t.Errorf("missing name field, got:\n%s", out)
	}
	if !strings.Contains(out, "lane: backlog") {
		t.Errorf("missing lane field, got:\n%s", out)
	}
	// Empty optional fields should be omitted
	if strings.Contains(out, "description:") {
		t.Errorf("empty description should be omitted, got:\n%s", out)
	}
	if strings.Contains(out, "tags:") {
		t.Errorf("empty tags should be omitted, got:\n%s", out)
	}
}

func TestFormat_RoundTrip(t *testing.T) {
	original := Task{
		Name:        "my-task",
		Description: "A test task",
		Lane:        "backlog",
		Status:      "blocked",
		Tags:        "backend, database",
		CreatedAt:   "2026-02-20",
		CreatedBy:   "Test User",
		AssignedTo:  "agent-1",
		Priority:    "high",
		Estimate:    "3h",
		DueDate:     "2026-03-01",
		Parent:      "epic-01",
		DependsOn:   "task-00, task-02",
		Related:     "task-05",
		BodyMD:      "\n# Body\n\nSome details here.\n",
	}

	out := Format(original)
	parsed, err := Parse(out, "test.md")
	if err != nil {
		t.Fatalf("Parse(Format(...)) failed: %v\noutput:\n%s", err, out)
	}

	checks := []struct {
		field string
		got   string
		want  string
	}{
		{"Name", parsed.Name, original.Name},
		{"Description", parsed.Description, original.Description},
		{"Lane", parsed.Lane, original.Lane},
		{"Status", parsed.Status, original.Status},
		{"Tags", parsed.Tags, original.Tags},
		{"CreatedAt", parsed.CreatedAt, original.CreatedAt},
		{"CreatedBy", parsed.CreatedBy, original.CreatedBy},
		{"AssignedTo", parsed.AssignedTo, original.AssignedTo},
		{"Priority", parsed.Priority, original.Priority},
		{"Estimate", parsed.Estimate, original.Estimate},
		{"DueDate", parsed.DueDate, original.DueDate},
		{"Parent", parsed.Parent, original.Parent},
		{"DependsOn", parsed.DependsOn, original.DependsOn},
		{"Related", parsed.Related, original.Related},
	}

	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s: got %q, want %q", c.field, c.got, c.want)
		}
	}

	if !strings.Contains(parsed.BodyMD, "# Body") {
		t.Errorf("BodyMD not preserved, got: %q", parsed.BodyMD)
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

	tasks, err := ParseDir(dir, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}
	for _, tk := range tasks {
		if tk.Board != "" {
			t.Errorf("expected default board (empty string) for %s, got %q", tk.Name, tk.Board)
		}
	}
}

func TestParseDir_SkipsUnconfiguredSubdirectory(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "task-a.md"), []byte("---\nname: task-a\nlane: backlog\n---\n"), 0644)

	sub := filepath.Join(dir, "not-a-board")
	os.Mkdir(sub, 0755)
	os.WriteFile(filepath.Join(sub, "orphan.md"), []byte("---\nname: orphan\nlane: backlog\n---\n"), 0644)

	tasks, err := ParseDir(dir, nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task (subdirectory not a configured board should be skipped), got %d", len(tasks))
	}
}

func TestParseDir_BoardTagging(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "top.md"), []byte("---\nname: top\nlane: backlog\n---\n"), 0644)

	boardDir := filepath.Join(dir, "proja")
	os.Mkdir(boardDir, 0755)
	os.WriteFile(filepath.Join(boardDir, "proja-1.md"), []byte("---\nname: proja-1\nlane: triage\n---\n"), 0644)

	tasks, err := ParseDir(dir, map[string]string{"proja": boardDir})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 2 {
		t.Fatalf("expected 2 tasks, got %d", len(tasks))
	}

	byName := make(map[string]*Task)
	for _, tk := range tasks {
		byName[tk.Name] = tk
	}
	if byName["top"].Board != "" {
		t.Errorf("top-level task Board = %q, want empty (default board)", byName["top"].Board)
	}
	if byName["proja-1"].Board != "proja" {
		t.Errorf("board task Board = %q, want %q", byName["proja-1"].Board, "proja")
	}
}

func TestParseDir_BoardDirOutsideTasksDir(t *testing.T) {
	dir := t.TempDir()
	external := t.TempDir()
	os.WriteFile(filepath.Join(external, "ext-1.md"), []byte("---\nname: ext-1\nlane: triage\n---\n"), 0644)

	tasks, err := ParseDir(dir, map[string]string{"ext": external})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task from external board dir, got %d", len(tasks))
	}
	if tasks[0].Board != "ext" {
		t.Errorf("Board = %q, want %q", tasks[0].Board, "ext")
	}
}

func TestParseDir_MissingBoardDirIsTolerated(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "top.md"), []byte("---\nname: top\nlane: backlog\n---\n"), 0644)

	notYetCreated := filepath.Join(dir, "proja")

	tasks, err := ParseDir(dir, map[string]string{"proja": notYetCreated})
	if err != nil {
		t.Fatalf("unexpected error for a board directory that doesn't exist yet: %v", err)
	}
	if len(tasks) != 1 {
		t.Fatalf("expected 1 task (only the default board), got %d", len(tasks))
	}
}

func TestParseDir_MissingDefaultDirIsError(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist")

	_, err := ParseDir(missing, nil)
	if err == nil {
		t.Fatal("expected error when the default board (top-level) dir does not exist, got nil")
	}
}

func TestSuggestName_EmptyBoard(t *testing.T) {
	dir := t.TempDir()

	name, err := SuggestName(dir, "PROJA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "PROJA-1" {
		t.Errorf("name = %q, want %q", name, "PROJA-1")
	}
}

func TestSuggestName_ScansExisting(t *testing.T) {
	dir := t.TempDir()
	os.WriteFile(filepath.Join(dir, "a.md"), []byte("---\nname: PROJA-2\nlane: backlog\n---\n"), 0644)
	os.WriteFile(filepath.Join(dir, "b.md"), []byte("---\nname: PROJA-7\nlane: backlog\n---\n"), 0644)
	os.WriteFile(filepath.Join(dir, "c.md"), []byte("---\nname: PROJA-3\nlane: backlog\n---\n"), 0644)
	os.WriteFile(filepath.Join(dir, "unrelated.md"), []byte("---\nname: unrelated-task\nlane: backlog\n---\n"), 0644)

	name, err := SuggestName(dir, "PROJA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "PROJA-8" {
		t.Errorf("name = %q, want %q", name, "PROJA-8")
	}
}

func TestSuggestName_NonexistentDir(t *testing.T) {
	dir := filepath.Join(t.TempDir(), "does-not-exist-yet")

	name, err := SuggestName(dir, "PROJA")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if name != "PROJA-1" {
		t.Errorf("name = %q, want %q", name, "PROJA-1")
	}
}
