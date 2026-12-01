package server

import (
	"bytes"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"srmullen/taipir/pkg/config"
	"srmullen/taipir/pkg/store/sqlite"
	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"
)

func newTestServer(t *testing.T) (*Server, string) {
	t.Helper()
	dir := t.TempDir()
	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	cfg := &config.Config{
		TasksDir:  dir,
		BoardsDir: t.TempDir(),
		UsersDir:  filepath.Join(dir, "users"),
		DBPath:    ":memory:",
	}
	return New(cfg, s, s.UserStore(), ConfigSource{}), dir
}

// newTestServerWithBoard is like newTestServer but its boards_dir holds a
// "proja" board: prefix PROJA, lanes triage then shipped (completed). dir is
// tasks_dir; boardDir is the board's own directory, for tests that add to it.
func newTestServerWithBoard(t *testing.T) (srv *Server, dir string, boardDir string) {
	t.Helper()
	srv, dir = newTestServer(t)
	boardDir = filepath.Join(srv.config().BoardsDir, "proja")
	writeBoardFile(t, boardDir, "board.md", "---\nprefix: PROJA\ndescription: Project A\n---\n")
	writeBoardFile(t, boardDir, "triage.md", "---\norder: 1\n---\n")
	writeBoardFile(t, boardDir, "shipped.md", "---\norder: 2\ncompleted: true\n---\n")
	return srv, dir, boardDir
}

// writeBoardFile writes <boardDir>/<rel>, creating the board directory (and
// a lane directory, for the <lane>/lane.md form) the way a project owner
// does by hand.
func writeBoardFile(t *testing.T, boardDir, rel, content string) {
	t.Helper()
	p := filepath.Join(boardDir, rel)
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(p, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func do(t *testing.T, srv *Server, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	var bodyReader *strings.Reader
	if body != "" {
		bodyReader = strings.NewReader(body)
	} else {
		bodyReader = strings.NewReader("")
	}
	req := httptest.NewRequest(method, path, bodyReader)
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	w := httptest.NewRecorder()
	srv.ServeHTTP(w, req)
	return w
}

// seedTask writes a task file and upserts it into the store.
func seedTask(t *testing.T, srv *Server, dir string, tk *task.Task) {
	t.Helper()
	tk.FilePath = filepath.Join(dir, tk.Name+".md")
	if err := os.WriteFile(tk.FilePath, []byte(task.Format(*tk)), 0644); err != nil {
		t.Fatalf("seedTask WriteFile: %v", err)
	}
	if err := srv.store.Upsert(tk); err != nil {
		t.Fatalf("seedTask Upsert: %v", err)
	}
}

// seedUser writes a user.md file under usersDir/<name>/ and upserts it into
// the store, mirroring seedTask.
func seedUser(t *testing.T, srv *Server, usersDir string, u *user.User) {
	t.Helper()
	dir := filepath.Join(usersDir, u.Name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("seedUser MkdirAll: %v", err)
	}
	u.Dir = dir
	u.FilePath = filepath.Join(dir, user.FileName)
	if err := os.WriteFile(u.FilePath, []byte(user.Format(*u)), 0644); err != nil {
		t.Fatalf("seedUser WriteFile: %v", err)
	}
	if err := srv.userStore.Upsert(u); err != nil {
		t.Fatalf("seedUser Upsert: %v", err)
	}
}

// --- GET /health ---

func TestHandleHealth(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/health", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string]bool
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if !body["ok"] {
		t.Error(`expected {"ok":true}`)
	}
}

// --- GET /api/project ---

func TestHandleGetProject_unset(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/project", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body projectResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Title != "" {
		t.Errorf("Title = %q, want empty when taipir.toml has no title", body.Title)
	}
}

func TestHandleGetProject_set(t *testing.T) {
	dir := t.TempDir()
	s, err := sqlite.Open(":memory:")
	if err != nil {
		t.Fatalf("sqlite.Open: %v", err)
	}
	t.Cleanup(func() { s.Close() })
	cfg := &config.Config{
		Title:     "Acme",
		TasksDir:  dir,
		BoardsDir: filepath.Join(dir, "boards"),
		UsersDir:  filepath.Join(dir, "users"),
		DBPath:    ":memory:",
	}
	srv := New(cfg, s, s.UserStore(), ConfigSource{})

	w := do(t, srv, http.MethodGet, "/api/project", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body projectResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Title != "Acme" {
		t.Errorf("Title = %q, want %q", body.Title, "Acme")
	}
}

// --- GET /api/boards ---

// getJSON decodes a GET response into generic JSON, so a test asserts on
// the wire shape (field names, nulls) rather than on the server's own types.
func getJSON(t *testing.T, srv *Server, path string) any {
	t.Helper()
	w := do(t, srv, http.MethodGet, path, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200; body: %s", path, w.Code, w.Body.String())
	}
	var v any
	if err := json.Unmarshal(w.Body.Bytes(), &v); err != nil {
		t.Fatalf("decode: %v", err)
	}
	return v
}

func TestHandleGetBoards_noBoards(t *testing.T) {
	srv, _ := newTestServer(t)

	if got := getJSON(t, srv, "/api/boards"); !reflect.DeepEqual(got, []any{}) {
		t.Errorf("boards = %v, want an empty list (no default board)", got)
	}
}

func TestHandleGetBoards_missingBoardsDir(t *testing.T) {
	srv, dir := newTestServer(t)
	srv.config().BoardsDir = filepath.Join(dir, "no-such-dir")

	if got := getJSON(t, srv, "/api/boards"); !reflect.DeepEqual(got, []any{}) {
		t.Errorf("boards = %v, want an empty list", got)
	}
}

func TestHandleGetBoards_shape(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)
	// A lane with no order sorts after the ordered ones and reports null.
	writeBoardFile(t, boardDir, "icebox/lane.md", "Parked work.\n")
	// A second board with no board.md: its prefix is its directory name.
	writeBoardFile(t, filepath.Join(filepath.Dir(boardDir), "ops"), "todo.md", "")

	want := []any{
		map[string]any{"name": "ops", "prefix": "ops", "description": "", "lanes": []any{
			map[string]any{"name": "todo", "order": nil, "completed": false},
		}},
		map[string]any{"name": "proja", "prefix": "PROJA", "description": "Project A", "lanes": []any{
			map[string]any{"name": "triage", "order": float64(1), "completed": false},
			map[string]any{"name": "shipped", "order": float64(2), "completed": true},
			map[string]any{"name": "icebox", "order": nil, "completed": false},
		}},
	}
	if got := getJSON(t, srv, "/api/boards"); !reflect.DeepEqual(got, want) {
		t.Errorf("boards =\n %v\nwant\n %v", got, want)
	}
}

func TestHandleGetBoards_boardWithNoLanes(t *testing.T) {
	srv, _ := newTestServer(t)
	if err := os.MkdirAll(filepath.Join(srv.config().BoardsDir, "empty"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	want := []any{map[string]any{"name": "empty", "prefix": "empty", "description": "", "lanes": []any{}}}
	if got := getJSON(t, srv, "/api/boards"); !reflect.DeepEqual(got, want) {
		t.Errorf("boards = %v, want %v", got, want)
	}
}

// Boards and lanes are read from disk on each request: no restart, and no
// taipir.toml reload (this server has hot reload disabled).
func TestHandleGetBoards_picksUpFilesystemChanges(t *testing.T) {
	srv, _, boardDir := newTestServerWithBoard(t)
	boardsDir := filepath.Dir(boardDir)
	laneNames := func(board string) []string {
		t.Helper()
		for _, b := range getBoards(t, srv) {
			if b.Name == board {
				names := []string{}
				for _, l := range b.Lanes {
					names = append(names, l.Name)
				}
				return names
			}
		}
		return nil
	}

	// A new board directory.
	writeBoardFile(t, filepath.Join(boardsDir, "ops"), "todo.md", "")
	if got := laneNames("ops"); !reflect.DeepEqual(got, []string{"todo"}) {
		t.Errorf("ops lanes after adding the board = %v, want [todo]", got)
	}

	// A new Lane file on an existing board.
	writeBoardFile(t, boardDir, "review.md", "")
	if got := laneNames("proja"); !reflect.DeepEqual(got, []string{"triage", "shipped", "review"}) {
		t.Errorf("proja lanes after adding review = %v", got)
	}

	// An edited Lane file: order and completed.
	writeBoardFile(t, boardDir, "review.md", "---\norder: 0\ncompleted: true\n---\n")
	if got := laneNames("proja"); !reflect.DeepEqual(got, []string{"review", "triage", "shipped"}) {
		t.Errorf("proja lanes after reordering review = %v", got)
	}
	for _, b := range getBoards(t, srv) {
		if b.Name == "proja" && !b.Lanes[0].Completed {
			t.Errorf("review completed = false after edit, want true")
		}
	}

	// A removed Lane file, then a removed board.
	if err := os.Remove(filepath.Join(boardDir, "review.md")); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := laneNames("proja"); !reflect.DeepEqual(got, []string{"triage", "shipped"}) {
		t.Errorf("proja lanes after removing review = %v", got)
	}
	if err := os.RemoveAll(filepath.Join(boardsDir, "ops")); err != nil {
		t.Fatalf("RemoveAll: %v", err)
	}
	if got := getBoards(t, srv); len(got) != 1 || got[0].Name != "proja" {
		t.Errorf("boards after removing ops = %v, want just proja", got)
	}
}

// --- GET /api/tasks ---

func TestHandleListTasks_empty(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/tasks", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["tasks"] == nil || len(body["tasks"]) != 0 {
		t.Errorf("expected empty tasks array, got %v", body["tasks"])
	}
}

func TestHandleListTasks_returnsAll(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "alpha", Lane: "backlog"})
	seedTask(t, srv, dir, &task.Task{Name: "beta", Lane: "done"})

	w := do(t, srv, http.MethodGet, "/api/tasks", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 2 {
		t.Errorf("want 2 tasks, got %d", len(body["tasks"]))
	}
}

func TestHandleListTasks_filterByLane(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "alpha", Lane: "backlog"})
	seedTask(t, srv, dir, &task.Task{Name: "beta", Lane: "done"})

	w := do(t, srv, http.MethodGet, "/api/tasks?lane=backlog", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Name != "alpha" {
		t.Errorf("want 1 backlog task, got %v", body["tasks"])
	}
}

