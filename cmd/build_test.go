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

	if err := os.WriteFile(filepath.Join(dir, "bad-task.md"), []byte("---\nname: bad-task\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected error for task missing required lane, got nil")
	}
	if !strings.Contains(err.Error(), "validation failed") {
		t.Errorf("expected 'validation failed' in error, got: %v", err)
	}
	if !strings.Contains(stderr, `"lane" is required`) {
		t.Errorf("expected lane-required message in stderr:\n%s", stderr)
	}
}

func TestBuildCmd_LaneWarning(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")

	if err := os.WriteFile(filepath.Join(dir, "odd-lane.md"), []byte("---\nname: odd-lane\nlane: not-configured\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	stdout, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stderr, "warning:") || !strings.Contains(stderr, `lane "not-configured"`) {
		t.Errorf("expected lane warning in stderr:\n%s", stderr)
	}
	if !strings.Contains(stdout, "Built database at") {
		t.Errorf("expected build to still succeed:\n%s", stdout)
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
