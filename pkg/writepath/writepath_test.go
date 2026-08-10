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

func TestCreateFile_WritesAndUpserts(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "sub", "record.md")

	var upserted bool
	err := writepath.CreateFile(filepath.Dir(filePath), filePath, "content", func() error {
		upserted = true
		return nil
	})
	if err != nil {
		t.Fatalf("CreateFile: %v", err)
	}
	if !upserted {
		t.Error("expected upsert to be called")
	}

	got, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	if string(got) != "content" {
		t.Errorf("content = %q, want %q", got, "content")
	}
}

func TestCreateFile_ConflictReturnsErrExists(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "record.md")
	if err := os.WriteFile(filePath, []byte("existing"), 0644); err != nil {
		t.Fatalf("seeding existing file: %v", err)
	}

	err := writepath.CreateFile(dir, filePath, "new content", func() error { return nil })
	if !errors.Is(err, writepath.ErrExists) {
		t.Fatalf("expected ErrExists, got %v", err)
	}

	content, readErr := os.ReadFile(filePath)
	if readErr != nil {
		t.Fatalf("reading file: %v", readErr)
	}
	if string(content) != "existing" {
		t.Fatalf("expected existing file to be untouched, got %q", content)
	}
}

func TestCreateFile_RemovesFileWhenUpsertFails(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "record.md")

	err := writepath.CreateFile(dir, filePath, "content", func() error {
		return errors.New("upsert failed")
	})
	if err == nil {
		t.Fatal("expected error from upsert failure, got nil")
	}
	if _, statErr := os.Stat(filePath); !os.IsNotExist(statErr) {
		t.Fatalf("expected file %s to be removed after upsert failure, stat err = %v", filePath, statErr)
	}
}

func TestUpdateFile_WritesAndUpserts(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "record.md")
	if err := os.WriteFile(filePath, []byte("old content"), 0644); err != nil {
		t.Fatalf("seeding old file: %v", err)
	}

	var upserted bool
	err := writepath.UpdateFile(filePath, "new content", func() error {
		upserted = true
		return nil
	})
	if err != nil {
		t.Fatalf("UpdateFile: %v", err)
	}
	if !upserted {
		t.Error("expected upsert to be called")
	}

	got, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("reading file: %v", err)
	}
	if string(got) != "new content" {
		t.Errorf("content = %q, want %q", got, "new content")
	}
}

func TestUpdateFile_LeavesFileInPlaceWhenUpsertFails(t *testing.T) {
	dir := t.TempDir()
	filePath := filepath.Join(dir, "record.md")
	if err := os.WriteFile(filePath, []byte("old content"), 0644); err != nil {
		t.Fatalf("seeding old file: %v", err)
	}

	err := writepath.UpdateFile(filePath, "new content", func() error {
		return errors.New("upsert failed")
	})
	if err == nil {
		t.Fatal("expected error from upsert failure, got nil")
	}

	content, readErr := os.ReadFile(filePath)
	if readErr != nil {
		t.Fatalf("reading file: %v", readErr)
	}
	if string(content) != "new content" {
		t.Fatalf("expected new content to be written even though upsert failed, got %q", content)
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