func TestHandleListTasks_filterByStatus(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "alpha", Lane: "backlog", Status: "blocked"})
	seedTask(t, srv, dir, &task.Task{Name: "beta", Lane: "backlog", Status: ""})

	w := do(t, srv, http.MethodGet, "/api/tasks?status=blocked", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Name != "alpha" {
		t.Errorf("want 1 blocked task, got %v", body["tasks"])
	}
}

func TestHandleListTasks_filterByAssigned(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "alpha", Lane: "backlog", AssignedTo: "agent-1"})
	seedTask(t, srv, dir, &task.Task{Name: "beta", Lane: "backlog", AssignedTo: "agent-2"})

	w := do(t, srv, http.MethodGet, "/api/tasks?assigned=agent-1", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Name != "alpha" {
		t.Errorf("want 1 task assigned to agent-1, got %v", body["tasks"])
	}
}

// --- GET /api/tasks/{name} ---

func TestHandleGetTask_found(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "my-task", Lane: "todo"})

	w := do(t, srv, http.MethodGet, "/api/tasks/my-task", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var tr TaskResponse
	json.Unmarshal(w.Body.Bytes(), &tr)
	if tr.Name != "my-task" {
		t.Errorf("name = %q, want %q", tr.Name, "my-task")
	}
}

func TestHandleGetTask_returnsBody(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "my-task", Lane: "todo", BodyMD: "# Hello\n\nBody text."})

	w := do(t, srv, http.MethodGet, "/api/tasks/my-task", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var tr TaskResponse
	json.Unmarshal(w.Body.Bytes(), &tr)
	// SQLite doesn't store BodyMD (ADR-0001), so this must come from a
	// file re-read; Format/Parse round-tripping a body that doesn't
	// already start with "\n" adds one back as the frontmatter separator
	// (see pkg/task/task_test.go), hence Contains rather than equality.
	if !strings.Contains(tr.Body, "# Hello\n\nBody text.") {
		t.Errorf("body = %q, want it to contain %q", tr.Body, "# Hello\n\nBody text.")
	}
}

func TestHandleGetTask_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/tasks/nope", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// --- POST /api/tasks ---

func TestHandleCreateTask_success(t *testing.T) {
	srv, dir := newTestServer(t)
	body := `{"name":"new-task","lane":"backlog","description":"hello"}`
	w := do(t, srv, http.MethodPost, "/api/tasks", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var tr TaskResponse
	json.Unmarshal(w.Body.Bytes(), &tr)
	if tr.Name != "new-task" {
		t.Errorf("name = %q, want new-task", tr.Name)
	}
	if _, err := os.Stat(filepath.Join(dir, "new-task.md")); err != nil {
		t.Errorf("expected file on disk: %v", err)
	}
}

func TestHandleCreateTask_missingName(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/tasks", `{"lane":"backlog"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

// readTaskFile returns the contents of the task file for name in tasksDir,
// where every task lives regardless of its board.
func readTaskFile(t *testing.T, tasksDir, name string) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(tasksDir, name+".md"))
	if err != nil {
		t.Fatalf("reading task file for %q in tasks_dir: %v", name, err)
	}
	return string(data)
}

