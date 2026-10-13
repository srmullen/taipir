package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// seedTasks writes task .md files and builds the DB index.
func seedTasks(t *testing.T, dir, dbPath string, files map[string]string) {
	t.Helper()
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}
	_, stderr, err := executeCommand([]string{"build", "--tasks-dir", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}
}

func TestListCmd_NoBuild(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db") // DB does not exist yet

	_, _, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error when database does not exist, got nil")
	}
}

// Thin wiring tests: one per CLI flag, proving the flag value reaches
// task.Filter and Apply narrows the result. Per-field predicate semantics
// (case-insensitivity, no-match, multi-field combinations) are covered
// exhaustively in pkg/task/filter_test.go and not duplicated here.

func TestListCmd_LaneFilter(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"task-a.md": "---\nname: task-a\nlane: backlog\n---\n",
		"task-b.md": "---\nname: task-b\nlane: todo\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath, "--lane", "backlog",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "task-a") {
		t.Errorf("expected task-a in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "task-b") {
		t.Errorf("task-b (lane: todo) should not appear in output:\n%s", stdout)
	}
}

func TestListCmd_StatusFilter(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"task-a.md": "---\nname: task-a\nlane: backlog\nstatus: blocked\n---\n",
		"task-b.md": "---\nname: task-b\nlane: backlog\nstatus: ready\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath, "--status", "blocked",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "task-a") {
		t.Errorf("expected task-a in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "task-b") {
		t.Errorf("task-b (status: ready) should not appear in output:\n%s", stdout)
	}
}

func TestListCmd_AssignedFilter(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"task-a.md": "---\nname: task-a\nlane: backlog\nassigned-to: agent-1\n---\n",
		"task-b.md": "---\nname: task-b\nlane: backlog\nassigned-to: agent-2\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath, "--assigned", "agent-1",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "task-a") {
		t.Errorf("expected task-a in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "task-b") {
		t.Errorf("task-b (assigned-to: agent-2) should not appear in output:\n%s", stdout)
	}
}

func TestListCmd_TagsFilter(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"task-a.md": "---\nname: task-a\nlane: backlog\ntags: enhancement, planning\n---\n",
		"task-b.md": "---\nname: task-b\nlane: backlog\ntags: bug\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath, "--tags", "planning",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "task-a") {
		t.Errorf("expected task-a in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "task-b") {
		t.Errorf("task-b (tags: bug) should not appear in output:\n%s", stdout)
	}
}

func TestListCmd_PriorityFilter(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"task-high.md": "---\nname: task-high\nlane: backlog\npriority: high\n---\n",
		"task-low.md":  "---\nname: task-low\nlane: backlog\npriority: low\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath, "--priority", "high",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "task-high") {
		t.Errorf("expected task-high in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "task-low") {
		t.Errorf("task-low should not appear:\n%s", stdout)
	}
}

