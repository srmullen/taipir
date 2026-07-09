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
	content := "---\nname: bad-task\n---\n" // missing lane
	if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{
		"sync", "--tasks-dir", dir, "--db-path", dbPath, taskFile,
	})
	if err == nil {
		t.Fatal("expected error for task missing lane, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected 'validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, `"lane" is required`) {
		t.Errorf("expected lane-required message in stderr:\n%s", stderr)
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
