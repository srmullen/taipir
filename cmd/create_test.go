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
	dir, dbPath := createIsolatedTasksDir(t)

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
	dir, dbPath := createIsolatedTasksDir(t)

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
	dir, dbPath := createIsolatedTasksDir(t)

	// stdin: empty description (Enter), then the lane typed out: a task
	// with no board has no lane list to pick from.
	stdin := strings.NewReader("\ntodo\n")

	stdout, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "prompted-task",
		"--interactive",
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
	dir := writeIsolatedConfig(t)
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

func TestCreateCmd_UnknownLaneAccepted(t *testing.T) {
	dir, dbPath := createIsolatedTasksDir(t)

	_, stderr, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "my-task",
		"--lane", "not-a-real-lane",
		"--description", "A task",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stderr != "" {
		t.Errorf("expected no warning for an unknown lane, got:\n%s", stderr)
	}

	data, err := os.ReadFile(filepath.Join(dir, "my-task.md"))
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}
	if !strings.Contains(string(data), "lane: not-a-real-lane\n") {
		t.Errorf("expected the unknown lane to be recorded as given:\n%s", data)
	}
}

func TestCreateCmd_NoBoardRequiresName(t *testing.T) {
	dir, dbPath := createIsolatedTasksDir(t)

	// No --name and no --board: there is no prefix to suggest a name from.
	_, _, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--lane", "todo",
	})
	if err == nil {
		t.Fatal("expected an error when neither --name nor --board is given, got nil")
	}
	if !strings.Contains(err.Error(), "--name") {
		t.Errorf("expected the error to name --name, got: %v", err)
	}

	entries, _ := os.ReadDir(dir)
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), ".md") {
			t.Errorf("expected no task file to be created, found %s", e.Name())
		}
	}
}

