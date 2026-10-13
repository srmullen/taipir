package cmd

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"testing"

	"github.com/spf13/cobra"
)

// TestMain runs the package's tests from inside a throwaway project, so a
// command that resolves its project by walking up from cwd finds that bare
// taipir.toml and never this repo's own (see #20). Tests that need a
// particular project still chdir into, or pass --root for, their own.
func TestMain(m *testing.M) {
	dir, err := os.MkdirTemp("", "taipir-cmd-test")
	if err == nil {
		err = os.WriteFile(filepath.Join(dir, "taipir.toml"), nil, 0644)
	}
	if err == nil {
		err = os.Chdir(dir)
	}
	if err != nil {
		fmt.Fprintln(os.Stderr, "setting up test project:", err)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(dir)
	os.Exit(code)
}

// projaBoard is the content of a boards_dir holding one board, "proja":
// prefix PROJA, lanes triage then done (completed).
var projaBoard = map[string]string{
	"proja/board.md":  "---\nprefix: PROJA\n---\n",
	"proja/triage.md": "---\norder: 1\n---\n",
	"proja/done.md":   "---\norder: 2\ncompleted: true\n---\n",
}

// writeBoards writes files (paths relative to boardsDir) the way a project
// owner lays out boards and Lane files by hand.
func writeBoards(t *testing.T, boardsDir string, files map[string]string) {
	t.Helper()
	for rel, content := range files {
		path := filepath.Join(boardsDir, rel)
		if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("writing %s: %v", rel, err)
		}
	}
}

// executeCommand creates a root command, appends any extra subcommands,
// sets the given args, captures stdout+stderr, and returns both.
func executeCommand(args []string, subcommands ...*cobra.Command) (stdout string, stderr string, err error) {
	return executeCommandWithStdin(nil, args, subcommands...)
}

// initDB calls 'taipir build' to initialise an empty index database.
// Tests that exercise commands requiring an existing database should call
// this (or seedTasks) before the command under test.
func initDB(t *testing.T, dir, dbPath string) {
	t.Helper()
	_, stderr, err := executeCommand([]string{"build", "--tasks-dir", dir, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("initDB: build failed: %v\nstderr: %s", err, stderr)
	}
}

// executeCommandWithStdin is like executeCommand but injects a custom stdin reader.
func executeCommandWithStdin(stdin io.Reader, args []string, subcommands ...*cobra.Command) (stdout string, stderr string, err error) {
	root := NewRootCommand()
	for _, sub := range subcommands {
		root.AddCommand(sub)
	}

	var outBuf, errBuf bytes.Buffer
	root.SetOut(&outBuf)
	root.SetErr(&errBuf)
	if stdin != nil {
		root.SetIn(stdin)
	}
	root.SetArgs(args)

	err = root.Execute()
	return outBuf.String(), errBuf.String(), err
}
