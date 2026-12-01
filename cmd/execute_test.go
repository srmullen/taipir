package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"srmullen/taipir/pkg/task"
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

// executeProject lays out a throwaway project for `taipir execute`: boards
// (paths relative to boards_dir), tasks (paths relative to tasks_dir) and a
// local executor whose run script is the given shell script. It builds the
// index and returns the project root.
func executeProject(t *testing.T, boardFiles, taskFiles map[string]string, script string) string {
	t.Helper()
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts not supported on windows")
	}
	dir := t.TempDir()
	scriptDir := filepath.Join(dir, "executor")
	toml := fmt.Sprintf("[executors.local]\nscript_dir = %q\n", scriptDir)
	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(toml), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}
	if err := os.MkdirAll(filepath.Join(dir, "boards"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	writeBoards(t, filepath.Join(dir, "boards"), boardFiles)
	writeBoards(t, filepath.Join(dir, "tasks"), taskFiles)
	if err := os.MkdirAll(scriptDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(scriptDir, "run.sh"), []byte(script), 0755); err != nil {
		t.Fatalf("writing run.sh: %v", err)
	}

	_, stderr, err := executeCommand([]string{"build", "--root", dir})
	if err != nil {
		t.Fatalf("build failed: %v\nstderr: %s", err, stderr)
	}
	return dir
}

// taskLane reads the lane a task file in the project currently names.
func taskLane(t *testing.T, dir, name string) string {
	t.Helper()
	tk, err := task.ParseFile(filepath.Join(dir, "tasks", name+".md"))
	if err != nil {
		t.Fatalf("parsing task %s: %v", name, err)
	}
	return tk.Lane
}

const succeedScript = "#!/bin/sh\nexit 0\n"

// Two boards that disagree about which lane is finished: on alpha it is
// "shipped", on beta it is "done". Each also has the other's lane name as an
// ordinary lane.
var alphaBetaBoards = map[string]string{
	"alpha/todo.md":    "---\norder: 1\n---\n",
	"alpha/done.md":    "---\norder: 2\n---\n",
	"alpha/shipped.md": "---\norder: 3\ncompleted: true\n---\n",
	"beta/todo.md":     "---\norder: 1\n---\n",
	"beta/shipped.md":  "---\norder: 2\n---\n",
	"beta/done.md":     "---\norder: 3\ncompleted: true\n---\n",
}

func TestExecuteCmd_RunsWhenDependenciesAreInCompletedLanesOfTheirOwnBoards(t *testing.T) {
	dir := executeProject(t, alphaBetaBoards, map[string]string{
		"dep-alpha.md": "---\nname: dep-alpha\nboard: alpha\nlane: shipped\n---\n",
		"dep-beta.md":  "---\nname: dep-beta\nboard: beta\nlane: done\n---\n",
		"my-task.md":   "---\nname: my-task\nboard: alpha\nlane: todo\ndepends-on: dep-alpha, dep-beta\n---\n",
	}, succeedScript)

	stdout, _, err := executeCommand([]string{"execute", "my-task", "--root", dir})
	if err != nil {
		t.Fatalf("execute: %v\nstdout: %s", err, stdout)
	}
	if !strings.Contains(stdout, "Result: done") {
		t.Errorf("stdout = %q, want the task executed to done", stdout)
	}
}

func TestExecuteCmd_BlockedByDependencyThatIsNotComplete(t *testing.T) {
	cases := []struct {
		name string
		dep  string // the dependency's frontmatter, after its name
	}{
		{"lane not marked completed", "board: alpha\nlane: todo\n"},
		{"lane named done but not marked completed", "board: alpha\nlane: done\n"},
		{"lane completed only on another board", "board: beta\nlane: shipped\n"},
		{"no board", "lane: shipped\n"},
		{"no lane", "board: alpha\n"},
		{"no board and no lane", ""},
		{"lane that does not exist", "board: alpha\nlane: nowhere\n"},
		{"board that does not exist", "board: nowhere\nlane: shipped\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := executeProject(t, alphaBetaBoards, map[string]string{
				"dep.md":     "---\nname: dep\n" + tc.dep + "---\n",
				"my-task.md": "---\nname: my-task\nboard: alpha\nlane: todo\ndepends-on: dep\n---\n",
			}, succeedScript)

			stdout, _, err := executeCommand([]string{"execute", "my-task", "--root", dir})
			if err == nil {
				t.Fatalf("execute succeeded, want it blocked by dep\nstdout: %s", stdout)
			}
			if !strings.Contains(err.Error(), `blocked by "dep"`) {
				t.Errorf("error = %v, want it to name dep as the blocker", err)
			}
			if got := taskLane(t, dir, "my-task"); got != "todo" {
				t.Errorf("lane = %q, want a blocked task left in todo", got)
			}
		})
	}
}

