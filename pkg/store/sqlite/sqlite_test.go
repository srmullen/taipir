package sqlite_test

import (
	"database/sql"
	"errors"
	"path/filepath"
	"testing"

	"srmullen/taipir/pkg/store"
	"srmullen/taipir/pkg/store/sqlite"
	"srmullen/taipir/pkg/store/storetest"
	"srmullen/taipir/pkg/task"

	_ "modernc.org/sqlite"
)

func TestSQLiteContract(t *testing.T) {
	storetest.ContractTests(t, func(t *testing.T) store.Store {
		s, err := sqlite.Open(":memory:")
		if err != nil {
			t.Fatalf("opening in-memory db: %v", err)
		}
		return s
	})
}

// preBoardSchema is the tasks table shape from before the multi-board work
// (ff93a3a) added 'board', and before 'executor' was added (bde0ad8) — the
// same shape confirmed missing in #17.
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
// pre-board/pre-executor schema.
func seedStaleDB(t *testing.T, dbPath string) {
	t.Helper()
	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		t.Fatalf("opening seed db: %v", err)
	}
	defer conn.Close()
	if _, err := conn.Exec(preBoardSchema); err != nil {
		t.Fatalf("seeding stale schema: %v", err)
	}
}

func TestOpen_StaleSchema_ReturnsErrStaleSchema(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "stale.db")
	seedStaleDB(t, dbPath)

	_, err := sqlite.Open(dbPath)
	if err == nil {
		t.Fatal("expected an error opening a stale-schema database, got nil")
	}
	if !errors.Is(err, sqlite.ErrStaleSchema) {
		t.Errorf("expected errors.Is(err, sqlite.ErrStaleSchema) to be true, got: %v", err)
	}
}

func TestOpenReset_StaleSchema_Recovers(t *testing.T) {
	dbPath := filepath.Join(t.TempDir(), "stale.db")
	seedStaleDB(t, dbPath)

	s, err := sqlite.OpenReset(dbPath)
	if err != nil {
		t.Fatalf("OpenReset on stale schema: %v", err)
	}
	defer s.Close()

	// Build with a task that populates the columns the stale table was
	// missing (board, executor); Build/QueryByName would error or silently
	// drop these if the rebuilt table didn't actually have those columns.
	seeded := &task.Task{Name: "t1", Lane: "backlog", Board: "proja", Executor: "local", FilePath: "t1.md"}
	if err := s.Build([]*task.Task{seeded}); err != nil {
		t.Fatalf("Build after OpenReset: %v", err)
	}
	got, err := s.QueryByName("t1")
	if err != nil {
		t.Fatalf("QueryByName after OpenReset: %v", err)
	}
	if got.Board != "proja" || got.Executor != "local" {
		t.Errorf("expected rebuilt table to round-trip board/executor, got board=%q executor=%q", got.Board, got.Executor)
	}

	reopened, err := sqlite.Open(dbPath)
	if err != nil {
		t.Fatalf("re-opening after OpenReset should see a current schema, got: %v", err)
	}
	reopened.Close()
}