func TestCreateCmd_NoBoardNoLane(t *testing.T) {
	dir, dbPath := createIsolatedTasksDir(t)

	// No --lane, --board, or --interactive: board and lane are left unset,
	// without touching stdin at all.
	stdout, stderr, err := executeCommand([]string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "floating",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created task "floating"`) {
		t.Errorf("expected success message:\n%s", stdout)
	}

	data, err := os.ReadFile(filepath.Join(dir, "floating.md"))
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}
	if strings.Contains(string(data), "lane:") || strings.Contains(string(data), "board:") {
		t.Errorf("expected no lane or board in file when neither flag is given:\n%s", string(data))
	}

	out, stderr, err := executeCommand([]string{"show", "floating", "--tasks-dir", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("show failed for a task with no board or lane: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(out, "Lane:        \n") {
		t.Errorf("expected an empty lane in show output:\n%s", out)
	}
}

func TestCreateCmd_InteractiveLaneCanBeSkipped(t *testing.T) {
	dir, dbPath := createIsolatedTasksDir(t)

	// stdin: blank description, blank lane.
	stdin := strings.NewReader("\n\n")

	_, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "laneless",
		"--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	data, err := os.ReadFile(filepath.Join(dir, "laneless.md"))
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}
	if strings.Contains(string(data), "lane:") {
		t.Errorf("expected no lane when the lane prompt is skipped:\n%s", data)
	}
}

func TestCreateCmd_InteractiveBlankNameUsesSuggestion(t *testing.T) {
	_, dbPath := createProject(t, projaBoard)

	// stdin: blank name (accept suggestion), blank description, select lane 1.
	stdin := strings.NewReader("\n\n1\n")

	stdout, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--db-path", dbPath,
		"--board", "proja",
		"--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	if !strings.Contains(stdout, `Name [PROJA-1]:`) {
		t.Errorf("expected suggested name shown in prompt:\n%s", stdout)
	}
	if !strings.Contains(stdout, `Created task "PROJA-1"`) {
		t.Errorf("expected suggested name PROJA-1 to be used in output:\n%s", stdout)
	}
}

func TestCreateCmd_InteractiveNameEOFErrors(t *testing.T) {
	_, dbPath := createProject(t, projaBoard)

	// Empty stdin: EOF at the name prompt should be a hard error, not
	// silently fall back to the suggested name.
	_, _, err := executeCommandWithStdin(strings.NewReader(""), []string{
		"create",
		"--db-path", dbPath,
		"--board", "proja",
		"--interactive",
	})
	if err == nil {
		t.Fatal("expected error when stdin is EOF at the name prompt, got nil")
	}
}

// With no board there is nothing to suggest: the interactive name prompt
// offers no default, takes what is typed, and refuses a blank answer.
func TestCreateCmd_InteractiveNoBoardNameIsRequired(t *testing.T) {
	dir, dbPath := createIsolatedTasksDir(t)

	// stdin: name, blank description, blank lane.
	stdout, stderr, err := executeCommandWithStdin(strings.NewReader("typed-name\n\n\n"), []string{
		"create", "--tasks-dir", dir, "--db-path", dbPath, "--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Name: ") || strings.Contains(stdout, "Name [") {
		t.Errorf("expected a name prompt with no suggestion:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(dir, "typed-name.md")); err != nil {
		t.Errorf("expected typed-name.md to be created: %v", err)
	}

	// stdin: blank name.
	_, _, err = executeCommandWithStdin(strings.NewReader("\n\n\n"), []string{
		"create", "--tasks-dir", dir, "--db-path", dbPath, "--interactive",
	})
	if err == nil {
		t.Fatal("expected an error for a blank name with no board, got nil")
	}
}

// createProject chdirs into a fresh temp project with tasks_dir "tasks" and
// the default boards_dir, "boards", holding boardFiles (see writeBoards).
func createProject(t *testing.T, boardFiles map[string]string) (dir, dbPath string) {
	t.Helper()
	dir = chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n"), 0644)
	writeBoards(t, filepath.Join(dir, "boards"), boardFiles)
	dbPath = filepath.Join(dir, "test.db")
	initDB(t, dir, dbPath)
	return dir, dbPath
}

// writeIsolatedConfig chdirs into a fresh temp dir that is its own project
// with no boards: a bare taipir.toml whose tasks_dir is the directory
// itself.
func writeIsolatedConfig(t *testing.T) (dir string) {
	t.Helper()
	dir = chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \".\"\n"), 0644)
	return dir
}

// createIsolatedTasksDir is writeIsolatedConfig plus an initialized index
// database at dir/test.db.
func createIsolatedTasksDir(t *testing.T) (dir, dbPath string) {
	t.Helper()
	dir = writeIsolatedConfig(t)
	dbPath = filepath.Join(dir, "test.db")
	initDB(t, dir, dbPath)
	return dir, dbPath
}

func TestCreateCmd_BoardSuggestsName(t *testing.T) {
	dir, dbPath := createProject(t, projaBoard)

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

	data, err := os.ReadFile(filepath.Join(dir, "tasks", "PROJA-1.md"))
	if err != nil {
		t.Fatalf("task file not created in tasks_dir: %v", err)
	}
	for _, want := range []string{"name: PROJA-1\n", "board: proja\n", "lane: triage\n"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("task file missing %q:\n%s", want, string(data))
		}
	}
	if _, err := os.Stat(filepath.Join(dir, "tasks", "proja")); !os.IsNotExist(err) {
		t.Errorf("expected no per-board directory to be created under tasks_dir (stat err: %v)", err)
	}

	// The next suggestion counts the board's existing tasks in tasks_dir.
	stdout, stderr, err = executeCommand([]string{"create", "--db-path", dbPath, "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created task "PROJA-2"`) {
		t.Errorf("expected suggested name PROJA-2 in output:\n%s", stdout)
	}

	stdout, stderr, err = executeCommand([]string{"show", "PROJA-1", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("show failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Board:       proja") {
		t.Errorf("expected the created task to be indexed on board proja:\n%s", stdout)
	}
}

// A board with no board.md suggests names from its directory name, and a
// board created after the project (and its index) is seen by the next
// command.
func TestCreateCmd_BoardWithoutBoardFileUsesDirectoryName(t *testing.T) {
	dir, dbPath := createProject(t, nil)
	writeBoards(t, filepath.Join(dir, "boards"), map[string]string{"ops/todo.md": ""})

	stdout, stderr, err := executeCommand([]string{"create", "--db-path", dbPath, "--board", "ops"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created task "ops-1"`) {
		t.Errorf("expected suggested name ops-1 in output:\n%s", stdout)
	}
}

func TestCreateCmd_BoardsDirFlag(t *testing.T) {
	dir, dbPath := createProject(t, nil)
	writeBoards(t, filepath.Join(dir, "elsewhere"), projaBoard)

	stdout, stderr, err := executeCommand([]string{"create", "--db-path", dbPath, "--boards-dir", "elsewhere", "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created task "PROJA-1"`) {
		t.Errorf("expected the prefix from the board in --boards-dir:\n%s", stdout)
	}
}

func TestCreateCmd_BoardNameOverride(t *testing.T) {
	dir, dbPath := createProject(t, projaBoard)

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

	if _, err := os.Stat(filepath.Join(dir, "tasks", "custom-name.md")); err != nil {
		t.Errorf("expected custom-name.md in tasks_dir: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tasks", "PROJA-1.md")); err == nil {
		t.Error("did not expect the suggested name to be used when --name is given")
	}
}

func TestCreateCmd_UnknownBoardAccepted(t *testing.T) {
	dir, dbPath := createProject(t, projaBoard)

	// Neither the board nor the lane matches anything in boards_dir.
	_, stderr, err := executeCommand([]string{
		"create",
		"--db-path", dbPath,
		"--board", "nope",
		"--name", "task-a",
		"--lane", "nowhere",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stderr != "" {
		t.Errorf("expected no warning for an unknown board, got:\n%s", stderr)
	}

	data, err := os.ReadFile(filepath.Join(dir, "tasks", "task-a.md"))
	if err != nil {
		t.Fatalf("task file not created in tasks_dir: %v", err)
	}
	for _, want := range []string{"board: nope\n", "lane: nowhere\n"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("task file missing %q:\n%s", want, data)
		}
	}
}

func TestCreateCmd_BoardWithoutLane(t *testing.T) {
	dir, dbPath := createProject(t, projaBoard)

	_, stderr, err := executeCommand([]string{
		"create",
		"--db-path", dbPath,
		"--board", "proja",
		"--name", "task-a",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	data, err := os.ReadFile(filepath.Join(dir, "tasks", "task-a.md"))
	if err != nil {
		t.Fatalf("task file not created in tasks_dir: %v", err)
	}
	if !strings.Contains(string(data), "board: proja\n") || strings.Contains(string(data), "lane:") {
		t.Errorf("expected board proja and no lane:\n%s", data)
	}
}

func TestCreateCmd_BoardPrompt(t *testing.T) {
	dir, dbPath := createProject(t, projaBoard)
	writeBoards(t, filepath.Join(dir, "boards"), map[string]string{"projb/triage.md": ""})

	// stdin: select board 1 (proja, alphabetically first), then accept the
	// suggested name (Enter), then empty description (Enter), then select
	// lane 1 (triage).
	stdin := strings.NewReader("1\n\n\n1\n")

	stdout, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--db-path", dbPath,
		"--interactive",
		// no --board, --lane, or --description; will prompt for all
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Board:") {
		t.Errorf("expected board prompt in stdout:\n%s", stdout)
	}
	if !strings.Contains(stdout, "  1. proja") || !strings.Contains(stdout, "  2. projb") {
		t.Errorf("expected numbered board list (proja, projb) in stdout:\n%s", stdout)
	}
	if !strings.Contains(stdout, `Created task "PROJA-1"`) {
		t.Errorf("expected suggested name PROJA-1 in output (name suggestion should fire for interactively-picked board):\n%s", stdout)
	}

	data, err := os.ReadFile(filepath.Join(dir, "tasks", "PROJA-1.md"))
	if err != nil {
		t.Fatalf("expected task file in tasks_dir: %v", err)
	}
	for _, want := range []string{"board: proja\n", "lane: triage\n"} {
		if !strings.Contains(string(data), want) {
			t.Errorf("task file missing %q:\n%s", want, data)
		}
	}
}

func TestCreateCmd_InteractiveBoardAndLaneCanBeSkipped(t *testing.T) {
	dir, dbPath := createProject(t, projaBoard)

	// stdin: blank board, blank description, blank lane.
	stdin := strings.NewReader("\n\n\n")

	_, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--db-path", dbPath,
		"--name", "floating",
		"--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	data, err := os.ReadFile(filepath.Join(dir, "tasks", "floating.md"))
	if err != nil {
		t.Fatalf("task file not created in tasks_dir: %v", err)
	}
	if strings.Contains(string(data), "board:") || strings.Contains(string(data), "lane:") {
		t.Errorf("expected no board or lane when both prompts are skipped:\n%s", data)
	}
}

func TestCreateCmd_BoardPromptSkippedWhenNoBoards(t *testing.T) {
	dir, dbPath := createIsolatedTasksDir(t)

	// stdin: empty description (Enter), then the lane typed out. No
	// board-selection input is provided; if a board prompt appeared, it
	// would consume the description's blank line and shift the rest.
	stdin := strings.NewReader("\ntodo\n")

	stdout, stderr, err := executeCommandWithStdin(stdin, []string{
		"create",
		"--tasks-dir", dir,
		"--db-path", dbPath,
		"--name", "no-board-project-task",
		"--interactive",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if strings.Contains(stdout, "Board:") {
		t.Errorf("did not expect a board prompt in a project with no boards:\n%s", stdout)
	}
	data, err := os.ReadFile(filepath.Join(dir, "no-board-project-task.md"))
	if err != nil {
		t.Fatalf("task file not created: %v", err)
	}
	if !strings.Contains(string(data), "lane: todo\n") || strings.Contains(string(data), "board:") {
		t.Errorf("expected lane todo and no board:\n%s", data)
	}
}
