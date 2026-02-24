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
