package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeWorkflow(t *testing.T, boardDir, lane, content string) {
	t.Helper()
	dir := filepath.Join(boardDir, "workflows")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, lane+".md"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestLaneWorkflowCmd_DefaultBoard(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`tasks_dir = "tasks"`+"\n"), 0644)
	writeWorkflow(t, tasksDir, "todo", "# Todo\n\nPick up and start work.")

	stdout, stderr, err := executeCommand([]string{"lane", "workflow", "todo"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stdout != "# Todo\n\nPick up and start work." {
		t.Errorf("stdout = %q, want the workflow content", stdout)
	}
}

func TestLaneWorkflowCmd_NamedBoard(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	boardDir := filepath.Join(tasksDir, "proja")
	if err := os.MkdirAll(boardDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`
tasks_dir = "tasks"

[boards.proja]
lanes = ["triage"]
`), 0644)
	writeWorkflow(t, boardDir, "triage", "# Triage")
	// Default board's own "triage"-named workflow (if it existed) must not
	// leak into the named board's read — scoped per (board, lane).
	writeWorkflow(t, tasksDir, "triage", "# Wrong board's triage")

	stdout, stderr, err := executeCommand([]string{"lane", "workflow", "triage", "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stdout != "# Triage" {
		t.Errorf("stdout = %q, want the proja board's workflow content", stdout)
	}
}

func TestLaneWorkflowCmd_MissingWorkflow(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`tasks_dir = "tasks"`+"\n"), 0644)

	_, _, err := executeCommand([]string{"lane", "workflow", "todo"})
	if err == nil {
		t.Fatal("expected a non-zero exit (error) when no workflow file exists, got nil")
	}
	if !strings.Contains(err.Error(), "no workflow doc") {
		t.Errorf("expected a clear 'no workflow doc' error, got: %v", err)
	}
	if strings.Contains(err.Error(), "no such file or directory") {
		t.Errorf("expected a clear error, not a raw filesystem error: %v", err)
	}
}

func TestLaneWorkflowCmd_UnconfiguredLane(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`
tasks_dir = "tasks"
lanes = ["backlog", "todo", "done"]
`), 0644)
	// A workflow file for a lane name outside the configured set must not
	// be readable — "not configured" and "no workflow doc" are distinct
	// errors, matching GET /api/lanes/{name}/workflow's 400 vs 404 split.
	writeWorkflow(t, tasksDir, "ghost-lane", "# Ghost")

	_, _, err := executeCommand([]string{"lane", "workflow", "ghost-lane"})
	if err == nil {
		t.Fatal("expected an error for a lane not in the configured lane list, got nil")
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Errorf("expected 'not configured' in error, got: %v", err)
	}
}

func TestLaneWorkflowCmd_UnconfiguredBoard(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(tasksDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`tasks_dir = "tasks"`+"\n"), 0644)

	_, _, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "ghost"})
	if err == nil {
		t.Fatal("expected an error for an unconfigured board, got nil")
	}
	if !strings.Contains(err.Error(), "not configured") {
		t.Errorf("expected 'not configured' in error, got: %v", err)
	}
}
