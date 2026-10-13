package server

import (
	"encoding/json"
	"net/http"
	"os"
	"path/filepath"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/store/sqlite"
)

// writeConfig writes taipir.toml content at path and pins its modtime to at,
// so reload tests control mtime ordering explicitly rather than relying on
// filesystem timestamp resolution (which can be too coarse, or too fast a
// clock, to reliably produce two distinct mtimes back-to-back).
func writeConfig(t *testing.T, path, content string, at time.Time) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Chtimes(path, at, at); err != nil {
		t.Fatalf("Chtimes: %v", err)
	}
}

// newReloadServer builds a Server backed by a real taipir.toml at
// <dir>/taipir.toml (written with the given initial content and modtime),
// wired with a ConfigSource whose Reload mirrors what cmd's configReloader
// does (config.Load + Resolve, no CLI overrides — those are covered
// separately in cmd/root_test.go).
func newReloadServer(t *testing.T, dir, initialTOML string, at time.Time) (*Server, string) {
	t.Helper()
	configPath := filepath.Join(dir, "taipir.toml")
	writeConfig(t, configPath, initialTOML, at)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	cfg.Resolve(dir)

	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	reload := func() (*config.Config, error) {
		c, err := config.Load(dir)
		if err != nil {
			return nil, err
		}
		c.Resolve(dir)
		return c, nil
	}

	return New(cfg, s, s.UserStore(), ConfigSource{Path: configPath, Reload: reload}), configPath
}

func getProjectTitle(t *testing.T, srv *Server) string {
	t.Helper()
	w := do(t, srv, http.MethodGet, "/api/project", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/project status = %d, want 200", w.Code)
	}
	var body projectResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return body.Title
}

func getBoards(t *testing.T, srv *Server) []boardResponse {
	t.Helper()
	w := do(t, srv, http.MethodGet, "/api/boards", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/boards status = %d, want 200", w.Code)
	}
	var boards []boardResponse
	if err := json.Unmarshal(w.Body.Bytes(), &boards); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return boards
}

func TestConfigReload_Title(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `title = "Before"`, base)

	if got := getProjectTitle(t, srv); got != "Before" {
		t.Fatalf("Title = %q, want %q", got, "Before")
	}

	writeConfig(t, configPath, `title = "After"`, base.Add(time.Second))

	if got := getProjectTitle(t, srv); got != "After" {
		t.Errorf("Title after reload = %q, want %q", got, "After")
	}
}

// boards_dir still hot-reloads: after the edit, boards are read from the
// new directory.
func TestConfigReload_BoardsDir(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	writeBoardFile(t, filepath.Join(dir, "boards-a", "alpha"), "todo.md", "")
	writeBoardFile(t, filepath.Join(dir, "boards-b", "beta"), "todo.md", "")
	srv, configPath := newReloadServer(t, dir, `boards_dir = "boards-a"`, base)

	if got := getBoards(t, srv); len(got) != 1 || got[0].Name != "alpha" {
		t.Fatalf("boards before = %v, want just alpha", got)
	}

	writeConfig(t, configPath, `boards_dir = "boards-b"`, base.Add(time.Second))

	if got := getBoards(t, srv); len(got) != 1 || got[0].Name != "beta" {
		t.Errorf("boards after reload = %v, want just beta", got)
	}
}

// A board added under boards_dir shows up without taipir.toml changing at
// all: the reload machinery is not involved.
func TestConfigReload_BoardAddedWithoutConfigChange(t *testing.T) {
	dir := t.TempDir()
	srv, _ := newReloadServer(t, dir, `title = "Unchanged"`, time.Now())

	if got := getBoards(t, srv); len(got) != 0 {
		t.Fatalf("boards before = %v, want none", got)
	}

	writeBoardFile(t, filepath.Join(dir, "boards", "proja"), "todo.md", "")

	if got := getBoards(t, srv); len(got) != 1 || got[0].Name != "proja" {
		t.Errorf("boards after mkdir = %v, want just proja", got)
	}
}