// getTask fetches name through GET /api/tasks/{name}.
func getTask(t *testing.T, srv *Server, name string) TaskResponse {
	t.Helper()
	w := do(t, srv, http.MethodGet, "/api/tasks/"+name, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200, body: %s", name, w.Code, w.Body.String())
	}
	var tr TaskResponse
	if err := json.Unmarshal(w.Body.Bytes(), &tr); err != nil {
		t.Fatalf("GET %s: unmarshal: %v", name, err)
	}
	return tr
}

func TestHandleCreateTask_withoutBoardOrLane(t *testing.T) {
	srv, dir := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"x"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body: %s", w.Code, w.Body.String())
	}

	if content := readTaskFile(t, dir, "x"); strings.Contains(content, "lane:") || strings.Contains(content, "board:") {
		t.Errorf("expected no board or lane in the task file:\n%s", content)
	}
	if got := getTask(t, srv, "x"); got.Board != "" || got.Lane != "" {
		t.Errorf("board=%q lane=%q, want both empty", got.Board, got.Lane)
	}
}

func TestHandleCreateTask_unknownLaneAccepted(t *testing.T) {
	srv, dir := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"x","lane":"fantasy"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body: %s", w.Code, w.Body.String())
	}
	if content := readTaskFile(t, dir, "x"); !strings.Contains(content, "lane: fantasy\n") {
		t.Errorf("expected the unknown lane recorded as given:\n%s", content)
	}
}

func TestHandleCreateTask_invalidJSON(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleCreateTask_conflict(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "exists", Lane: "backlog"})

	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"exists","lane":"backlog"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", w.Code)
	}
	if want := `task \"exists\" already exists`; !strings.Contains(w.Body.String(), want) {
		t.Errorf("body = %s, want it to contain %q", w.Body.String(), want)
	}
}

// --- PUT /api/tasks/{name} ---

func TestHandleUpdateTask_success(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "t1", Lane: "backlog"})

	body := `{"name":"t1","lane":"in-progress","description":"updated"}`
	w := do(t, srv, http.MethodPut, "/api/tasks/t1", body)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var tr TaskResponse
	json.Unmarshal(w.Body.Bytes(), &tr)
	if tr.Lane != "in-progress" {
		t.Errorf("lane = %q, want in-progress", tr.Lane)
	}
}

func TestHandleUpdateTask_nameMismatch(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "t1", Lane: "backlog"})

	body := `{"name":"other","lane":"backlog"}`
	w := do(t, srv, http.MethodPut, "/api/tasks/t1", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleUpdateTask_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	body := `{"name":"ghost","lane":"backlog"}`
	w := do(t, srv, http.MethodPut, "/api/tasks/ghost", body)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHandleUpdateTask_invalidJSON(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "t1", Lane: "backlog"})

	w := do(t, srv, http.MethodPut, "/api/tasks/t1", `{"name":`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleUpdateTask_withoutLane(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "t1", Lane: "backlog"})

	w := do(t, srv, http.MethodPut, "/api/tasks/t1", `{"name":"t1","lane":""}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if content := readTaskFile(t, dir, "t1"); strings.Contains(content, "lane:") {
		t.Errorf("expected the lane to be gone from the task file:\n%s", content)
	}
	if got := getTask(t, srv, "t1"); got.Lane != "" {
		t.Errorf("lane = %q, want empty", got.Lane)
	}
}

func TestHandleUpdateTask_unknownBoardAndLaneAccepted(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "t1", Lane: "backlog"})

	w := do(t, srv, http.MethodPut, "/api/tasks/t1", `{"name":"t1","board":"ghost","lane":"fantasy"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	content := readTaskFile(t, dir, "t1")
	for _, want := range []string{"board: ghost\n", "lane: fantasy\n"} {
		if !strings.Contains(content, want) {
			t.Errorf("task file missing %q:\n%s", want, content)
		}
	}
	if got := getTask(t, srv, "t1"); got.Board != "ghost" || got.Lane != "fantasy" {
		t.Errorf("board=%q lane=%q, want board=ghost lane=fantasy", got.Board, got.Lane)
	}
}

// --- PATCH /api/tasks/{name} ---

func TestHandlePatchTask_success(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Lane: "backlog", Description: "orig"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"lane":"todo"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var tr TaskResponse
	json.Unmarshal(w.Body.Bytes(), &tr)
	if tr.Lane != "todo" {
		t.Errorf("lane = %q, want todo", tr.Lane)
	}
	if tr.Description != "orig" {
		t.Errorf("description = %q, want orig (should be preserved)", tr.Description)
	}
}

func TestHandlePatchTask_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPatch, "/api/tasks/ghost", `{"lane":"todo"}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHandlePatchTask_invalidJSON(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Lane: "backlog"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"lane":`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandlePatchTask_unknownBoardAndLaneAccepted(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Lane: "backlog"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"board":"ghost","lane":"fantasy"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if got := getTask(t, srv, "p1"); got.Board != "ghost" || got.Lane != "fantasy" {
		t.Errorf("board=%q lane=%q, want board=ghost lane=fantasy", got.Board, got.Lane)
	}
}

func TestHandlePatchTask_changingBoardLeavesLaneUntouched(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Board: "proja", Lane: "triage"})

	for _, board := range []string{"elsewhere", ""} {
		w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"board":"`+board+`"}`)
		if w.Code != http.StatusOK {
			t.Fatalf("board %q: status = %d, want 200, body: %s", board, w.Code, w.Body.String())
		}
		if got := getTask(t, srv, "p1"); got.Board != board || got.Lane != "triage" {
			t.Errorf("board=%q lane=%q, want board=%q lane=triage", got.Board, got.Lane, board)
		}
	}

	content := readTaskFile(t, dir, "p1")
	if strings.Contains(content, "board:") || !strings.Contains(content, "lane: triage\n") {
		t.Errorf("expected the board cleared and the lane kept in the task file:\n%s", content)
	}
}

func TestHandlePatchTask_clearsLane(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Board: "proja", Lane: "triage"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"lane":""}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if got := getTask(t, srv, "p1"); got.Board != "proja" || got.Lane != "" {
		t.Errorf("board=%q lane=%q, want board=proja and no lane", got.Board, got.Lane)
	}
	content := readTaskFile(t, dir, "p1")
	if strings.Contains(content, "lane:") || !strings.Contains(content, "board: proja\n") {
		t.Errorf("expected the lane cleared and the board kept in the task file:\n%s", content)
	}

	listed := do(t, srv, http.MethodGet, "/api/tasks?board=proja", "")
	var body map[string][]TaskResponse
	json.Unmarshal(listed.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Lane != "" {
		t.Errorf("expected the lane-less task still listed on its board, got %v", body["tasks"])
	}
}

// listedNames returns the names of the tasks GET path lists.
func listedNames(t *testing.T, srv *Server, path string) []string {
	t.Helper()
	w := do(t, srv, http.MethodGet, path, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s: status = %d, want 200, body: %s", path, w.Code, w.Body.String())
	}
	var body map[string][]TaskResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	names := []string{}
	for _, tr := range body["tasks"] {
		names = append(names, tr.Name)
	}
	return names
}

func TestHandlePatchTask_clearsBoard(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Board: "proja", Lane: "triage"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"board":""}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	var resp TaskResponse
	if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
		t.Fatalf("decoding response: %v", err)
	}
	if resp.Board != "" || resp.Lane != "triage" {
		t.Errorf("response board=%q lane=%q, want no board and lane=triage", resp.Board, resp.Lane)
	}
	if got := getTask(t, srv, "p1"); got.Board != "" || got.Lane != "triage" {
		t.Errorf("board=%q lane=%q, want no board and lane=triage", got.Board, got.Lane)
	}
	content := readTaskFile(t, dir, "p1")
	if strings.Contains(content, "board:") || !strings.Contains(content, "lane: triage\n") {
		t.Errorf("expected the board cleared and the lane kept in the task file:\n%s", content)
	}

	if names := listedNames(t, srv, "/api/tasks?board=proja"); len(names) != 0 {
		t.Errorf("expected the task off its old board, but ?board=proja lists %v", names)
	}
	if names := listedNames(t, srv, "/api/tasks?unassigned=true"); len(names) != 1 || names[0] != "p1" {
		t.Errorf("expected the board-less task to be unassigned, got %v", names)
	}
}

func TestHandlePatchTask_clearsBoardAndLane(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "p1", Description: "Keep me", Board: "proja", Lane: "triage"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/p1", `{"board":"","lane":""}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	got := getTask(t, srv, "p1")
	if got.Board != "" || got.Lane != "" {
		t.Errorf("board=%q lane=%q, want neither", got.Board, got.Lane)
	}
	if got.Description != "Keep me" {
		t.Errorf("description = %q, want it untouched", got.Description)
	}
	content := readTaskFile(t, dir, "p1")
	if strings.Contains(content, "board:") || strings.Contains(content, "lane:") {
		t.Errorf("expected neither board nor lane in the task file:\n%s", content)
	}

	if names := listedNames(t, srv, "/api/tasks"); len(names) != 1 || names[0] != "p1" {
		t.Errorf("expected the task still listed with no filter, got %v", names)
	}
	if names := listedNames(t, srv, "/api/tasks?unassigned=true"); len(names) != 1 || names[0] != "p1" {
		t.Errorf("expected the task to be unassigned, got %v", names)
	}
}

