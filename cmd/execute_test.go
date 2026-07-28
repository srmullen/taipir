package cmd

import (
	"os"
	"path/filepath"
	"strings"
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

// TestExecuteCmd_PositionalLanesWithHiddenLane is a regression test for
// board-hidden-lanes-config-columns: execute's positional lane conventions
// ("third lane is in-progress", "second lane is blocked") key off lane
// order, not visibility, so marking a lane hidden must not shift them.
func TestExecuteCmd_PositionalLanesWithHiddenLane(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db")

	configContent := `
lanes = [
    { name = "backlog", hidden = true },
    { name = "todo" },
    { name = "in-progress" },
    { name = "review" },
    { name = "done" },
    { name = "cancelled" },
]
`
	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}

	taskFile := filepath.Join(dir, "my-task.md")
	if err := os.WriteFile(taskFile, []byte("---\nname: my-task\nlane: todo\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{"build", "--root", dir, "--tasks-dir", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	// execute itself errors out (no local executor script is configured in
	// this test), but by that point it has already moved the task to the
	// third lane by positional convention — that move is what we're
	// asserting still happens correctly with a hidden lane present.
	executeCommand([]string{
		"execute", "my-task",
		"--root", dir, "--tasks-dir", dir, "--db-path", dbPath,
	})

	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("reading task file: %v", err)
	}
	if !strings.Contains(string(data), "lane: in-progress") {
		t.Errorf("task file = %s, want lane moved to in-progress (third lane) despite hidden backlog lane", data)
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
