package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestBuildCmd_TasksDirMissing(t *testing.T) {
	base := t.TempDir()
	missingDir := filepath.Join(base, "does-not-exist")
	dbPath := filepath.Join(base, "test.db")

	_, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", missingDir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error when tasks dir does not exist, got nil")
	}
	if !strings.Contains(err.Error(), "parsing tasks") {
		t.Errorf("expected 'parsing tasks' in error, got: %v\nstderr: %s", err, stderr)
	}
}

func TestBuildCmd_ValidationErrors(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	if err := os.WriteFile(filepath.Join(dir, "bad-task.md"), []byte("---\nlane: backlog\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error for task missing required name, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected 'validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, `"name" is required`) {
		t.Errorf("expected name-required message in stderr:\n%s", stderr)
	}
}

// boardLaneCombos is every set/unset combination of board and lane, using
// values that match no configured board or lane: taipir never validates
// either (ADR 0028).
var boardLaneCombos = map[string]string{
	"neither":    "---\nname: neither\n---\n",
	"lane-only":  "---\nname: lane-only\nlane: nowhere\n---\n",
	"board-only": "---\nname: board-only\nboard: ghost\n---\n",
	"both":       "---\nname: both\nboard: ghost\nlane: nowhere\n---\n",
}

// boardLaneComboShow is what 'taipir show' prints for each boardLaneCombos
// task.
var boardLaneComboShow = map[string][]string{
	"neither":    {"Lane:        \n"},
	"lane-only":  {"Lane:        nowhere\n"},
	"board-only": {"Board:       ghost\n", "Lane:        \n"},
	"both":       {"Board:       ghost\n", "Lane:        nowhere\n"},
}

func assertShowsBoardLaneCombo(t *testing.T, name, dbPath string) {
	t.Helper()
	out, stderr, err := executeCommand([]string{"show", name, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("show %s: %v\nstderr: %s", name, err, stderr)
	}
	for _, w := range boardLaneComboShow[name] {
		if !strings.Contains(out, w) {
			t.Errorf("show %s: missing %q in:\n%s", name, w, out)
		}
	}
	if (name == "neither" || name == "lane-only") && strings.Contains(out, "Board:") {
		t.Errorf("show %s: did not expect a Board line:\n%s", name, out)
	}
}

func TestBuildCmd_BoardAndLaneAreOptionalAndUnvalidated(t *testing.T) {
	dir := writeIsolatedConfig(t)
	dbPath := filepath.Join(dir, "test.db")
	for name, content := range boardLaneCombos {
		if err := os.WriteFile(filepath.Join(dir, name+".md"), []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}

	stdout, stderr, err := executeCommand([]string{"build", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stderr != "" {
		t.Errorf("expected no errors or warnings, got:\n%s", stderr)
	}
	if !strings.Contains(stdout, "Parsed 4 tasks") {
		t.Errorf("expected all four tasks to be indexed:\n%s", stdout)
	}

	for name := range boardLaneCombos {
		assertShowsBoardLaneCombo(t, name, dbPath)
	}
}

func TestBuildCmd_ScansTasksDirFlat(t *testing.T) {
	dir := chdirTemp(t)
	tasksDir := filepath.Join(dir, "tasks")
	if err := os.MkdirAll(filepath.Join(tasksDir, "proja"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	// proja is a configured board, but its directory is no longer where its
	// tasks live: a task names its board in frontmatter.
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n\n[boards.proja]\nlanes = [\"triage\"]\n"), 0644)
	os.WriteFile(filepath.Join(tasksDir, "top.md"), []byte("---\nname: top\nboard: proja\nlane: triage\n---\n"), 0644)
	os.WriteFile(filepath.Join(tasksDir, "proja", "nested.md"), []byte("---\nname: nested\nlane: triage\n---\n"), 0644)

	dbPath := filepath.Join(dir, "test.db")
	if _, stderr, err := executeCommand([]string{"build", "--db-path", dbPath}); err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := executeCommand([]string{"list", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("list failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "top") {
		t.Errorf("expected the flat task to be indexed:\n%s", stdout)
	}
	if strings.Contains(stdout, "nested") {
		t.Errorf("expected tasks in subdirectories of tasks_dir not to be scanned:\n%s", stdout)
	}

	stdout, _, err = executeCommand([]string{"show", "top", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("show failed: %v", err)
	}
	if !strings.Contains(stdout, "Board:       proja") {
		t.Errorf("expected board to come from frontmatter:\n%s", stdout)
	}
}

func TestBuildCmd_LinkValidationFailure(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	files := map[string]string{
		"task-a.md": "---\nname: task-a\nlane: backlog\ndepends-on: task-b\n---\n",
		"task-b.md": "---\nname: task-b\nlane: backlog\ndepends-on: task-a\n---\n",
	}
	for name, content := range files {
		if err := os.WriteFile(filepath.Join(dir, name), []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", name, err)
		}
	}

	_, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error for circular dependency, got nil")
	}
	if !strings.Contains(err.Error(), "link validation failed") {
		t.Errorf("expected 'link validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, "circular dependency") {
		t.Errorf("expected circular dependency message in stderr:\n%s", stderr)
	}
}

func TestBuildCmd_CheckFlag(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	if err := os.WriteFile(filepath.Join(dir, "task-a.md"), []byte("---\nname: task-a\nlane: backlog\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	stdout, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", dir, "--db-path", dbPath, "--check",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Validated 1 tasks from") {
		t.Errorf("expected validated message in stdout:\n%s", stdout)
	}
	if _, statErr := os.Stat(dbPath); !os.IsNotExist(statErr) {
		t.Error("expected --check to not create a database file")
	}
}

func TestBuildCmd_AssignedToWarning(t *testing.T) {
	dir, usersDir, dbPath := userIsolatedDir(t)

	if err := os.MkdirAll(filepath.Join(usersDir, "alice"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(usersDir, "alice", "user.md"), []byte("---\nname: alice\nkind: human\n---\n"), 0644)
	os.WriteFile(filepath.Join(dir, "unassigned-task.md"), []byte("---\nname: unassigned-task\nlane: backlog\nassigned-to: nobody\n---\n"), 0644)

	stdout, stderr, err := executeCommand([]string{
		"build", "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stderr, `warning: unassigned-task: assigned-to "nobody" does not match any user`) {
		t.Errorf("expected assigned-to warning in stderr:\n%s", stderr)
	}
	if !strings.Contains(stdout, "Built database at") {
		t.Errorf("expected build to still succeed:\n%s", stdout)
	}
}

func TestBuildCmd_AssignedToMatchNoWarning(t *testing.T) {
	dir, usersDir, dbPath := userIsolatedDir(t)

	if err := os.MkdirAll(filepath.Join(usersDir, "alice"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	os.WriteFile(filepath.Join(usersDir, "alice", "user.md"), []byte("---\nname: alice\nkind: human\n---\n"), 0644)
	os.WriteFile(filepath.Join(dir, "assigned-task.md"), []byte("---\nname: assigned-task\nlane: backlog\nassigned-to: alice\n---\n"), 0644)

	stdout, stderr, err := executeCommand([]string{
		"build", "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if strings.Contains(stderr, "assigned-to") {
		t.Errorf("expected no assigned-to warning, got:\n%s", stderr)
	}
	if !strings.Contains(stdout, "Built database at") {
		t.Errorf("expected build to still succeed:\n%s", stdout)
	}
}

func TestBuildCmd_DuplicateNameAcrossBoards(t *testing.T) {
	dir := writeIsolatedConfig(t)
	os.WriteFile(filepath.Join(dir, "dup-a.md"), []byte("---\nname: dup\nboard: proja\n---\n"), 0644)
	os.WriteFile(filepath.Join(dir, "dup-b.md"), []byte("---\nname: dup\nboard: projb\n---\n"), 0644)

	dbPath := filepath.Join(dir, "test.db")
	_, stderr, err := executeCommand([]string{"build", "--db-path", dbPath})
	if err == nil {
		t.Fatal("expected error for duplicate task name across boards, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected 'validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, "duplicate task name") {
		t.Errorf("expected duplicate task name message in stderr:\n%s", stderr)
	}
}