// --- DELETE /api/tasks/{name} ---

func TestHandleDeleteTask_success(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "del-me", Lane: "backlog"})

	w := do(t, srv, http.MethodDelete, "/api/tasks/del-me", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", w.Code)
	}

	// File should be gone
	if _, err := os.Stat(filepath.Join(dir, "del-me.md")); !os.IsNotExist(err) {
		t.Error("expected file to be deleted")
	}

	// Subsequent GET should 404
	w2 := do(t, srv, http.MethodGet, "/api/tasks/del-me", "")
	if w2.Code != http.StatusNotFound {
		t.Fatalf("after delete, GET status = %d, want 404", w2.Code)
	}
}

func TestHandleDeleteTask_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodDelete, "/api/tasks/ghost", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHandleDeleteTask_fileAlreadyGone(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "del-me", Lane: "backlog"})

	// Remove the file out-of-band so the DB record is stale; delete should
	// still succeed since os.IsNotExist is treated as already-deleted.
	if err := os.Remove(filepath.Join(dir, "del-me.md")); err != nil {
		t.Fatalf("pre-removing file: %v", err)
	}

	w := do(t, srv, http.MethodDelete, "/api/tasks/del-me", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", w.Code)
	}
}

func TestHandleListTasks_filterByTags(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "task-a", Lane: "backlog", Tags: "enhancement, planning"})
	seedTask(t, srv, dir, &task.Task{Name: "task-b", Lane: "backlog", Tags: "bug"})
	seedTask(t, srv, dir, &task.Task{Name: "task-c", Lane: "backlog", Tags: "planning, docs"})

	w := do(t, srv, http.MethodGet, "/api/tasks?tags=planning", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 2 {
		t.Fatalf("want 2 tasks, got %d: %v", len(body["tasks"]), body["tasks"])
	}
	for _, tr := range body["tasks"] {
		if tr.Name == "task-b" {
			t.Errorf("task-b (tags: bug) should not appear in results")
		}
	}
}

func TestHandleListTasks_filterByTags_MultiValueOrMatch(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "task-a", Lane: "backlog", Tags: "enhancement, planning"})
	seedTask(t, srv, dir, &task.Task{Name: "task-b", Lane: "backlog", Tags: "bug"})
	seedTask(t, srv, dir, &task.Task{Name: "task-c", Lane: "backlog", Tags: "docs"})

	w := do(t, srv, http.MethodGet, "/api/tasks?tags=planning,bug", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 2 {
		t.Fatalf("want 2 tasks, got %d: %v", len(body["tasks"]), body["tasks"])
	}
	for _, tr := range body["tasks"] {
		if tr.Name == "task-c" {
			t.Errorf("task-c (tags: docs) should not appear in results")
		}
	}
}

func TestHandleListTasks_filterByTags_MultiValueOrMatch_NoneMatch(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "task-a", Lane: "backlog", Tags: "enhancement"})
	seedTask(t, srv, dir, &task.Task{Name: "task-b", Lane: "backlog", Tags: "bug"})

	w := do(t, srv, http.MethodGet, "/api/tasks?tags=nonexistent,alsomissing", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 0 {
		t.Fatalf("want 0 tasks, got %d: %v", len(body["tasks"]), body["tasks"])
	}
}

func TestHandleListTasks_filterByPriority(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "high-task", Lane: "backlog", Priority: "high"})
	seedTask(t, srv, dir, &task.Task{Name: "low-task", Lane: "backlog", Priority: "low"})

	w := do(t, srv, http.MethodGet, "/api/tasks?priority=high", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Name != "high-task" {
		t.Errorf("priority filter failed, got %v", body["tasks"])
	}
}

