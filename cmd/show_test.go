package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestShowCmd_NoBuild(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db") // DB does not exist yet

	_, _, err := executeCommand([]string{
		"show", "my-task", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error when database does not exist, got nil")
	}
}

func TestShowCmd_NotFound(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	_, _, err := executeCommand([]string{
		"show", "ghost", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error for nonexistent task, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' in error, got: %v", err)
	}
}

func TestShowCmd_PopulatedFields(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"full-task.md": "---\n" +
			"name: full-task\n" +
			"lane: backlog\n" +
			"status: blocked\n" +
			"description: a full task\n" +
			"tags: alpha, beta\n" +
			"priority: high\n" +
			"assigned-to: sean\n" +
			"created-at: 2026-01-01\n" +
			"created-by: sean\n" +
			"due-date: 2026-02-01\n" +
			"estimate: 3d\n" +
			"parent: epic\n" +
			"depends-on: other-task\n" +
			"related: sibling-task\n" +
			"---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"show", "full-task", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	for _, want := range []string{
		"Name:        full-task",
		"Lane:        backlog",
		"Status:      blocked",
		"Description: a full task",
		"Tags:        alpha, beta",
		"Priority:    high",
		"Assigned:    sean",
		"Created:     2026-01-01",
		"Created By:  sean",
		"Due:         2026-02-01",
		"Estimate:    3d",
		"Parent:      epic",
		"Depends On:  other-task",
		"Related:     sibling-task",
		"File:",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected %q in output:\n%s", want, stdout)
		}
	}
}

func TestShowCmd_SparseFields(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"sparse-task.md": "---\nname: sparse-task\nlane: todo\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"show", "sparse-task", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, "Name:        sparse-task") {
		t.Errorf("expected Name in output:\n%s", stdout)
	}
	if !strings.Contains(stdout, "Lane:        todo") {
		t.Errorf("expected Lane in output:\n%s", stdout)
	}
	if !strings.Contains(stdout, "File:") {
		t.Errorf("expected File in output:\n%s", stdout)
	}

	for _, notWant := range []string{
		"Status:", "Description:", "Tags:", "Priority:", "Assigned:",
		"Created:", "Created By:", "Due:", "Estimate:", "Parent:",
		"Depends On:", "Related:", "Board:",
	} {
		if strings.Contains(stdout, notWant) {
			t.Errorf("did not expect %q in sparse output:\n%s", notWant, stdout)
		}
	}
}

func TestShowCmd_BoardMismatch(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(filepath.Join(tasksDir, "proja"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`
tasks_dir = "tasks"

[boards.proja]
lanes = ["triage"]
`), 0644)
	os.WriteFile(filepath.Join(tasksDir, "default-a.md"), []byte("---\nname: default-a\nlane: backlog\n---\n"), 0644)

	dbPath := filepath.Join(dir, "test.db")
	if _, stderr, err := executeCommand([]string{"build", "--db-path", dbPath}); err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	_, _, err := executeCommand([]string{"show", "default-a", "--db-path", dbPath, "--board", "proja"})
	if err == nil {
		t.Fatal("expected error when task's board does not match --board, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected 'not found' in error, got: %v", err)
	}
}

func TestShowCmd_BoardShownWhenNonDefault(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(filepath.Join(tasksDir, "proja"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`
tasks_dir = "tasks"

[boards.proja]
lanes = ["triage"]
`), 0644)
	os.WriteFile(filepath.Join(tasksDir, "proja", "proja-1.md"), []byte("---\nname: proja-1\nlane: triage\n---\n"), 0644)

	dbPath := filepath.Join(dir, "test.db")
	if _, stderr, err := executeCommand([]string{"build", "--db-path", dbPath}); err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := executeCommand([]string{"show", "proja-1", "--db-path", dbPath, "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Board:       proja") {
		t.Errorf("expected Board line in output:\n%s", stdout)
	}
}
