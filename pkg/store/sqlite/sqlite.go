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

	"srmullen/taipir/pkg/boards"
	"srmullen/taipir/pkg/store/sqlite/db"
	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"

	_ "modernc.org/sqlite"
)

// schema is the DDL for creating the tasks table and indexes.
const schema = `
CREATE TABLE IF NOT EXISTS tasks (
    name        TEXT PRIMARY KEY,
    lane        TEXT,
    board       TEXT,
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

CREATE TABLE IF NOT EXISTS users (
    name        TEXT PRIMARY KEY,
    kind        TEXT NOT NULL,
    description TEXT,
    created_at  TEXT,
    created_by  TEXT,
    dir_path    TEXT NOT NULL
);
`

// schemaTables lists every table schema creates/manages, used by Open's
// staleness check and OpenReset's rebuild.
var schemaTables = []string{"tasks", "users"}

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

	for _, table := range schemaTables {
		if err := checkStaleSchema(conn, table); err != nil {
			conn.Close()
			return nil, err
		}
	}

	if _, err := conn.ExecContext(context.Background(), schema); err != nil {
		conn.Close()
		return nil, fmt.Errorf("creating schema: %w", err)
	}

	return newStore(conn), nil
}

// checkStaleSchema returns ErrStaleSchema if table already exists but is
// missing one or more columns the current schema expects. A table that
// doesn't exist yet (len(cols) == 0) is not stale — Open's subsequent
// `CREATE TABLE IF NOT EXISTS` self-heals that case, which is how a
// pre-existing project picks up the users table transparently.
func checkStaleSchema(conn *sql.DB, table string) error {
	cols, err := tableColumns(context.Background(), conn, table)
	if err != nil {
		return fmt.Errorf("inspecting schema: %w", err)
	}
	if len(cols) == 0 {
		return nil
	}

	expected, err := expectedColumns(table)
	if err != nil {
		return fmt.Errorf("computing expected schema: %w", err)
	}
	if missing := missingColumns(cols, expected); len(missing) > 0 {
		return fmt.Errorf("%w: %s missing columns %s", ErrStaleSchema, table, strings.Join(missing, ", "))
	}
	return nil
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
	for _, table := range schemaTables {
		if _, err := conn.ExecContext(ctx, "DROP TABLE IF EXISTS "+table); err != nil {
			conn.Close()
			return nil, fmt.Errorf("dropping stale schema: %w", err)
		}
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
	expectedColumnsOnce    sync.Once
	expectedColumnsByTable map[string]map[string]bool
	expectedColumnsErr     error
)

// expectedColumns returns the columns table should have, derived by
// applying schema to a scratch in-memory database rather than
// hand-maintaining a second column list — the whole point of #17/ADR-0005
// is that a schema change and its staleness check must not be able to
// drift apart.
func expectedColumns(table string) (map[string]bool, error) {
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
		expectedColumnsByTable = make(map[string]map[string]bool, len(schemaTables))
		for _, t := range schemaTables {
			cols, err := tableColumns(context.Background(), conn, t)
			if err != nil {
				expectedColumnsErr = err
				return
			}
			expectedColumnsByTable[t] = cols
		}
	})
	if expectedColumnsErr != nil {
		return nil, expectedColumnsErr
	}
	return expectedColumnsByTable[table], nil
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
	rows, err := s.queries.ListTasksByLane(context.Background(), toNonNullString(lane))
	if err != nil {
		return nil, err
	}
	return fromRows(rows), nil
}