func TestHandleListTasks_filterByParent(t *testing.T) {
	srv, dir := newTestServer(t)
	seedTask(t, srv, dir, &task.Task{Name: "epic", Lane: "backlog"})
	seedTask(t, srv, dir, &task.Task{Name: "child-a", Lane: "todo", Parent: "epic"})
	seedTask(t, srv, dir, &task.Task{Name: "child-b", Lane: "todo", Parent: "epic"})
	seedTask(t, srv, dir, &task.Task{Name: "other", Lane: "todo"})

	w := do(t, srv, http.MethodGet, "/api/tasks?parent=epic", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 2 {
		t.Fatalf("want 2 child tasks, got %d: %v", len(body["tasks"]), body["tasks"])
	}
	for _, tr := range body["tasks"] {
		if tr.Name == "other" || tr.Name == "epic" {
			t.Errorf("unexpected task %q in results", tr.Name)
		}
	}
}

// TestHandleListTasks_filterByLaneAndBoardPrecedence proves the documented
// precedence: when both ?lane= and ?board= are given, lane wins the
// DB-level pushdown (QueryByLane) and board is still enforced via the
// residual Filter.Apply pass rather than being dropped.
func TestHandleListTasks_filterByLaneAndBoardPrecedence(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "default-a", Lane: "triage", Board: ""})
	seedTask(t, srv, dir, &task.Task{Name: "proja-1", Lane: "triage", Board: "proja"})

	w := do(t, srv, http.MethodGet, "/api/tasks?lane=triage&board=proja", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Name != "proja-1" {
		t.Errorf("lane+board precedence filter failed, got %v", body["tasks"])
	}
}

func TestHandleListTasks_filterByBoard(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "default-a", Lane: "backlog", Board: ""})
	seedTask(t, srv, dir, &task.Task{Name: "proja-1", Lane: "triage", Board: "proja"})

	w := do(t, srv, http.MethodGet, "/api/tasks?board=proja", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 1 || body["tasks"][0].Name != "proja-1" {
		t.Errorf("board filter failed, got %v", body["tasks"])
	}
}

func TestHandleListTasks_noBoardFilterCombinesAll(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "default-a", Lane: "backlog", Board: ""})
	seedTask(t, srv, dir, &task.Task{Name: "proja-1", Lane: "triage", Board: "proja"})

	w := do(t, srv, http.MethodGet, "/api/tasks", "")
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 2 {
		t.Fatalf("want 2 combined tasks, got %d", len(body["tasks"]))
	}
	byName := make(map[string]string)
	for _, tk := range body["tasks"] {
		byName[tk.Name] = tk.Board
	}
	if byName["proja-1"] != "proja" {
		t.Errorf("proja-1 board = %q, want %q", byName["proja-1"], "proja")
	}
	if byName["default-a"] != "" {
		t.Errorf("default-a board = %q, want empty", byName["default-a"])
	}
}

// A task with no board is on no board: there is no default board for an
// empty ?board= to select, so it filters nothing, like an absent one.
func TestHandleListTasks_emptyBoardParamIsNoFilter(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "boardless", Lane: "backlog"})
	seedTask(t, srv, dir, &task.Task{Name: "proja-1", Lane: "triage", Board: "proja"})

	w := do(t, srv, http.MethodGet, "/api/tasks?board=", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]TaskResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["tasks"]) != 2 {
		t.Errorf("?board= returned %v, want both tasks", body["tasks"])
	}
}

// No board's task list includes a task that names no board.
func TestHandleListTasks_boardlessTaskIsOnNoBoard(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "boardless", Lane: "triage"})

	for _, b := range getBoards(t, srv) {
		w := do(t, srv, http.MethodGet, "/api/tasks?board="+b.Name, "")
		var body map[string][]TaskResponse
		json.Unmarshal(w.Body.Bytes(), &body)
		if len(body["tasks"]) != 0 {
			t.Errorf("board %q lists %v, want no tasks", b.Name, body["tasks"])
		}
	}
}

// listedTaskNames GETs path and returns the names of the tasks it lists, in
// response order.
func listedTaskNames(t *testing.T, srv *Server, path string) []string {
	t.Helper()
	w := do(t, srv, http.MethodGet, path, "")
	if w.Code != http.StatusOK {
		t.Fatalf("GET %s status = %d, want 200: %s", path, w.Code, w.Body.String())
	}
	var body map[string][]TaskResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("GET %s: %v", path, err)
	}
	names := []string{}
	for _, tk := range body["tasks"] {
		names = append(names, tk.Name)
	}
	return names
}

func TestHandleListTasks_unassigned(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "placed", Board: "proja", Lane: "triage"})
	seedTask(t, srv, dir, &task.Task{Name: "bare"})
	seedTask(t, srv, dir, &task.Task{Name: "no-board", Lane: "triage"})
	seedTask(t, srv, dir, &task.Task{Name: "no-lane", Board: "proja"})
	seedTask(t, srv, dir, &task.Task{Name: "unknown-board", Board: "ghost", Lane: "triage"})
	seedTask(t, srv, dir, &task.Task{Name: "unknown-lane", Board: "proja", Lane: "nowhere"})

	got := listedTaskNames(t, srv, "/api/tasks?unassigned=true")
	want := []string{"bare", "no-board", "no-lane", "unknown-board", "unknown-lane"}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("?unassigned=true = %v, want %v", got, want)
	}

	// Anything but a true value leaves the filter off.
	if got := listedTaskNames(t, srv, "/api/tasks?unassigned=false"); len(got) != 6 {
		t.Errorf("?unassigned=false = %v, want all 6 tasks", got)
	}
}

func TestHandleListTasks_unassignedCombinesWithOtherFilters(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "placed", Board: "proja", Lane: "triage"})
	seedTask(t, srv, dir, &task.Task{Name: "no-board", Lane: "nowhere"})
	seedTask(t, srv, dir, &task.Task{Name: "no-lane", Board: "proja", Status: "blocked"})
	seedTask(t, srv, dir, &task.Task{Name: "unknown-lane", Board: "proja", Lane: "nowhere"})

	cases := []struct {
		query string
		want  []string
	}{
		{"unassigned=true&board=proja", []string{"no-lane", "unknown-lane"}},
		{"unassigned=true&lane=nowhere", []string{"no-board", "unknown-lane"}},
		{"unassigned=true&board=proja&lane=nowhere", []string{"unknown-lane"}},
		{"unassigned=true&status=blocked", []string{"no-lane"}},
	}
	for _, c := range cases {
		if got := listedTaskNames(t, srv, "/api/tasks?"+c.query); !reflect.DeepEqual(got, c.want) {
			t.Errorf("?%s = %v, want %v", c.query, got, c.want)
		}
	}
}

