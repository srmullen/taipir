package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSyncCmd_NoBuild(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db") // DB does not exist yet

	taskFile := filepath.Join(dir, "my-task.md")
	content := "---\nname: my-task\nlane: backlog\n---\n"
	if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, _, err := executeCommand([]string{
		"sync", "--tasks-dir", dir, "--db-path", dbPath, taskFile,
	})
	if err == nil {
		t.Fatal("expected error when database does not exist, got nil")
	}
}

func TestSyncCmd_FileNotFound(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	_, _, err := executeCommand([]string{
		"sync", "--tasks-dir", dir, "--db-path", dbPath, filepath.Join(dir, "ghost.md"),
	})
	if err == nil {
		t.Fatal("expected error for nonexistent file, got nil")
	}
	if !strings.Contains(err.Error(), "parsing file") {
		t.Errorf("expected 'parsing file' in error, got: %v", err)
	}
}

func TestSyncCmd_InvalidTask(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	taskFile := filepath.Join(dir, "bad-task.md")
	content := "---\nlane: backlog\n---\n" // missing name
	if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{
		"sync", "--tasks-dir", dir, "--db-path", dbPath, taskFile,
	})
	if err == nil {
		t.Fatal("expected error for task missing name, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected 'validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, `"name" is required`) {
		t.Errorf("expected name-required message in stderr:\n%s", stderr)
	}
}

func TestSyncCmd_ValidTask(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	taskFile := filepath.Join(dir, "my-task.md")
	content := "---\nname: my-task\nlane: backlog\n---\n"
	if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	stdout, stderr, err := executeCommand([]string{
		"sync", "--tasks-dir", dir, "--db-path", dbPath, taskFile,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Synced task "my-task"`) {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}
}

func TestSyncCmd_BoardAndLaneAreOptionalAndUnvalidated(t *testing.T) {
	dir := writeIsolatedConfig(t)
	dbPath := filepath.Join(dir, "test.db")
	initDB(t, dir, dbPath)

	for name, content := range boardLaneCombos {
		taskFile := filepath.Join(dir, name+".md")
		if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}

		_, stderr, err := executeCommand([]string{"sync", "--db-path", dbPath, taskFile})
		if err != nil {
			t.Fatalf("sync %s: %v\nstderr: %s", name, err, stderr)
		}
		if stderr != "" {
			t.Errorf("sync %s: expected no errors or warnings, got:\n%s", name, stderr)
		}
		assertShowsBoardLaneCombo(t, name, dbPath)
	}
}

// A task's board comes from its frontmatter, never from the directory its
// file sits in — even when that directory is a configured board's.
func TestSyncCmd_BoardIsNotDerivedFromPath(t *testing.T) {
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

	dbPath := filepath.Join(dir, "test.db")
	if _, stderr, err := executeCommand([]string{"build", "--db-path", dbPath}); err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	taskFile := filepath.Join(boardDir, "proja-1.md")
	if err := os.WriteFile(taskFile, []byte("---\nname: proja-1\nboard: projb\nlane: triage\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	if _, stderr, err := executeCommand([]string{"sync", "--db-path", dbPath, taskFile}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := executeCommand([]string{"show", "proja-1", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Board:       projb") {
		t.Errorf("expected synced task's board to come from frontmatter:\n%s", stdout)
	}
}
