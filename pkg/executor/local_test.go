package executor

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"

	"srmullen/taipir/pkg/task"
)

func writeScript(t *testing.T, dir, content string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatal(err)
	}
	p := filepath.Join(dir, "run.sh")
	if err := os.WriteFile(p, []byte(content), 0755); err != nil {
		t.Fatal(err)
	}
}

func TestLocalExecutor_Done(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts not supported on windows")
	}
	dir := t.TempDir()
	writeScript(t, dir, "#!/bin/sh\nexit 0\n")

	ex := &LocalExecutor{ScriptDir: dir, CompletedLane: "done"}
	tk := &task.Task{Name: "test-task", Lane: "in-progress"}

	var written *task.Task
	ex.WriteTask = func(t *task.Task) error { written = t; return nil }

	res, err := ex.Execute(context.Background(), tk)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != ResultDone {
		t.Errorf("expected ResultDone, got %v", res)
	}
	if written == nil || written.Lane != "done" {
		t.Errorf("expected task lane updated to 'done'")
	}
}

func TestLocalExecutor_Blocked(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts not supported on windows")
	}
	dir := t.TempDir()
	writeScript(t, dir, "#!/bin/sh\nexit 2\n")

	ex := &LocalExecutor{ScriptDir: dir, CompletedLane: "done"}
	tk := &task.Task{Name: "test-task", Lane: "in-progress"}

	var written *task.Task
	ex.WriteTask = func(t *task.Task) error { written = t; return nil }

	res, err := ex.Execute(context.Background(), tk)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != ResultBlocked {
		t.Errorf("expected ResultBlocked, got %v", res)
	}
	if written != nil || tk.Lane != "in-progress" {
		t.Errorf("expected a blocked task to be left in its lane, got lane %q (written: %v)", tk.Lane, written != nil)
	}
}

func TestLocalExecutor_Failed(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("shell scripts not supported on windows")
	}
	dir := t.TempDir()
	writeScript(t, dir, "#!/bin/sh\nexit 1\n")

	ex := &LocalExecutor{ScriptDir: dir}
	tk := &task.Task{Name: "test-task", Lane: "in-progress"}
	ex.WriteTask = func(t *task.Task) error { return nil }

	res, err := ex.Execute(context.Background(), tk)
	if err == nil {
		t.Fatal("expected error for exit code 1")
	}
	if res != ResultFailed {
		t.Errorf("expected ResultFailed, got %v", res)
	}
}

func TestLocalExecutor_NoScript(t *testing.T) {
	ex := &LocalExecutor{ScriptDir: t.TempDir()}
	tk := &task.Task{Name: "test-task", Lane: "in-progress"}

	_, err := ex.Execute(context.Background(), tk)
	if err == nil {
		t.Fatal("expected error when no script exists")
	}
}