// Deleting a Lane file orphans its tasks on the next request and restoring
// it places them again; the task file is never touched.
func TestHandleListTasks_unassignedFollowsLaneFile(t *testing.T) {
	srv, dir, boardDir := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "placed", Board: "proja", Lane: "triage"})
	before := readTaskFile(t, dir, "placed")
	lanePath := filepath.Join(boardDir, "triage.md")

	if got := listedTaskNames(t, srv, "/api/tasks?unassigned=true"); len(got) != 0 {
		t.Fatalf("unassigned with the lane present = %v, want none", got)
	}

	if err := os.Remove(lanePath); err != nil {
		t.Fatalf("Remove: %v", err)
	}
	if got := listedTaskNames(t, srv, "/api/tasks?unassigned=true"); !reflect.DeepEqual(got, []string{"placed"}) {
		t.Errorf("unassigned after deleting the Lane file = %v, want [placed]", got)
	}

	writeBoardFile(t, boardDir, "triage.md", "---\norder: 1\n---\n")
	if got := listedTaskNames(t, srv, "/api/tasks?unassigned=true"); len(got) != 0 {
		t.Errorf("unassigned after restoring the Lane file = %v, want none", got)
	}

	if after := readTaskFile(t, dir, "placed"); after != before {
		t.Errorf("task file changed:\nbefore:\n%s\nafter:\n%s", before, after)
	}
	if got := getTask(t, srv, "placed"); got.Board != "proja" || got.Lane != "triage" {
		t.Errorf("placed = board %q lane %q, want proja/triage", got.Board, got.Lane)
	}
}

func TestHandleCreateTask_withBoard(t *testing.T) {
	srv, dir, boardDir := newTestServerWithBoard(t)

	w := do(t, srv, http.MethodPost, "/api/tasks", `{"name":"proja-1","lane":"triage","board":"proja"}`)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201, body: %s", w.Code, w.Body.String())
	}
	var resp TaskResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Board != "proja" {
		t.Errorf("Board = %q, want %q", resp.Board, "proja")
	}

	// The task lives in tasks_dir and names its board in frontmatter; the
	// board's own directory is not where it goes.
	if content := readTaskFile(t, dir, "proja-1"); !strings.Contains(content, "board: proja\n") {
		t.Errorf("expected board recorded in frontmatter:\n%s", content)
	}
	if _, err := os.Stat(filepath.Join(boardDir, "proja-1.md")); !os.IsNotExist(err) {
		t.Errorf("expected no task file in the board's directory (stat err: %v)", err)
	}
	if got := getTask(t, srv, "proja-1"); got.Board != "proja" {
		t.Errorf("GET Board = %q, want %q", got.Board, "proja")
	}
}

func TestHandleCreateTask_unknownBoardAndLaneAccepted(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)

	// "nope" is not a board, and "backlog" is not one of proja's lanes.
	for name, body := range map[string]string{
		"t1": `{"name":"t1","lane":"backlog","board":"nope"}`,
		"t2": `{"name":"t2","lane":"backlog","board":"proja"}`,
		"t3": `{"name":"t3","board":"nope"}`,
	} {
		w := do(t, srv, http.MethodPost, "/api/tasks", body)
		if w.Code != http.StatusCreated {
			t.Fatalf("%s: status = %d, want 201, body: %s", name, w.Code, w.Body.String())
		}
	}

	if content := readTaskFile(t, dir, "t1"); !strings.Contains(content, "board: nope\n") || !strings.Contains(content, "lane: backlog\n") {
		t.Errorf("expected board and lane recorded as given:\n%s", content)
	}
	if got := getTask(t, srv, "t3"); got.Board != "nope" || got.Lane != "" {
		t.Errorf("t3: board=%q lane=%q, want board=nope and no lane", got.Board, got.Lane)
	}
}

