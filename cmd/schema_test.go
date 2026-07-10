package cmd

import (
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

// preBoardSchema is the tasks table shape from before the multi-board work
// (ff93a3a) added 'board' — the same shape confirmed missing in #17.
const preBoardSchema = `
CREATE TABLE tasks (
    name        TEXT PRIMARY KEY,
    lane        TEXT NOT NULL,
    description TEXT,
    status      TEXT,
    tags        TEXT,
    created_at  TEXT,
    created_by  TEXT,
    assigned_to TEXT,
    priority    TEXT,
    parent      TEXT,
    depends_on  TEXT,
    related     TEXT,
    due_date    TEXT,
    updated_at  TEXT,
    estimate    TEXT,
    file_path   TEXT NOT NULL,
    FOREIGN KEY (parent) REFERENCES tasks(name)
);
`

// seedStaleDB creates a file-based SQLite DB at dbPath seeded with the
// pre-board schema, simulating an index built before a schema change.
func seedStaleDB(t *testing.T, dbPath string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("opening seed db: %v", err)
	}
	defer conn.Close()
	if _, err := conn.Exec(preBoardSchema); err != nil {
		t.Fatalf("seeding stale schema: %v", err)
	}
}

func TestStaleSchema_NonBuildCommand_FailsLoudWithBuildHint(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	seedStaleDB(t, dbPath)

	_, _, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err == nil {
		t.Fatal("expected an error listing against a stale-schema database, got nil")
	}
	if !strings.Contains(err.Error(), "taipir build") {
		t.Errorf("expected error to point the user at 'taipir build', got: %v", err)
	}
}

func TestStaleSchema_Build_SelfHeals(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.Join(dir, "test.db")
	seedStaleDB(t, dbPath)

	if err := os.WriteFile(filepath.Join(dir, "task-a.md"), []byte("---\nname: task-a\nlane: backlog\n---\n"), 0644); err != nil {
		t.Fatalf("writing task file: %v", err)
	}

	_, stderr, err := executeCommand([]string{
		"build", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("expected build to self-heal a stale schema, got error: %v\nstderr: %s", err, stderr)
	}

	stdout, _, err := executeCommand([]string{
		"list", "--tasks-dir", dir, "--db-path", dbPath,
	})
	if err != nil {
		t.Fatalf("expected list to succeed after build self-heals the schema: %v", err)
	}
	if !strings.Contains(stdout, "task-a") {
		t.Errorf("expected task-a in output after self-heal:\n%s", stdout)
	}
}

func TestStaleSchema_Init_SelfHeals(t *testing.T) {
	dir := chdirTemp(t)

	dbPath := filepath.Join(dir, ".taipir", "index.db")
	seedStaleDB(t, dbPath)

	stdout, stderr, err := executeCommand([]string{"init"})
	if err != nil {
		t.Fatalf("expected init to self-heal a stale schema, got error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Initialized") {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	if _, _, err := executeCommand([]string{"list", "--db-path", dbPath}); err != nil {
		t.Fatalf("expected list to succeed after init self-heals the schema: %v", err)
	}
}
