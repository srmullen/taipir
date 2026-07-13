package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"sync"

	"srmullen/taipir/pkg/store/sqlite/db"
	"srmullen/taipir/pkg/task"

	_ "modernc.org/sqlite"
)

// schema is the DDL for creating the tasks table and indexes.
const schema = `
CREATE TABLE IF NOT EXISTS tasks (
    name        TEXT PRIMARY KEY,
    lane        TEXT NOT NULL,
    board       TEXT NOT NULL DEFAULT '',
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
    executor    TEXT,
    file_path   TEXT NOT NULL,
    FOREIGN KEY (parent) REFERENCES tasks(name)
);
CREATE INDEX IF NOT EXISTS idx_tasks_lane ON tasks(lane);
CREATE INDEX IF NOT EXISTS idx_tasks_status ON tasks(status);
CREATE INDEX IF NOT EXISTS idx_tasks_parent ON tasks(parent);
CREATE INDEX IF NOT EXISTS idx_tasks_assigned ON tasks(assigned_to);
CREATE INDEX IF NOT EXISTS idx_tasks_board ON tasks(board);
`

// ErrStaleSchema indicates an existing tasks table is missing one or more
// expected columns — e.g. a database created before a schema change. It is
// returned by Open, never by OpenReset, since OpenReset always rebuilds the
// table from scratch. Callers should point the user at 'taipir build' (or
// 'taipir init'), which use OpenReset to self-heal.
var ErrStaleSchema = errors.New("stale sqlite schema")

// SQLiteStore implements store.Store using SQLite.
type SQLiteStore struct {
	conn    *sql.DB
	queries *db.Queries
}

// Open opens or creates a SQLite database at the given path.
// Use ":memory:" for an in-memory database.
//
// If the tasks table already exists but is missing columns the current
// schema expects, Open returns ErrStaleSchema rather than attempting to
// patch the table in place — only OpenReset (used by 'taipir build' and
// 'taipir init') is allowed to rebuild the index.
func Open(dbPath string) (*SQLiteStore, error) {
	conn, err := openConn(dbPath)
	if err != nil {
		return nil, err
	}

	cols, err := tableColumns(context.Background(), conn, "tasks")
	if err != nil {
		conn.Close()
		return nil, fmt.Errorf("inspecting schema: %w", err)
	}

	if len(cols) > 0 {
		expected, err := expectedColumns()
		if err != nil {
			conn.Close()
			return nil, fmt.Errorf("computing expected schema: %w", err)
		}
		if missing := missingColumns(cols, expected); len(missing) > 0 {
			conn.Close()
			return nil, fmt.Errorf("%w: missing columns %s", ErrStaleSchema, strings.Join(missing, ", "))
		}
	}

	if _, err := conn.ExecContext(context.Background(), schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return newStore(conn), nil
}

// OpenReset opens a SQLite database at the given path and unconditionally
// rebuilds the tasks table from the current schema, discarding any existing
// rows. It's used only by 'taipir build' and 'taipir init', which already
// discard and reinsert every row on every run, so the reset costs nothing
// extra there. This is how a stale schema (ErrStaleSchema from Open) gets
// self-healed — see docs/adr/0005-schema-self-heal-only-on-build-init.md.
func OpenReset(dbPath string) (*SQLiteStore, error) {
	conn, err := openConn(dbPath)
	if err != nil {
		return nil, err
	}

	ctx := context.Background()
	if _, err := conn.ExecContext(ctx, "DROP TABLE IF EXISTS tasks"); err != nil {
		conn.Close()
		return nil, fmt.Errorf("dropping stale schema: %w", err)
	}
	if _, err := conn.ExecContext(ctx, schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return newStore(conn), nil
}

func openConn(dbPath string) (*sql.DB, error) {
	if dbPath != ":memory:" {
		dir := filepath.Dir(dbPath)
		if err := os.MkdirAll(dir, 0755); err != nil {
			return nil, fmt.Errorf("creating db directory: %w", err)
		}
	}

	conn, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("opening database: %w", err)
	}
	return conn, nil
}

func newStore(conn *sql.DB) *SQLiteStore {
	return &SQLiteStore{
		conn:    conn,
		queries: db.New(conn),
	}
}

func tableColumns(ctx context.Context, conn *sql.DB, table string) (map[string]bool, error) {
	rows, err := conn.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols := make(map[string]bool)
	for rows.Next() {
		var cid int
		var name, colType string
		var notNull, pk int
		var dfltValue sql.NullString
		if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
			return nil, err
		}
		cols[name] = true
	}
	return cols, rows.Err()
}