// TestHandleGetTask_boardFromFrontmatter proves a task's board is whatever
// its file says, not where the file sits.
func TestHandleGetTask_boardFromFrontmatter(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "t1", Board: "proja", Lane: "triage"})

	// Hand-edit the file to move the task, without re-syncing the index.
	path := filepath.Join(dir, "t1.md")
	if err := os.WriteFile(path, []byte("---\nname: t1\nboard: projb\nlane: triage\n---\n"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	if got := getTask(t, srv, "t1"); got.Board != "projb" {
		t.Errorf("Board = %q, want %q from frontmatter", got.Board, "projb")
	}
}

// PUT is a full replace: board is an ordinary field taken from the body.
func TestHandleUpdateTask_replacesBoard(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "proja-1", Lane: "triage", Board: "proja"})

	w := do(t, srv, http.MethodPut, "/api/tasks/proja-1", `{"name":"proja-1","lane":"triage","board":"projb"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if got := getTask(t, srv, "proja-1"); got.Board != "projb" || got.Lane != "triage" {
		t.Errorf("board=%q lane=%q, want board=projb lane=triage", got.Board, got.Lane)
	}

	w = do(t, srv, http.MethodPut, "/api/tasks/proja-1", `{"name":"proja-1","lane":"triage"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	if got := getTask(t, srv, "proja-1"); got.Board != "" || got.Lane != "triage" {
		t.Errorf("board=%q lane=%q, want no board and lane=triage", got.Board, got.Lane)
	}
}

func TestHandlePatchTask_preservesBoard(t *testing.T) {
	srv, dir, _ := newTestServerWithBoard(t)
	seedTask(t, srv, dir, &task.Task{Name: "proja-1", Lane: "triage", Board: "proja"})

	w := do(t, srv, http.MethodPatch, "/api/tasks/proja-1", `{"lane":"shipped"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200, body: %s", w.Code, w.Body.String())
	}
	var resp TaskResponse
	json.Unmarshal(w.Body.Bytes(), &resp)
	if resp.Board != "proja" {
		t.Errorf("Board = %q, want %q (preserved from existing task)", resp.Board, "proja")
	}
}

// --- GET /api/users ---

func TestHandleListUsers_empty(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/users", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]UserResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body["users"] == nil || len(body["users"]) != 0 {
		t.Errorf("expected empty users array, got %v", body["users"])
	}
}

func TestHandleListUsers_returnsAll(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})
	seedUser(t, srv, usersDir, &user.User{Name: "agent-1", Kind: user.KindAgent})

	w := do(t, srv, http.MethodGet, "/api/users", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var body map[string][]UserResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body["users"]) != 2 {
		t.Errorf("want 2 users, got %d", len(body["users"]))
	}
}

// --- GET /api/users/{name} ---

func TestHandleGetUser_found(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman, Description: "maintainer"})

	w := do(t, srv, http.MethodGet, "/api/users/alice", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Name != "alice" {
		t.Errorf("name = %q, want %q", ur.Name, "alice")
	}
	if ur.Kind != user.KindHuman {
		t.Errorf("kind = %q, want %q", ur.Kind, user.KindHuman)
	}
}

func TestHandleGetUser_returnsBody(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "agent-1", Kind: user.KindAgent, BodyMD: "# System prompt\n\nBe helpful."})

	w := do(t, srv, http.MethodGet, "/api/users/agent-1", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if !strings.Contains(ur.Body, "# System prompt\n\nBe helpful.") {
		t.Errorf("body = %q, want it to contain the seeded body", ur.Body)
	}
}

func TestHandleGetUser_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/users/nope", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// --- POST /api/users ---

func TestHandleCreateUser_success(t *testing.T) {
	srv, dir := newTestServer(t)
	body := `{"name":"alice","kind":"human","description":"maintainer"}`
	w := do(t, srv, http.MethodPost, "/api/users", body)
	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201; body: %s", w.Code, w.Body.String())
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Name != "alice" {
		t.Errorf("name = %q, want alice", ur.Name)
	}
	if _, err := os.Stat(filepath.Join(dir, "users", "alice", "user.md")); err != nil {
		t.Errorf("expected file on disk: %v", err)
	}
}

func TestHandleCreateUser_missingName(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/users", `{"kind":"human"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleCreateUser_missingKind(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/users", `{"name":"alice"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleCreateUser_invalidKind(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/users", `{"name":"alice","kind":"robot"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleCreateUser_invalidJSON(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPost, "/api/users", `{"name":`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleCreateUser_conflict(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodPost, "/api/users", `{"name":"alice","kind":"human"}`)
	if w.Code != http.StatusConflict {
		t.Fatalf("status = %d, want 409", w.Code)
	}
}

// --- PUT /api/users/{name} ---

func TestHandleUpdateUser_success(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman, Description: "orig"})

	body := `{"name":"alice","kind":"human","description":"updated"}`
	w := do(t, srv, http.MethodPut, "/api/users/alice", body)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Description != "updated" {
		t.Errorf("description = %q, want updated", ur.Description)
	}
}

func TestHandleUpdateUser_nameMismatch(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	body := `{"name":"other","kind":"human"}`
	w := do(t, srv, http.MethodPut, "/api/users/alice", body)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleUpdateUser_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	body := `{"name":"ghost","kind":"human"}`
	w := do(t, srv, http.MethodPut, "/api/users/ghost", body)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHandleUpdateUser_invalidJSON(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodPut, "/api/users/alice", `{"name":`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandleUpdateUser_invalidKind(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodPut, "/api/users/alice", `{"name":"alice","kind":"robot"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

// --- PATCH /api/users/{name} ---

func TestHandlePatchUser_success(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman, Description: "orig"})

	w := do(t, srv, http.MethodPatch, "/api/users/alice", `{"description":"patched"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Description != "patched" {
		t.Errorf("description = %q, want patched", ur.Description)
	}
	if ur.Kind != user.KindHuman {
		t.Errorf("kind = %q, want %q (should be preserved)", ur.Kind, user.KindHuman)
	}
}

func TestHandlePatchUser_absentFieldPreservesExisting(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman, Description: "orig"})

	// Absent "description" must leave it untouched (distinguished from "").
	w := do(t, srv, http.MethodPatch, "/api/users/alice", `{}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Description != "orig" {
		t.Errorf("description = %q, want orig (absent field should not clear it)", ur.Description)
	}
}

func TestHandlePatchUser_explicitEmptyStringClears(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman, Description: "orig"})

	// An explicit "" is distinguished from absent and does clear the field.
	w := do(t, srv, http.MethodPatch, "/api/users/alice", `{"description":""}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Description != "" {
		t.Errorf("description = %q, want empty (explicit \"\" should clear it)", ur.Description)
	}
}

func TestHandlePatchUser_ignoresNameField(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodPatch, "/api/users/alice", `{"name":"renamed","description":"patched"}`)
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var ur UserResponse
	json.Unmarshal(w.Body.Bytes(), &ur)
	if ur.Name != "alice" {
		t.Errorf("name = %q, want alice (name field must be ignored by PATCH)", ur.Name)
	}

	// Renamed user must not exist under the new name.
	w2 := do(t, srv, http.MethodGet, "/api/users/renamed", "")
	if w2.Code != http.StatusNotFound {
		t.Errorf("GET /api/users/renamed status = %d, want 404", w2.Code)
	}
}

func TestHandlePatchUser_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodPatch, "/api/users/ghost", `{"description":"x"}`)
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHandlePatchUser_invalidJSON(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodPatch, "/api/users/alice", `{"description":`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

func TestHandlePatchUser_invalidKind(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodPatch, "/api/users/alice", `{"kind":"robot"}`)
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400", w.Code)
	}
}

// --- DELETE /api/users/{name} ---

func TestHandleDeleteUser_success(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	w := do(t, srv, http.MethodDelete, "/api/users/alice", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", w.Code)
	}

	if _, err := os.Stat(filepath.Join(usersDir, "alice", "user.md")); !os.IsNotExist(err) {
		t.Error("expected file to be deleted")
	}

	w2 := do(t, srv, http.MethodGet, "/api/users/alice", "")
	if w2.Code != http.StatusNotFound {
		t.Fatalf("after delete, GET status = %d, want 404", w2.Code)
	}
}

func TestHandleDeleteUser_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodDelete, "/api/users/ghost", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

func TestHandleDeleteUser_fileAlreadyGone(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "alice", Kind: user.KindHuman})

	if err := os.Remove(filepath.Join(usersDir, "alice", "user.md")); err != nil {
		t.Fatalf("pre-removing file: %v", err)
	}

	w := do(t, srv, http.MethodDelete, "/api/users/alice", "")
	if w.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want 204", w.Code)
	}
}

// --- GET /api/users/{name}/bundle ---

// writeSkillFile writes a file under usersDir/<userName>/skills/<skillName>/<rel>.
func writeSkillFile(t *testing.T, usersDir, userName, skillName, rel string, content []byte) {
	t.Helper()
	full := filepath.Join(usersDir, userName, "skills", skillName, rel)
	if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(full, content, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestHandleGetUserBundle_multiSkillMultiFile(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "agent-1", Kind: user.KindAgent, Description: "Handles triage", BodyMD: "# System prompt\n\nBe helpful."})
	writeSkillFile(t, usersDir, "agent-1", "triage", "SKILL.md", []byte("# Triage"))
	writeSkillFile(t, usersDir, "agent-1", "triage", "scripts/run.sh", []byte("#!/bin/sh\necho hi"))
	writeSkillFile(t, usersDir, "agent-1", "research", "SKILL.md", []byte("# Research"))

	w := do(t, srv, http.MethodGet, "/api/users/agent-1/bundle", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}

	var body UserBundleResponse
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}
	if body.Name != "agent-1" || body.Kind != user.KindAgent {
		t.Errorf("name/kind = %q/%q, want agent-1/agent", body.Name, body.Kind)
	}
	if !strings.Contains(body.Body, "# System prompt\n\nBe helpful.") {
		t.Errorf("body = %q, want it to contain the seeded system prompt", body.Body)
	}
	if len(body.Skills) != 2 {
		t.Fatalf("want 2 skills, got %d: %+v", len(body.Skills), body.Skills)
	}

	byName := make(map[string]SkillResponse, len(body.Skills))
	for _, sk := range body.Skills {
		byName[sk.Name] = sk
	}

	research, ok := byName["research"]
	if !ok || len(research.Files) != 1 || research.Files[0].Path != "SKILL.md" || research.Files[0].Content != "# Research" {
		t.Errorf("research skill = %+v, want single SKILL.md with content # Research", research)
	}

	triage, ok := byName["triage"]
	if !ok || len(triage.Files) != 2 {
		t.Fatalf("triage skill = %+v, want 2 files", triage)
	}
	triageByPath := make(map[string]SkillFileResponse, len(triage.Files))
	for _, f := range triage.Files {
		triageByPath[f.Path] = f
	}
	if f := triageByPath["SKILL.md"]; f.Content != "# Triage" || f.Encoding != "text" {
		t.Errorf("triage SKILL.md = %+v, want text content # Triage", f)
	}
	if f := triageByPath["scripts/run.sh"]; f.Content != "#!/bin/sh\necho hi" || f.Encoding != "text" {
		t.Errorf("triage scripts/run.sh = %+v, want text content", f)
	}
}

func TestHandleGetUserBundle_mixedTextAndBinary(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "agent-1", Kind: user.KindAgent})
	writeSkillFile(t, usersDir, "agent-1", "assets", "SKILL.md", []byte("# Assets"))
	writeSkillFile(t, usersDir, "agent-1", "assets", "logo.png", []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x0d, 0x0a, 0x1a})

	w := do(t, srv, http.MethodGet, "/api/users/agent-1/bundle", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}

	var body UserBundleResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body.Skills) != 1 {
		t.Fatalf("want 1 skill, got %d", len(body.Skills))
	}
	byPath := make(map[string]SkillFileResponse, len(body.Skills[0].Files))
	for _, f := range body.Skills[0].Files {
		byPath[f.Path] = f
	}
	if f := byPath["SKILL.md"]; f.Encoding != "text" {
		t.Errorf("SKILL.md encoding = %q, want text", f.Encoding)
	}
	png, ok := byPath["logo.png"]
	if !ok || png.Encoding != "base64" {
		t.Errorf("logo.png = %+v, want base64 encoding", png)
	}
	decoded, err := base64.StdEncoding.DecodeString(png.Content)
	if err != nil {
		t.Fatalf("decoding base64 content: %v", err)
	}
	if !bytes.Equal(decoded, []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x0d, 0x0a, 0x1a}) {
		t.Errorf("decoded content = %v, want original PNG bytes", decoded)
	}
}

func TestHandleGetUserBundle_noSkillsYet(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "agent-1", Kind: user.KindAgent})

	w := do(t, srv, http.MethodGet, "/api/users/agent-1/bundle", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200; body: %s", w.Code, w.Body.String())
	}
	var body UserBundleResponse
	json.Unmarshal(w.Body.Bytes(), &body)
	if len(body.Skills) != 0 {
		t.Errorf("want 0 skills, got %d: %+v", len(body.Skills), body.Skills)
	}
}

func TestHandleGetUserBundle_humanKindRejected(t *testing.T) {
	srv, dir := newTestServer(t)
	usersDir := filepath.Join(dir, "users")
	seedUser(t, srv, usersDir, &user.User{Name: "sean", Kind: user.KindHuman})

	w := do(t, srv, http.MethodGet, "/api/users/sean/bundle", "")
	if w.Code != http.StatusBadRequest {
		t.Fatalf("status = %d, want 400; body: %s", w.Code, w.Body.String())
	}
}

func TestHandleGetUserBundle_notFound(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/users/ghost/bundle", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
}

// --- CORS (/api/users) ---

func TestCORSHeaders_users(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/users", "")
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected CORS Allow-Origin: *")
	}
}

// --- GET / (embedded web UI) ---

func TestHandleStatic_indexHTML(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html prefix", ct)
	}
	if w.Body.Len() == 0 {
		t.Error("expected non-empty body")
	}
}

func TestHandleStatic_extensionlessUnmatchedPathFallsBackToIndexHTML(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/tasks/does-not-exist", "")
	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (SPA fallback)", w.Code)
	}
	if ct := w.Header().Get("Content-Type"); !strings.HasPrefix(ct, "text/html") {
		t.Errorf("Content-Type = %q, want text/html prefix", ct)
	}
	if !strings.Contains(w.Body.String(), "<div id=\"app\">") {
		t.Error("expected index.html fallback body, got something else")
	}
}

func TestHandleStatic_missingAssetWithExtensionStill404s(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/assets/does-not-exist.js", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if strings.Contains(w.Body.String(), "<div id=\"app\">") {
		t.Error("expected plain 404, not index.html fallback, for a missing asset with an extension")
	}
}

func TestHandleStatic_unmatchedAPIPathStays404NotFallback(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/api/nonexistent-endpoint", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if strings.Contains(w.Body.String(), "<div id=\"app\">") {
		t.Error("an unmatched /api/* path must never fall back to index.html, extensionless or not")
	}
}

func TestHandleStatic_unmatchedHealthSubpathStays404NotFallback(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/health/nonexistent", "")
	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if strings.Contains(w.Body.String(), "<div id=\"app\">") {
		t.Error("an unmatched /health/* path must never fall back to index.html, extensionless or not")
	}
}

// --- CORS ---

func TestCORSHeaders(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodGet, "/health", "")
	if w.Header().Get("Access-Control-Allow-Origin") != "*" {
		t.Error("expected CORS Allow-Origin: *")
	}
}

func TestCORSPreflight(t *testing.T) {
	srv, _ := newTestServer(t)
	w := do(t, srv, http.MethodOptions, "/api/tasks", "")
	if w.Code != http.StatusOK {
		t.Fatalf("OPTIONS status = %d, want 200", w.Code)
	}
}