func TestListCmd_ParentFilter(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	seedTasks(t, dir, dbPath, map[string]string{
		"epic.md":    "---\nname: epic\nlane: backlog\n---\n",
		"child-a.md": "---\nname: child-a\nlane: todo\nparent: epic\n---\n",
		"other.md":   "---\nname: other\nlane: todo\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath, "--parent", "epic",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "child-a") {
		t.Errorf("expected child-a in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "other") {
		t.Errorf("other should not appear:\n%s", stdout)
	}
}

// TestListCmd_LaneAndBoardPrecedence proves the documented precedence: when
// both --lane and --board are given, lane wins the DB-level pushdown
// (QueryByLane) and board is still enforced via the residual Filter.Apply
// pass rather than being dropped.
func TestListCmd_LaneAndBoardPrecedence(t *testing.T) {
	_, dbPath := seedBoardTasks(t, map[string]string{
		"boardless.md": "---\nname: boardless\nlane: triage\n---\n",
		"proja-1.md":   "---\nname: proja-1\nboard: proja\nlane: triage\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{
		"list", "--db-path", dbPath, "--lane", "triage", "--board", "proja",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "proja-1") {
		t.Errorf("expected proja-1 (lane triage, board proja):\n%s", stdout)
	}
	if strings.Contains(stdout, "boardless") {
		t.Errorf("boardless is on no board, should not appear:\n%s", stdout)
	}
}

func TestListCmd_FlagsInHelp(t *testing.T) {
	stdout, _, err := executeCommand([]string{"list", "--help"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, flag := range []string{"--tags", "--priority", "--parent", "--board"} {
		if !strings.Contains(stdout, flag) {
			t.Errorf("expected %q in list --help output:\n%s", flag, stdout)
		}
	}
}

// seedBoardTasks chdirs into a fresh temp project whose boards_dir holds
// projaBoard, writes the given task files (relative to tasks_dir), and
// builds the index. Returns the temp dir and db path.
func seedBoardTasks(t *testing.T, files map[string]string) (dir, dbPath string) {
	t.Helper()
	dir = chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")

	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n"), 0644)
	writeBoards(t, filepath.Join(dir, "boards"), projaBoard)

	for rel, content := range files {
		path := filepath.Join(tasksDir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", rel, err)
		}
	}

	dbPath = filepath.Join(dir, "test.db")
	if _, stderr, err := executeCommand([]string{"build", "--db-path", dbPath}); err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}
	return dir, dbPath
}

func TestListCmd_BoardFilter(t *testing.T) {
	_, dbPath := seedBoardTasks(t, map[string]string{
		"boardless.md": "---\nname: boardless\nlane: backlog\n---\n",
		"proja-1.md":   "---\nname: proja-1\nboard: proja\nlane: triage\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{"list", "--db-path", dbPath, "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "proja-1") {
		t.Errorf("expected proja-1 in output:\n%s", stdout)
	}
	if strings.Contains(stdout, "boardless") {
		t.Errorf("boardless should not appear when filtered to board proja:\n%s", stdout)
	}
}

func TestListCmd_NoBoardFilterCombinesAllBoards(t *testing.T) {
	_, dbPath := seedBoardTasks(t, map[string]string{
		"boardless.md": "---\nname: boardless\nlane: backlog\n---\n",
		"proja-1.md":   "---\nname: proja-1\nboard: proja\nlane: triage\n---\n",
	})

	stdout, stderr, err := executeCommand([]string{"list", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "boardless") {
		t.Errorf("expected boardless in combined output:\n%s", stdout)
	}
	if !strings.Contains(stdout, "proja-1") {
		t.Errorf("expected proja-1 in combined output:\n%s", stdout)
	}
	if !strings.Contains(stdout, "BOARD") {
		t.Errorf("expected BOARD column header in output:\n%s", stdout)
	}
	if !strings.Contains(stdout, "proja") {
		t.Errorf("expected proja board name in output:\n%s", stdout)
	}
}

// listedNames runs `taipir list` with the given extra args and returns the
// task names it printed, in output order.
func listedNames(t *testing.T, dbPath string, args ...string) []string {
	t.Helper()
	stdout, stderr, err := executeCommand(append([]string{"list", "--db-path", dbPath}, args...))
	if err != nil {
		t.Fatalf("list %v: %v\nstderr: %s", args, err, stderr)
	}
	names := []string{}
	lines := strings.Split(strings.TrimSpace(stdout), "\n")
	for _, line := range lines[1:] { // skip the header row
		if fields := strings.Fields(line); len(fields) > 0 {
			names = append(names, fields[0])
		}
	}
	return names
}

func TestListCmd_Unassigned(t *testing.T) {
	_, dbPath := seedBoardTasks(t, map[string]string{
		"placed.md":        "---\nname: placed\nboard: proja\nlane: triage\n---\n",
		"bare.md":          "---\nname: bare\n---\n",
		"no-board.md":      "---\nname: no-board\nlane: triage\n---\n",
		"no-lane.md":       "---\nname: no-lane\nboard: proja\n---\n",
		"unknown-board.md": "---\nname: unknown-board\nboard: ghost\nlane: triage\n---\n",
		"unknown-lane.md":  "---\nname: unknown-lane\nboard: proja\nlane: nowhere\n---\n",
	})

	got := listedNames(t, dbPath, "--unassigned")
	want := []string{"bare", "no-board", "no-lane", "unknown-board", "unknown-lane"}
	if strings.Join(got, ",") != strings.Join(want, ",") {
		t.Errorf("list --unassigned = %v, want %v", got, want)
	}
}

func TestListCmd_UnassignedCombinesWithBoardAndLane(t *testing.T) {
	_, dbPath := seedBoardTasks(t, map[string]string{
		"placed.md":        "---\nname: placed\nboard: proja\nlane: triage\n---\n",
		"no-board.md":      "---\nname: no-board\nlane: nowhere\n---\n",
		"no-lane.md":       "---\nname: no-lane\nboard: proja\n---\n",
		"unknown-board.md": "---\nname: unknown-board\nboard: ghost\nlane: nowhere\n---\n",
		"unknown-lane.md":  "---\nname: unknown-lane\nboard: proja\nlane: nowhere\n---\n",
	})

	got := listedNames(t, dbPath, "--unassigned", "--board", "proja")
	if want := "no-lane,unknown-lane"; strings.Join(got, ",") != want {
		t.Errorf("list --unassigned --board proja = %v, want %s", got, want)
	}

	got = listedNames(t, dbPath, "--unassigned", "--board", "proja", "--lane", "nowhere")
	if want := "unknown-lane"; strings.Join(got, ",") != want {
		t.Errorf("list --unassigned --board proja --lane nowhere = %v, want %s", got, want)
	}
}

// Deleting a Lane file orphans its tasks and restoring it places them
// again, with no rebuild and no change to the task file in between.
func TestListCmd_UnassignedFollowsLaneFile(t *testing.T) {
	dir, dbPath := seedBoardTasks(t, map[string]string{
		"placed.md": "---\nname: placed\nboard: proja\nlane: triage\n---\n",
	})
	taskPath := filepath.Join(dir, "tasks", "placed.md")
	lanePath := filepath.Join(dir, "boards", "proja", "triage.md")
	before, err := os.ReadFile(taskPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	laneFile, err := os.ReadFile(lanePath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}

	if got := listedNames(t, dbPath, "--unassigned"); len(got) != 0 {
		t.Fatalf("list --unassigned with the lane present = %v, want none", got)
	}

	if err := os.Remove(lanePath); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := listedNames(t, dbPath, "--unassigned"); strings.Join(got, ",") != "placed" {
		t.Errorf("list --unassigned after deleting the Lane file = %v, want [placed]", got)
	}

	if err := os.WriteFile(lanePath, laneFile, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if got := listedNames(t, dbPath, "--unassigned"); len(got) != 0 {
		t.Errorf("list --unassigned after restoring the Lane file = %v, want none", got)
	}

	after, err := os.ReadFile(taskPath)
	if err != nil {
		t.Fatalf("ReadFile: %v", err)
	}
	if string(after) != string(before) {
		t.Errorf("task file changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
}
