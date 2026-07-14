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
	wantPath := filepath.Join(dir, "existing.md")
	wantMsg := "task file already exists: " + wantPath
	if err.Error() != wantMsg {
		t.Errorf("error = %q, want %q", err.Error(), wantMsg)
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

// createTaipirToml chdirs into a fresh temp dir and writes a taipir.toml
// declaring the given boards TOML fragment, with tasks_dir set to "tasks".
func createTaipirToml(t *testing.T, boardsTOML string) (dir, dbPath string) {
	t.Helper()
	dir = chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n"+boardsTOML), 0644)
	dbPath = filepath.Join(dir, "test.db")
	initDB(t, dir, dbPath)
	return dir, dbPath
}

func TestCreateCmd_BoardSuggestsName(t *testing.T) {
	dir, dbPath := createTaipirToml(t, `
[boards.proja]
lanes = ["triage", "done"]
prefix = "PROJA"
`)

	stdout, stderr, err := executeCommand([]string{
		"create",
		"--db-path", dbPath,
		"--board", "proja",
		"--lane", "triage",
		"--description", "first board task",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created task "PROJA-1"`) {
		t.Errorf("expected suggested name PROJA-1 in output:\n%s", stdout)
	}

	data, err := os.ReadFile(filepath.Join(dir, "tasks", "proja", "PROJA-1.md"))
	if err != nil {
		t.Fatalf("task file not created in board dir: %v", err)
	}
	if !strings.Contains(string(data), "name: PROJA-1") {
		t.Errorf("task file missing suggested name:\n%s", string(data))
	}
}

func TestCreateCmd_BoardNameOverride(t *testing.T) {
	dir, dbPath := createTaipirToml(t, `
[boards.proja]
lanes = ["triage", "done"]
prefix = "PROJA"
`)

	_, stderr, err := executeCommand([]string{
		"create",
		"--db-path", dbPath,
		"--board", "proja",
		"--name", "custom-name",
		"--lane", "triage",
		"--description", "override the suggestion",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	if _, err := os.Stat(filepath.Join(dir, "tasks", "proja", "custom-name.md")); err != nil {
		t.Errorf("expected custom-name.md in board dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tasks", "proja", "PROJA-1.md")); err == nil {
		t.Error("did not expect the suggested name to be used when --name is given")
	}
}

func TestCreateCmd_UnconfiguredBoard(t *testing.T) {
	_, dbPath := createTaipirToml(t, "")

	_, _, err := executeCommand([]string{
		"create",
		"--db-path", dbPath,
		"--board", "nope",
		"--name", "task-a",
		"--lane", "backlog",
	})
	if err == nil {
		t.Fatal("expected error for unconfigured board, got nil")
	}
}

func TestCreateCmd_BoardOwnLaneValidated(t *testing.T) {
	_, dbPath := createTaipirToml(t, `
[boards.proja]
lanes = ["triage", "done"]
`)

	// "backlog" is a top-level default-board lane, not one of proja's lanes.
	_, _, err := executeCommand([]string{
		"create",
		"--db-path", dbPath,
		"--board", "proja",
		"--name", "proja-1",
		"--lane", "backlog",
	})
	if err == nil {
		t.Fatal("expected error for a lane not in the board's own lane list, got nil")
	}
}
