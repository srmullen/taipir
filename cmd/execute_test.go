package cmd

import (
	"os"
	"path/filepath"
	"testing"
)

func TestExecuteCmd_NoDB(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db") // DB does not exist

	_, _, err := executeCommand([]string{
		"execute", "some-task",
		"--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error when database does not exist")
	}
}

func TestExecuteCmd_UnknownTask(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db")
	initDB(t, dir, dbPath)

	_, _, err := executeCommand([]string{
		"execute", "nonexistent-task",
		"--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error for unknown task")
	}
}

func TestExecuteCmd_BlockedByDependency(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db")

	// Create a blocker task in todo (not done)
	blockerFile := filepath.Join(dir, "blocker-task.md")
	if err := os.WriteFile(blockerFile, []byte("---\nname: blocker-task\nlane: todo\n---\n"), 0644); err != nil {
		t.Fatalf("writing blocker task: %v", err)
	}

	// Create the task that depends on it
	taskFile := filepath.Join(dir, "my-task.md")
	content := "---\nname: my-task\nlane: todo\ndepends-on: blocker-task\n---\n"
	if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	// Build the index
	_, stderr, err := executeCommand([]string{"build", "--tasks-dir", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	_, _, err = executeCommand([]string{
		"execute", "my-task",
		"--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error when task is blocked by unresolved dependency")
	}
}

func TestExecuteCmd_UnknownExecutorType(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db")

	// Create a task with an unknown executor type
	taskFile := filepath.Join(dir, "my-task.md")
	content := "---\nname: my-task\nlane: todo\nexecutor: kubernetes\n---\n"
	if err := os.WriteFile(taskFile, []byte(content), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{"build", "--tasks-dir", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	_, _, err = executeCommand([]string{
		"execute", "my-task",
		"--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error for unknown executor type")
	}
}