func TestExecuteCmd_SuccessMovesTaskToFirstCompletedLaneOfItsBoard(t *testing.T) {
	// Two completed lanes; "shipped" comes first in lane order even though
	// "archived" sorts first by name. "done" is only a name here.
	dir := executeProject(t, map[string]string{
		"main/todo.md":     "---\norder: 1\n---\n",
		"main/done.md":     "---\norder: 2\n---\n",
		"main/shipped.md":  "---\norder: 3\ncompleted: true\n---\n",
		"main/archived.md": "---\norder: 4\ncompleted: true\n---\n",
		"main/dropped.md":  "---\norder: 5\n---\n",
	}, map[string]string{
		"my-task.md": "---\nname: my-task\nboard: main\nlane: todo\n---\n",
	}, succeedScript)

	stdout, _, err := executeCommand([]string{"execute", "my-task", "--root", dir})
	if err != nil {
		t.Fatalf("execute: %v\nstdout: %s", err, stdout)
	}
	if got := taskLane(t, dir, "my-task"); got != "shipped" {
		t.Errorf("lane = %q, want shipped (the board's first completed lane)", got)
	}

	// The index follows the task file.
	listed, _, err := executeCommand([]string{"list", "--lane", "shipped", "--root", dir})
	if err != nil {
		t.Fatalf("list: %v", err)
	}
	if !strings.Contains(listed, "my-task") {
		t.Errorf("list --lane shipped = %q, want it to include my-task", listed)
	}
}

func TestExecuteCmd_SuccessLeavesLaneUnchangedWithoutACompletedLane(t *testing.T) {
	// A board whose lanes only look finished by name or position.
	noCompleted := map[string]string{
		"main/backlog.md":     "---\norder: 1\n---\n",
		"main/todo.md":        "---\norder: 2\n---\n",
		"main/in-progress.md": "---\norder: 3\n---\n",
		"main/done.md":        "---\norder: 4\n---\n",
		"main/cancelled.md":   "---\norder: 5\n---\n",
		// Another board's completed lane is no use to a task not on it.
		"other/done.md": "---\ncompleted: true\n---\n",
	}
	cases := []struct {
		name        string
		frontmatter string // the task's frontmatter, after its name
	}{
		{"board has no completed lane", "board: main\nlane: todo\n"},
		{"task has no board", "lane: todo\n"},
		{"task names a board that does not exist", "board: nowhere\nlane: todo\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := executeProject(t, noCompleted, map[string]string{
				"my-task.md": "---\nname: my-task\n" + tc.frontmatter + "---\n",
			}, succeedScript)

			stdout, _, err := executeCommand([]string{"execute", "my-task", "--root", dir})
			if err != nil {
				t.Fatalf("execute: %v\nstdout: %s", err, stdout)
			}
			if !strings.Contains(stdout, "Result: done") {
				t.Errorf("stdout = %q, want the task executed to done", stdout)
			}
			if got := taskLane(t, dir, "my-task"); got != "todo" {
				t.Errorf("lane = %q, want it left as todo", got)
			}
		})
	}
}

// Only a successful execution moves the task: execute does not guess an
// in-progress or blocked lane from lane positions.
func TestExecuteCmd_UnsuccessfulExecutionLeavesLaneUnchanged(t *testing.T) {
	boardFiles := map[string]string{
		"main/backlog.md":     "---\norder: 1\n---\n",
		"main/todo.md":        "---\norder: 2\n---\n",
		"main/in-progress.md": "---\norder: 3\n---\n",
		"main/done.md":        "---\norder: 4\ncompleted: true\n---\n",
	}
	cases := []struct {
		name   string
		script string
	}{
		{"script fails", "#!/bin/sh\nexit 1\n"},
		{"script reports blocked", "#!/bin/sh\nexit 2\n"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := executeProject(t, boardFiles, map[string]string{
				"my-task.md": "---\nname: my-task\nboard: main\nlane: backlog\n---\n",
			}, tc.script)

			executeCommand([]string{"execute", "my-task", "--root", dir})

			if got := taskLane(t, dir, "my-task"); got != "backlog" {
				t.Errorf("lane = %q, want it left as backlog", got)
			}
		})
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