func (s *SQLiteStore) QueryByBoard(board string) ([]*task.Task, error) {
	rows, err := s.queries.ListTasksByBoard(context.Background(), toNonNullString(board))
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

func (s *SQLiteStore) Unblocked(completed []boards.LaneRef) ([]*task.Task, error) {
	ctx := context.Background()

	allTasks, err := s.queries.ListTasks(ctx)
	if err != nil {
		return nil, err
	}

	completedSet := make(map[boards.LaneRef]bool, len(completed))
	for _, bl := range completed {
		completedSet[bl] = true
	}

	// Which tasks sit in a completed lane of their own board. A task with
	// no board or no lane is never complete, and a dependency naming no
	// task is absent from the map, so not complete either.
	isComplete := make(map[string]bool)
	for _, t := range allTasks {
		bl := boards.LaneRef{Board: nullStr(t.Board), Lane: nullStr(t.Lane)}
		isComplete[t.Name] = bl.Board != "" && bl.Lane != "" && completedSet[bl]
	}

	var result []*task.Task
	for _, t := range allTasks {
		allDone := true
		for _, dep := range splitCSV(nullStr(t.DependsOn)) {
			if !isComplete[dep] {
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

func (s *SQLiteStore) Unassigned(existing []boards.LaneRef) ([]*task.Task, error) {
	allTasks, err := s.queries.ListTasks(context.Background())
	if err != nil {
		return nil, err
	}

	existingSet := make(map[boards.LaneRef]bool, len(existing))
	for _, bl := range existing {
		existingSet[bl] = true
	}

	var result []*task.Task
	for _, t := range allTasks {
		bl := boards.LaneRef{Board: nullStr(t.Board), Lane: nullStr(t.Lane)}
		if bl.Board == "" || bl.Lane == "" || !existingSet[bl] {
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

// SQLiteUserStore implements store.UserStore using SQLite. It is a distinct
// Go type from SQLiteStore — both interfaces name their methods (Build,
// Upsert, ...) the same way for symmetry, which a single type can't
// implement twice with different signatures — but UserStore shares
// SQLiteStore's connection and *db.Queries rather than opening a second
// one, per docs/adr/0020-user-sqlite-store.md. Obtain one via
// SQLiteStore.UserStore().
type SQLiteUserStore struct {
	conn    *sql.DB
	queries *db.Queries
}

// UserStore returns a store.UserStore view over s's connection.
func (s *SQLiteStore) UserStore() *SQLiteUserStore {
	return &SQLiteUserStore{conn: s.conn, queries: s.queries}
}

// Close releases the shared connection. Commands that already hold the
// owning SQLiteStore should close that instead and leave this as a no-op
// call site, since closing is idempotent on *sql.DB.
func (s *SQLiteUserStore) Close() error {
	return s.conn.Close()
}

func (s *SQLiteUserStore) Build(users []*user.User) error {
	ctx := context.Background()

	tx, err := s.conn.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx: %w", err)
	}
	defer tx.Rollback()

	qtx := s.queries.WithTx(tx)

	if err := qtx.DeleteAllUsers(ctx); err != nil {
		return fmt.Errorf("delete all: %w", err)
	}

	for _, u := range users {
		if err := qtx.UpsertUser(ctx, toUpsertUserParams(u)); err != nil {
			return fmt.Errorf("inserting %s: %w", u.Name, err)
		}
	}

	return tx.Commit()
}

func (s *SQLiteUserStore) Upsert(u *user.User) error {
	return s.queries.UpsertUser(context.Background(), toUpsertUserParams(u))
}

func (s *SQLiteUserStore) QueryAll() ([]*user.User, error) {
	rows, err := s.queries.ListUsers(context.Background())
	if err != nil {
		return nil, err
	}
	return fromUserRows(rows), nil
}

func (s *SQLiteUserStore) QueryByName(name string) (*user.User, error) {
	row, err := s.queries.GetUserByName(context.Background(), name)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("user %q not found", name)
		}
		return nil, err
	}
	return fromUserRow(row), nil
}

func (s *SQLiteUserStore) Delete(name string) error {
	_, err := s.conn.ExecContext(context.Background(),
		"DELETE FROM users WHERE name = ?", name)
	return err
}

// --- conversion helpers ---

func toUpsertParams(t *task.Task) db.UpsertTaskParams {
	return db.UpsertTaskParams{
		Name:        t.Name,
		Lane:        toNonNullString(t.Lane),
		Board:       toNonNullString(t.Board),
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
		Lane:        nullStr(row.Lane),
		Board:       nullStr(row.Board),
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

// toUpsertUserParams stores u.Dir, not u.FilePath: per
// docs/adr/0020-user-sqlite-store.md, a User's directory (not user.md
// specifically) is its identity/bundle boundary and the path more code
// needs directly.
func toUpsertUserParams(u *user.User) db.UpsertUserParams {
	return db.UpsertUserParams{
		Name:        u.Name,
		Kind:        u.Kind,
		Description: toNullString(u.Description),
		CreatedAt:   toNullString(u.CreatedAt),
		CreatedBy:   toNullString(u.CreatedBy),
		DirPath:     u.Dir,
	}
}

// fromUserRow derives FilePath by joining "user.md" onto the stored
// directory path — the less common direction to need, but trivial from the
// bundle boundary the row actually stores.
func fromUserRow(row db.User) *user.User {
	return &user.User{
		Name:        row.Name,
		Kind:        row.Kind,
		Description: nullStr(row.Description),
		CreatedAt:   nullStr(row.CreatedAt),
		CreatedBy:   nullStr(row.CreatedBy),
		Dir:         row.DirPath,
		FilePath:    filepath.Join(row.DirPath, user.FileName),
	}
}

func fromUserRows(rows []db.User) []*user.User {
	result := make([]*user.User, len(rows))
	for i, row := range rows {
		result[i] = fromUserRow(row)
	}
	return result
}

func toNullString(s string) sql.NullString {
	if s == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: s, Valid: true}
}

// toNonNullString stores s as-is, the empty string included. board and lane use it
// rather than toNullString: both are unconstrained text columns, and keeping
// "unset" as an empty string rather than NULL lets the equality filters (QueryByBoard,
// QueryByLane) match unset values the same way they match any other.
func toNonNullString(s string) sql.NullString {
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