var (
	expectedColumnsOnce sync.Once
	expectedColumnsSet  map[string]bool
	expectedColumnsErr  error
)

// expectedColumns returns the columns the tasks table should have, derived
// by applying schema to a scratch in-memory database rather than
// hand-maintaining a second column list — the whole point of #17/ADR-0005
// is that a schema change and its staleness check must not be able to
// drift apart.
func expectedColumns() (map[string]bool, error) {
	expectedColumnsOnce.Do(func() {
		conn, err := sql.Open("sqlite", ":memory:")
		if err != nil {
			expectedColumnsErr = err
			return
		}
		defer conn.Close()
		if _, err := conn.Exec(schema); err != nil {
			expectedColumnsErr = err
			return
		}
		expectedColumnsSet, expectedColumnsErr = tableColumns(context.Background(), conn, "tasks")
	})
	return expectedColumnsSet, expectedColumnsErr
}

func missingColumns(cols, expected map[string]bool) []string {
	var missing []string
	for c := range expected {
		if !cols[c] {
			missing = append(missing, c)
		}
	}
	sort.Strings(missing)
	return missing
}

func (s *SQLiteStore) Close() error {
	return s.conn.Close()
}

func (s *SQLiteStore) Build(tasks []*task.Task) error {
	ctx := context.Background()

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	qtx := s.queries.WithTx(tx)

	if err := qtx.DeleteAllTasks(ctx); err != nil {
		return fmt.Errorf("delete all: %w", err)
	}

	for _, t := range tasks {
		if err := qtx.UpsertTask(ctx, toUpsertParams(t)); err != nil {
			return fmt.Errorf("inserting %s: %w", t.Name, err)
		}
	}

	return tx.Commit()
}

func (s *SQLiteStore) Upsert(t *task.Task) error {
	return s.queries.UpsertTask(context.Background(), toUpsertParams(t))
}

func (s *SQLiteStore) QueryAll() ([]*task.Task, error) {
	rows, err := s.queries.ListTasks(context.Background())
	if err != nil {
		return nil, err
	}
	return fromRows(rows), nil
}

func (s *SQLiteStore) QueryByName(name string) (*task.Task, error) {
	row, err := s.queries.GetTaskByName(context.Background(), name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task %q not found", name)
		}
		return nil, err
	}
	return fromRow(row), nil
}

func (s *SQLiteStore) QueryByLane(lane string) ([]*task.Task, error) {
	rows, err := s.queries.ListTasksByLane(context.Background(), lane)
	if err != nil {
		return nil, err
	}
	return fromRows(rows), nil
}

func (s *SQLiteStore) QueryByBoard(board string) ([]*task.Task, error) {
	rows, err := s.queries.ListTasksByBoard(context.Background(), board)
	if err != nil {
		return nil, err
	}
	return fromRows(rows), nil
}

func (s *SQLiteStore) Children(parentName string) ([]*task.Task, error) {
	rows, err := s.queries.ListTasksByParent(context.Background(), toNullString(parentName))
	if err != nil {
		return nil, err
	}
	return fromRows(rows), nil
}

