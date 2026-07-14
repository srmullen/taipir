package writepath_test

import (
	"errors"
	"os"
	"path/filepath"
	"testing"

	"srmullen/taipir/pkg/store/sqlite"
	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/writepath"
)

// closedStore returns a real SQLiteStore whose connection has already been
// closed, so any Upsert against it fails exactly as it would in production
// (e.g. connection dropped, disk full) without a mock or fake.
func closedStore(t *testing.T) *sqlite.SQLiteStore {
	t.Helper()
	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("opening store: %v", err)
	}
	if err := s.Close(); err != nil {
		t.Fatalf("closing store: %v", err)
	}
	return s
}

func TestCreate_RemovesFileWhenUpsertFails(t *testing.T) {
	dir := t.TempDir()
	tk := &task.Task{Name: "task-1", Lane: "backlog"}

	err := writepath.Create(dir, tk, closedStore(t))
	if err == nil {
		t.Fatal("expected error from Upsert failure, got nil")
	}

	filePath := filepath.Join(dir, "task-1.md")
	if _, statErr := os.Stat(filePath); !os.IsNotExist(statErr) {
		t.Fatalf("expected file %s to be removed after Upsert failure, stat err = %v", filePath, statErr)
	}
}

func TestCreate_ConflictReturnsErrTaskExists(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "task-1.md")
	if err := os.WriteFile(filePath, []byte("existing"), 0644); err != nil {
		t.Fatalf("seeding existing file: %v", err)
	}

	tk := &task.Task{Name: "task-1", Lane: "backlog"}
	err := writepath.Create(dir, tk, closedStore(t))
	if !errors.Is(err, writepath.ErrTaskExists) {
		t.Fatalf("expected ErrTaskExists, got %v", err)
	}

	content, readErr := os.ReadFile(filePath)
	if readErr != nil {
		t.Fatalf("reading file: %v", readErr)
	}
	if string(content) != "existing" {
		t.Fatalf("expected existing file to be untouched, got %q", content)
	}
}

func TestUpdate_LeavesFileInPlaceWhenUpsertFails(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "task-1.md")
	if err := os.WriteFile(filePath, []byte("old content"), 0644); err != nil {
		t.Fatalf("seeding old file: %v", err)
	}

	tk := &task.Task{Name: "task-1", Lane: "in-progress", FilePath: filePath}
	err := writepath.Update(tk, closedStore(t))
	if err == nil {
		t.Fatal("expected error from Upsert failure, got nil")
	}

	content, readErr := os.ReadFile(filePath)
	if readErr != nil {
		t.Fatalf("reading file: %v", readErr)
	}
	if string(content) == "old content" {
		t.Fatal("expected new content to be written even though Upsert failed")
	}
	want := task.Format(*tk)
	if string(content) != want {
		t.Fatalf("file content = %q, want %q", content, want)
	}
}
