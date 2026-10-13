package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestInitCmd_BoardFlag: --board names the scaffolded board, and the Lane
// workflow and seed task follow it (and an overridden boards_dir).
func TestInitCmd_BoardFlag(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init", "--board", "eng", "--boards-dir", "my-boards"}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	if _, err := os.Stat(filepath.Join(dir, "my-boards", "eng", "todo.md")); err != nil {
		t.Fatalf("expected a todo Lane file on board eng: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "my-boards", "main")); err == nil {
		t.Error("expected no main board when --board names another")
	}

	workflow, stderr, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "eng"})
	if err != nil {
		t.Fatalf("lane workflow failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(workflow, "my-boards/eng/") {
		t.Errorf("expected the Lane workflow to name the board's own directory:\n%s", workflow)
	}

	list, stderr, err := executeCommand([]string{"list", "--board", "eng", "--lane", "todo"})
	if err != nil {
		t.Fatalf("list failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(list, "eng-1") {
		t.Errorf("expected seed task eng-1 on board eng:\n%s", list)
	}
}

// TestInitCmd_InvalidBoard: a board is a single directory inside
// boards_dir, so a name that would escape it is refused before anything is
// written.
func TestInitCmd_InvalidBoard(t *testing.T) {
	dir := chdirTemp(t)

	if _, _, err := executeCommand([]string{"init", "--board", "../elsewhere"}); err == nil {
		t.Fatal("expected an error for a --board that is not a single directory name")
	}
	if _, err := os.Stat(filepath.Join(dir, "taipir.toml")); err == nil {
		t.Error("expected nothing to be written when --board is invalid")
	}
}

// readTree returns every file under dir, keyed by relative path, skipping
// the derived index database.
func readTree(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		if strings.HasPrefix(filepath.ToSlash(rel), ".taipir/index.db") {
			return nil
		}
		data, err := os.ReadFile(path)
		files[filepath.ToSlash(rel)] = string(data)
		return err
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dir, err)
	}
	return files
}

// TestInitCmd_Rerun_OverwritesNothing: re-running init on a project its
// owner has since shaped leaves every file as it was and adds none — no
// board, Lane file or seed task reappears.
func TestInitCmd_Rerun_OverwritesNothing(t *testing.T) {
	dir := chdirTemp(t)

	if _, _, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	// The owner does what the seed task asks: reshapes the board and
	// retires the starter lane and the seed task.
	if err := os.Remove(filepath.Join(dir, "boards", "main", "todo.md")); err != nil {
		t.Fatalf("removing starter lane: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "tasks", "main-1.md")); err != nil {
		t.Fatalf("removing seed task: %v", err)
	}
	writeBoards(t, filepath.Join(dir, "boards"), map[string]string{
		"main/backlog.md": "---\norder: 1\n---\nmine\n",
	})
	before := readTree(t, dir)

	for _, args := range [][]string{{"init"}, {"init", "--board", "other"}} {
		if _, stderr, err := executeCommand(args); err != nil {
			t.Fatalf("%v: unexpected error: %v\nstderr: %s", args, err, stderr)
		}
		after := readTree(t, dir)
		if len(after) != len(before) {
			t.Errorf("%v: expected no files added or removed, before %d after %d", args, len(before), len(after))
		}
		for path, want := range before {
			if after[path] != want {
				t.Errorf("%v: %s changed", args, path)
			}
		}
	}
}

// TestInitCmd_Force_KeepsExistingBoard: --force rewrites taipir.toml, but a
// board that already exists is its owner's — init does not re-add the
// starter lane or seed task to it.
func TestInitCmd_Force_KeepsExistingBoard(t *testing.T) {
	dir := chdirTemp(t)

	if _, _, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("first init failed: %v", err)
	}
	lanePath := filepath.Join(dir, "boards", "main", "todo.md")
	if err := os.WriteFile(lanePath, []byte("my own workflow\n"), 0644); err != nil {
		t.Fatalf("editing lane file: %v", err)
	}
	if err := os.Remove(filepath.Join(dir, "tasks", "main-1.md")); err != nil {
		t.Fatalf("removing seed task: %v", err)
	}

	if _, stderr, err := executeCommand([]string{"init", "--force"}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	lane, err := os.ReadFile(lanePath)
	if err != nil || string(lane) != "my own workflow\n" {
		t.Errorf("expected the existing Lane file to be untouched, got %q (%v)", lane, err)
	}
	tasks, err := os.ReadDir(filepath.Join(dir, "tasks"))
	if err != nil || len(tasks) != 0 {
		t.Errorf("expected no seed task for an existing board, got %v (%v)", tasks, err)
	}
}
