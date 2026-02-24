package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCreateCmd_NoBuild(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db") // DB does not exist yet

	_, _, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "my-task",
		"--lane", "backlog",
	})
	if err == nil {
		t.Fatal("expected error when database does not exist, got nil")
	}
}

func TestCreateCmd_WithFlags(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	stdout, stderr, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "new-task",
		"--lane", "backlog",
		"--description", "A brand new task",
		"--tags", "alpha, beta",
		"--priority", "high",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, `Created task "new-task"`) {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	taskFile := filepath.Join(dir, "new-task.md")
	data, err := os.ReadFile(taskFile)
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}

	content := string(data)
	for _, want := range []string{"name: new-task", "lane: backlog", "description: A brand new task", "priority: high"} {
		if !strings.Contains(content, want) {
			t.Errorf("task file missing %q:\n%s", want, content)
		}
	}
}

func TestCreateCmd_CreatedByDefault(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	_, stderr, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "my-task",
		"--lane", "backlog",
		"--description", "A task",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	data, err := os.ReadFile(filepath.Join(dir, "my-task.md"))
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}
	if !strings.Contains(string(data), "created-by:") {
		t.Errorf("expected created-by field in file:\n%s", string(data))
	}
}

func TestCreateCmd_LaneSelection(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	// stdin: empty description (Enter), then select lane 2 (todo)
	stdin := strings.NewReader("\n2\n")

	stdout, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "prompted-task",
		// no --lane or --description; will prompt for both
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created task "prompted-task"`) {
		t.Errorf("expected success message:\n%s", stdout)
	}

	data, err := os.ReadFile(filepath.Join(dir, "prompted-task.md"))
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}
	if !strings.Contains(string(data), "lane: todo") {
		t.Errorf("expected lane: todo in file:\n%s", string(data))
	}
}

func TestCreateCmd_DuplicateName(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	existing := "---\nname: existing\nlane: backlog\n---\n"
	os.WriteFile(filepath.Join(dir, "existing.md"), []byte(existing), 0644)
	initDB(t, dir, dbPath)

	_, _, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "existing",
		"--lane", "backlog",
		"--description", "dup",
	})
	if err == nil {
		t.Fatal("expected error for duplicate task name, got nil")
	}
}

func TestCreateCmd_InvalidLane(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	_, _, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "my-task",
		"--lane", "not-a-real-lane",
		"--description", "A task",
	})
	if err == nil {
		t.Fatal("expected error for invalid lane, got nil")
	}
}

func TestCreateCmd_MissingName(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	initDB(t, dir, dbPath)

	// no --name; stdin will be EOF which causes an error on the name prompt
	_, _, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--lane", "backlog",
	})
	if err == nil {
		t.Fatal("expected error when name is not provided and stdin is empty, got nil")
	}
}