func (s *SQLiteStore) Blockers(taskName string) ([]*task.Task, error) {
	ctx := context.Background()

	depsStr, err := s.queries.GetDependsOn(ctx, taskName)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("task %q not found", taskName)
		}
		return nil, err
	}

	if !depsStr.Valid || strings.TrimSpace(depsStr.String) == "" {
		return nil, nil
	}

	deps := splitCSV(depsStr.String)
	var result []*task.Task
	for _, depName := range deps {
		row, err := s.queries.GetTaskByName(ctx, depName)
		if err != nil {
			if err == sql.ErrNoRows {
				continue // referenced task doesn't exist
			}
			return nil, err
		}
		result = append(result, fromRow(row))
	}

	return result, nil
}

func (s *SQLiteStore) Unblocked(completedLanes []string) ([]*task.Task, error) {
	ctx := context.Background()

	allTasks, err := s.queries.ListTasks(ctx)
	if err != nil {
		return nil, err
	}

	// Build a map of task name -> lane for quick lookup
	laneByName := make(map[string]string)
	for _, t := range allTasks {
		laneByName[t.Name] = t.Lane
	}

	completedSet := make(map[string]bool)
	for _, l := range completedLanes {
		completedSet[l] = true
	}

	var result []*task.Task
	for _, t := range allTasks {
		deps := splitCSV(nullStr(t.DependsOn))
		if len(deps) == 0 {
			result = append(result, fromRow(t))
			continue
		}

		allDone := true
		for _, dep := range deps {
			lane, exists := laneByName[dep]
			if !exists || !completedSet[lane] {
				allDone = false
				break
			}
		}
		if allDone {
			result = append(result, fromRow(t))
		}
	}

	return result, nil
}

func (s *SQLiteStore) Delete(name string) error {
	_, err := s.conn.ExecContext(context.Background(),
		"DELETE FROM tasks WHERE name = ?", name)
	return err
}

// --- conversion helpers ---

func toUpsertParams(t *task.Task) db.UpsertTaskParams {
	return db.UpsertTaskParams{
		Name:        t.Name,
		Lane:        t.Lane,
		Board:       t.Board,
		Description: toNullString(t.Description),
		Status:      toNullString(t.Status),
		Tags:        toNullString(t.Tags),
		CreatedAt:   toNullString(t.CreatedAt),
		CreatedBy:   toNullString(t.CreatedBy),
		AssignedTo:  toNullString(t.AssignedTo),
		Priority:    toNullString(t.Priority),
		Parent:      toNullString(t.Parent),
		DependsOn:   toNullString(t.DependsOn),
		Related:     toNullString(t.Related),
		DueDate:     toNullString(t.DueDate),
		UpdatedAt:   toNullString(t.UpdatedAt),
		Estimate:    toNullString(t.Estimate),
		Executor:    toNullString(t.Executor),
		FilePath:    t.FilePath,
	}
}

func fromRow(row db.Task) *task.Task {
	return &task.Task{
		Name:        row.Name,
		Lane:        row.Lane,
		Board:       row.Board,
		Description: nullStr(row.Description),
		Status:      nullStr(row.Status),
		Tags:        nullStr(row.Tags),
		CreatedAt:   nullStr(row.CreatedAt),
		CreatedBy:   nullStr(row.CreatedBy),
		AssignedTo:  nullStr(row.AssignedTo),
		Priority:    nullStr(row.Priority),
		Parent:      nullStr(row.Parent),
		DependsOn:   nullStr(row.DependsOn),
		Related:     nullStr(row.Related),
		DueDate:     nullStr(row.DueDate),
		UpdatedAt:   nullStr(row.UpdatedAt),
		Estimate:    nullStr(row.Estimate),
		Executor:    nullStr(row.Executor),
		FilePath:    row.FilePath,
	}
}

func fromRows(rows []db.Task) []*task.Task {
	result := make([]*task.Task, len(rows))
	for i, row := range rows {
		result[i] = fromRow(row)
	}
	return result
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

func nullStr(ns sql.NullString) string {
	if ns.Valid {
		return ns.String
	}
	return ""
}

func splitCSV(s string) []string {
	if strings.TrimSpace(s) == "" {
		return nil
	}
	parts := strings.Split(s, ",")
	result := make([]string, 0, len(parts))
	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p != "" {
			result = append(result, p)
		}
	}
	return result
}
