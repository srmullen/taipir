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

// Stop-gap coverage until fs-boards-execute-completed-lanes: execute's
// positional lane convention ("third lane is in-progress") now reads the
// lanes of the task's own board, in lane order.
func TestExecuteCmd_MovesToThirdLaneOfTaskBoard(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db")
	tasksDir := filepath.Join(dir, "tasks")

	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), nil, 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}
	writeBoards(t, filepath.Join(dir, "boards"), map[string]string{
		"main/backlog.md":     "---\norder: 1\n---\n",
		"main/todo.md":        "---\norder: 2\n---\n",
		"main/in-progress.md": "---\norder: 3\n---\n",
		"main/done.md":        "---\norder: 4\n---\n",
		"main/cancelled.md":   "---\norder: 5\n---\n",
	})

	taskFile := filepath.Join(tasksDir, "my-task.md")
	writeBoards(t, tasksDir, map[string]string{"my-task.md": "---\nname: my-task\nboard: main\nlane: todo\n---\n"})

	_, stderr, err := executeCommand([]string{"build", "--root", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	// execute itself errors out (no local executor script is configured in
	// this test), but by that point it has already moved the task to the
	// third lane by positional convention.
	executeCommand([]string{"execute", "my-task", "--root", dir, "--db-path", dbPath})

	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("reading task file: %v", err)
	}
	if !strings.Contains(string(data), "lane: in-progress") {
		t.Errorf("task file = %s, want lane moved to in-progress (its board's third lane)", data)
	}
}

// A task with no board has no lanes to move through: execute leaves its
// lane alone instead of guessing.
func TestExecuteCmd_BoardlessTaskKeepsItsLane(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "index.db")

	taskFile := filepath.Join(dir, "my-task.md")
	if err := os.WriteFile(taskFile, []byte("---\nname: my-task\nlane: todo\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}
	initDB(t, dir, dbPath)

	executeCommand([]string{"execute", "my-task", "--tasks-dir", dir, "--db-path", dbPath})

	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("reading task file: %v", err)
	}
	if !strings.Contains(string(data), "lane: todo") {
		t.Errorf("task file = %s, want lane left as todo", data)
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
