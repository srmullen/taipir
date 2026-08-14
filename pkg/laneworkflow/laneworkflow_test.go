package laneworkflow

import (
	"os"
	"path/filepath"
	"testing"
)

func mustWriteWorkflow(t *testing.T, boardDir, lane, content string) {
	t.Helper()
	dir := filepath.Join(boardDir, "workflows")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, lane+".md"), []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestRead_FilePresent(t *testing.T) {
	boardDir := t.TempDir()
	mustWriteWorkflow(t, boardDir, "review", "# Review\n\nCheck the diff.")

	content, ok, err := Read(boardDir, "review")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !ok {
		t.Fatal("ok = false, want true")
	}
	if content != "# Review\n\nCheck the diff." {
		t.Errorf("content = %q, want the written content", content)
	}
}

func TestRead_FileAbsent(t *testing.T) {
	boardDir := t.TempDir()

	content, ok, err := Read(boardDir, "review")
	if err != nil {
		t.Fatalf("Read: %v, want nil error for a missing file", err)
	}
	if ok {
		t.Fatal("ok = true, want false")
	}
	if content != "" {
		t.Errorf("content = %q, want empty", content)
	}
}

func TestRead_DefaultBoardDirectoryLayout(t *testing.T) {
	// The default board's directory is tasks_dir itself, so its workflows
	// live directly under <tasks_dir>/workflows/<lane>.md.
	tasksDir := t.TempDir()
	mustWriteWorkflow(t, tasksDir, "todo", "# Todo")

	content, ok, err := Read(tasksDir, "todo")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !ok || content != "# Todo" {
		t.Errorf("ok/content = %v/%q, want true/\"# Todo\"", ok, content)
	}
}

func TestRead_NamedBoardDirectoryLayout(t *testing.T) {
	tasksDir := t.TempDir()
	boardDir := filepath.Join(tasksDir, "proja")
	if err := os.MkdirAll(boardDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	mustWriteWorkflow(t, boardDir, "triage", "# Triage")

	// A same-named lane under tasks_dir itself (the default board) must not
	// be found when reading the named board — workflows are scoped to one
	// board's directory, not shared by lane name.
	if _, ok, _ := Read(tasksDir, "triage"); ok {
		t.Error("Read(tasksDir, \"triage\") ok = true, want false — workflow lives under the named board's dir")
	}

	content, ok, err := Read(boardDir, "triage")
	if err != nil {
		t.Fatalf("Read: %v", err)
	}
	if !ok || content != "# Triage" {
		t.Errorf("ok/content = %v/%q, want true/\"# Triage\"", ok, content)
	}
}

func TestExists_MatchesReadOk(t *testing.T) {
	boardDir := t.TempDir()

	if Exists(boardDir, "review") {
		t.Error("Exists = true before file is written, want false")
	}

	mustWriteWorkflow(t, boardDir, "review", "# Review")

	if !Exists(boardDir, "review") {
		t.Error("Exists = false after file is written, want true")
	}
}
