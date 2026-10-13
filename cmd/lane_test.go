package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// laneProject chdirs into a fresh temp project whose boards_dir holds the
// given files, and returns the project directory.
func laneProject(t *testing.T, boardFiles map[string]string) string {
	t.Helper()
	dir := chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), nil, 0644)
	writeBoards(t, filepath.Join(dir, "boards"), boardFiles)
	return dir
}

func TestLaneWorkflowCmd_FlatLaneFile(t *testing.T) {
	laneProject(t, map[string]string{
		"proja/todo.md": "---\norder: 1\n---\n\n# Todo\n\nPick up and start work.\n",
	})

	stdout, stderr, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if want := "# Todo\n\nPick up and start work.\n"; stdout != want {
		t.Errorf("stdout = %q, want the Lane file body without its frontmatter %q", stdout, want)
	}
}

func TestLaneWorkflowCmd_DirectoryLaneFile(t *testing.T) {
	laneProject(t, map[string]string{
		"proja/review/lane.md":  "---\ncompleted: true\n---\n# Review\n",
		"proja/review/check.sh": "#!/bin/sh\n",
		// The flat form of the same lane loses to the directory form.
		"proja/review.md": "# Stale flat review\n",
	})

	stdout, stderr, err := executeCommand([]string{"lane", "workflow", "review", "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stdout != "# Review\n" {
		t.Errorf("stdout = %q, want the directory Lane file's body", stdout)
	}
}

func TestLaneWorkflowCmd_ScopedToBoard(t *testing.T) {
	laneProject(t, map[string]string{
		"proja/review.md": "# A's review",
		"projb/review.md": "# B's review",
	})

	for board, want := range map[string]string{"proja": "# A's review", "projb": "# B's review"} {
		stdout, stderr, err := executeCommand([]string{"lane", "workflow", "review", "--board", board})
		if err != nil {
			t.Fatalf("%s: unexpected error: %v\nstderr: %s", board, err, stderr)
		}
		if stdout != want {
			t.Errorf("%s: stdout = %q, want %q", board, stdout, want)
		}
	}
}

func TestLaneWorkflowCmd_BoardsDirFlag(t *testing.T) {
	dir := laneProject(t, map[string]string{"proja/todo.md": "from boards_dir"})
	elsewhere := filepath.Join(dir, "elsewhere")
	writeBoards(t, elsewhere, map[string]string{"proja/todo.md": "from the flag"})

	stdout, stderr, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "proja", "--boards-dir", "elsewhere"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if stdout != "from the flag" {
		t.Errorf("stdout = %q, want the workflow from --boards-dir", stdout)
	}
}

// An empty Lane file still defines a lane: empty output and success, where
// a lane that does not exist is an error.
func TestLaneWorkflowCmd_EmptyLaneFile(t *testing.T) {
	laneProject(t, map[string]string{"proja/todo.md": ""})

	stdout, stderr, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "proja"})
	if err != nil {
		t.Fatalf("unexpected error for an empty Lane file: %v\nstderr: %s", err, stderr)
	}
	if stdout != "" {
		t.Errorf("stdout = %q, want empty", stdout)
	}
}

func TestLaneWorkflowCmd_RequiresBoard(t *testing.T) {
	laneProject(t, map[string]string{"proja/todo.md": "# Todo"})

	_, _, err := executeCommand([]string{"lane", "workflow", "todo"})
	if err == nil {
		t.Fatal("expected an error when --board is omitted, got nil")
	}
	if !strings.Contains(err.Error(), "board") {
		t.Errorf("expected the error to name the missing --board flag, got: %v", err)
	}
}

func TestLaneWorkflowCmd_NoSuchLaneOrBoard(t *testing.T) {
	laneProject(t, map[string]string{"proja/board.md": "---\nprefix: PROJA\n---\n", "proja/todo.md": "# Todo"})

	for name, args := range map[string][]string{
		"no such lane":        {"lane", "workflow", "ghost", "--board", "proja"},
		"no such board":       {"lane", "workflow", "todo", "--board", "ghost"},
		"board.md is no lane": {"lane", "workflow", "board", "--board", "proja"},
	} {
		_, _, err := executeCommand(args)
		if err == nil {
			t.Errorf("%s: expected an error, got nil", name)
			continue
		}
		if !strings.Contains(err.Error(), "no lane") {
			t.Errorf("%s: expected a clear 'no lane' error, got: %v", name, err)
		}
		if strings.Contains(err.Error(), "no such file or directory") {
			t.Errorf("%s: expected a clear error, not a raw filesystem error: %v", name, err)
		}
	}
}

func TestLaneWorkflowCmd_NoBoardsDir(t *testing.T) {
	dir := chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), nil, 0644)

	_, _, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "proja"})
	if err == nil || !strings.Contains(err.Error(), "no lane") {
		t.Errorf("expected a 'no lane' error in a project with no boards_dir, got: %v", err)
	}
}