// A taipir.toml edited to carry a legacy key fails to load, so the server
// keeps its last-good config like any other bad edit.
func TestConfigReload_LegacyKey_KeepsLastGood(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `title = "Good"`, base)

	writeConfig(t, configPath, "title = \"Bad\"\nlanes = [\"todo\"]", base.Add(time.Second))

	if got := getProjectTitle(t, srv); got != "Good" {
		t.Errorf("Title after legacy edit = %q, want last-good %q", got, "Good")
	}
}

func TestConfigReload_TasksDir(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `tasks_dir = "tasks-a"`, base)

	writeConfig(t, configPath, `tasks_dir = "tasks-b"`, base.Add(time.Second))

	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"t1","lane":"backlog"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/tasks status = %d, body = %s", w.Code, w.Body.String())
	}

	if _, err := os.Stat(filepath.Join(dir, "tasks-b", "t1.md")); err != nil {
		t.Errorf("expected task written under tasks-b after reload: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tasks-a", "t1.md")); err == nil {
		t.Error("task was written under the stale tasks-a directory")
	}
}

func TestConfigReload_UsersDir(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `users_dir = "users-a"`, base)

	writeConfig(t, configPath, `users_dir = "users-b"`, base.Add(time.Second))

	w := do(t, srv, http.MethodPost, "/api/users", `{"name":"alice","kind":"human"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/users status = %d, body = %s", w.Code, w.Body.String())
	}

	if _, err := os.Stat(filepath.Join(dir, "users-b", "alice")); err != nil {
		t.Errorf("expected user written under users-b after reload: %v", err)
	}
}

// TestConfigReload_OverrideSurvivesReload confirms that a CLI-flag override
// (--tasks-dir, in cmd's configReloader) keeps winning over the file across
// reloads, observed the same way a real client would: a task created after
// the file changed still lands in the overridden directory, not whatever
// the file now says. Reload here mimics configReloader.Load with a fixed
// tasksDirOverride, since ConfigSource.Reload is the one seam cmd's
// override logic and the Server's reload path actually share.
func TestConfigReload_OverrideSurvivesReload(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	configPath := filepath.Join(dir, "taipir.toml")
	writeConfig(t, configPath, `tasks_dir = "tasks-a"`, base)

	overrideDir := filepath.Join(dir, "override-tasks")
	reload := func() (*config.Config, error) {
		c, err := config.Load(dir)
		if err != nil {
			return nil, err
		}
		c.TasksDir = overrideDir // mirrors configReloader re-applying --tasks-dir
		c.Resolve(dir)
		return c, nil
	}

	cfg, err := reload()
	if err != nil {
		t.Fatalf("initial reload(): %v", err)
	}

	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	srv := New(cfg, s, s.UserStore(), ConfigSource{Path: configPath, Reload: reload})

	writeConfig(t, configPath, `tasks_dir = "tasks-b"`, base.Add(time.Second))

	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"t1","lane":"backlog"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/tasks status = %d, body = %s", w.Code, w.Body.String())
	}

	if _, err := os.Stat(filepath.Join(overrideDir, "t1.md")); err != nil {
		t.Errorf("expected task written under the override dir after reload: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "tasks-b", "t1.md")); err == nil {
		t.Error("task was written under the file's tasks-b instead of the override")
	}
}

// TestConfigReload_DBPathExcluded confirms a db_path edit has no live
// effect: the store the Server was constructed with keeps serving data
// written before the edit, proving reload never touches the store.
func TestConfigReload_DBPathExcluded(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `db_path = ".taipir/index.db"`, base)

	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"t1","lane":"backlog"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("POST /api/tasks status = %d, body = %s", w.Code, w.Body.String())
	}

	writeConfig(t, configPath, `db_path = "elsewhere/index.db"`, base.Add(time.Second))

	w = do(t, srv, http.MethodGet, "/api/tasks/t1", "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET /api/tasks/t1 after db_path edit status = %d, want 200 (store should be unaffected)", w.Code)
	}
}

func TestConfigReload_InvalidTOML_KeepsLastGood(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `title = "Good"`, base)

	writeConfig(t, configPath, `title = [not valid toml`, base.Add(time.Second))

	if got := getProjectTitle(t, srv); got != "Good" {
		t.Errorf("Title after invalid reload = %q, want last-good %q", got, "Good")
	}
}

func TestConfigReload_RecoversAfterFix(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `title = "Good"`, base)

	writeConfig(t, configPath, `title = [not valid toml`, base.Add(time.Second))
	if got := getProjectTitle(t, srv); got != "Good" {
		t.Fatalf("Title after invalid reload = %q, want %q", got, "Good")
	}

	writeConfig(t, configPath, `title = "Fixed"`, base.Add(2*time.Second))
	if got := getProjectTitle(t, srv); got != "Fixed" {
		t.Errorf("Title after fix = %q, want %q", got, "Fixed")
	}
}

// TestConfigReload_SkipsWhenUnchanged confirms the server doesn't re-parse
// taipir.toml on every request — only when its mtime has actually advanced.
func TestConfigReload_SkipsWhenUnchanged(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	configPath := filepath.Join(dir, "taipir.toml")
	writeConfig(t, configPath, `title = "Same"`, base)

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	cfg.Resolve(dir)

	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	var reloadCount atomic.Int32
	reload := func() (*config.Config, error) {
		reloadCount.Add(1)
		c, err := config.Load(dir)
		if err != nil {
			return nil, err
		}
		c.Resolve(dir)
		return c, nil
	}

	srv := New(cfg, s, s.UserStore(), ConfigSource{Path: configPath, Reload: reload})

	for range 5 {
		do(t, srv, http.MethodGet, "/api/project", "")
	}

	if n := reloadCount.Load(); n != 0 {
		t.Errorf("Reload called %d times with an unchanged file, want 0", n)
	}
}

// TestConfigReload_ConcurrentRequests exercises the reload path under
// concurrent traffic; run with -race to catch a torn read of the atomically
// swapped config.
func TestConfigReload_ConcurrentRequests(t *testing.T) {
	dir := t.TempDir()
	base := time.Now()
	srv, configPath := newReloadServer(t, dir, `title = "Start"`, base)

	var wg sync.WaitGroup
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			do(t, srv, http.MethodGet, "/api/project", "")
		}()
	}
	writeConfig(t, configPath, `title = "Changed"`, base.Add(time.Second))
	for range 20 {
		wg.Add(1)
		go func() {
			defer wg.Done()
			do(t, srv, http.MethodGet, "/api/project", "")
		}()
	}
	wg.Wait()

	if got := getProjectTitle(t, srv); got != "Changed" {
		t.Errorf("Title after concurrent requests = %q, want %q", got, "Changed")
	}
}

// TestConfigReload_ZeroValueDisablesReload confirms the documented escape
// hatch: an empty ConfigSource never stats or reloads, so passing it (as
// every other pkg/server test's helper does) is safe even when a real
// taipir.toml exists on disk.
func TestConfigReload_ZeroValueDisablesReload(t *testing.T) {
	dir := t.TempDir()
	configPath := filepath.Join(dir, "taipir.toml")
	writeConfig(t, configPath, `title = "OnDisk"`, time.Now())

	cfg, err := config.Load(dir)
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}
	cfg.Resolve(dir)
	cfg.Title = "InMemory"

	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })

	srv := New(cfg, s, s.UserStore(), ConfigSource{})

	writeConfig(t, configPath, `title = "OnDiskChanged"`, time.Now().Add(time.Second))

	if got := getProjectTitle(t, srv); got != "InMemory" {
		t.Errorf("Title = %q, want %q (reload should be disabled)", got, "InMemory")
	}
}
