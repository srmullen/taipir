package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoad_Defaults(t *testing.T) {
	dir := t.TempDir()

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.Title != "" {
		t.Errorf("Title = %q, want empty for a configless project", cfg.Title)
	}
	if cfg.TasksDir != "tasks" {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, "tasks")
	}
	if cfg.UsersDir != "users" {
		t.Errorf("UsersDir = %q, want %q", cfg.UsersDir, "users")
	}
	if cfg.DBPath != filepath.Join(".taipir", "index.db") {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, filepath.Join(".taipir", "index.db"))
	}
	if len(cfg.Lanes) != 6 {
		t.Errorf("Lanes = %v, want 6 default lanes", cfg.Lanes)
	}
	for _, l := range cfg.Lanes {
		if l.Hidden {
			t.Errorf("Lanes = %v, want every default lane visible for a configless project", cfg.Lanes)
		}
	}
}

func TestLoad_Title(t *testing.T) {
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(`title = "Acme"`+"\n"), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Title != "Acme" {
		t.Errorf("Title = %q, want %q", cfg.Title, "Acme")
	}
}

func TestLoad_CustomConfig(t *testing.T) {
	dir := t.TempDir()

	configContent := `
tasks_dir = "my-tasks"
users_dir = "my-users"
db_path = "data/tasks.db"
lanes = ["idea", "doing", "shipped"]
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.TasksDir != "my-tasks" {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, "my-tasks")
	}
	if cfg.UsersDir != "my-users" {
		t.Errorf("UsersDir = %q, want %q", cfg.UsersDir, "my-users")
	}
	if cfg.DBPath != "data/tasks.db" {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, "data/tasks.db")
	}
	if len(cfg.Lanes) != 3 || cfg.Lanes[0].Name != "idea" {
		t.Errorf("Lanes = %v, want [idea doing shipped]", cfg.Lanes)
	}
	for _, l := range cfg.Lanes {
		if l.Hidden {
			t.Errorf("Lanes = %v, want every legacy-shape lane not-hidden", cfg.Lanes)
		}
	}
}

func TestLoad_PerLaneShape(t *testing.T) {
	dir := t.TempDir()

	configContent := `
lanes = [
    { name = "backlog", hidden = true },
    { name = "todo" },
    { name = "done", hidden = true },
]
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := Lanes{{Name: "backlog", Hidden: true}, {Name: "todo"}, {Name: "done", Hidden: true}}
	if len(cfg.Lanes) != len(want) {
		t.Fatalf("Lanes = %+v, want %+v", cfg.Lanes, want)
	}
	for i, l := range want {
		if cfg.Lanes[i] != l {
			t.Errorf("Lanes[%d] = %+v, want %+v", i, cfg.Lanes[i], l)
		}
	}
}

func TestLoad_PerLaneShape_PerBoardIndependent(t *testing.T) {
	dir := t.TempDir()

	configContent := `
lanes = [
    { name = "backlog", hidden = true },
    { name = "todo" },
]

[boards.proja]
lanes = [
    { name = "triage" },
    { name = "shipped", hidden = true },
]
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !cfg.Lanes[0].Hidden || cfg.Lanes[1].Hidden {
		t.Errorf("default board Lanes = %+v, want [backlog(hidden) todo(visible)]", cfg.Lanes)
	}

	proja := cfg.Boards["proja"].Lanes
	if len(proja) != 2 || proja[0].Hidden || !proja[1].Hidden {
		t.Errorf("proja Lanes = %+v, want [triage(visible) shipped(hidden)]", proja)
	}
}

func TestLoad_MalformedTOML(t *testing.T) {
	dir := t.TempDir()

	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = [this is not valid toml"), 0644)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error for malformed TOML, got nil")
	}
	if !strings.Contains(err.Error(), "parsing") {
		t.Errorf("expected 'parsing' in error, got: %v", err)
	}
}

func TestLoad_PartialConfig(t *testing.T) {
	dir := t.TempDir()

	configContent := `
tasks_dir = "my-tasks"
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.TasksDir != "my-tasks" {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, "my-tasks")
	}
	if cfg.DBPath != filepath.Join(".taipir", "index.db") {
		t.Errorf("DBPath = %q, want default %q", cfg.DBPath, filepath.Join(".taipir", "index.db"))
	}
	if len(cfg.Lanes) != len(DefaultLanes) {
		t.Errorf("Lanes = %v, want default %v", cfg.Lanes, DefaultLanes)
	}
}

func TestLoad_IgnoresOldFilename(t *testing.T) {
	dir := t.TempDir()

	configContent := `
tasks_dir = "my-tasks"
`
	os.WriteFile(filepath.Join(dir, ".taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if cfg.TasksDir != "tasks" {
		t.Errorf("TasksDir = %q, want default %q; Load should not read the old .taipir.toml filename", cfg.TasksDir, "tasks")
	}
}

func TestResolve(t *testing.T) {
	cfg := &Config{
		TasksDir: "tasks",
		UsersDir: "users",
		DBPath:   filepath.Join(".taipir", "index.db"),
	}
	cfg.Resolve("/project")

	if cfg.TasksDir != filepath.Join("/project", "tasks") {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, filepath.Join("/project", "tasks"))
	}
	if cfg.UsersDir != filepath.Join("/project", "users") {
		t.Errorf("UsersDir = %q, want %q", cfg.UsersDir, filepath.Join("/project", "users"))
	}
	if cfg.DBPath != filepath.Join("/project", ".taipir", "index.db") {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, filepath.Join("/project", ".taipir", "index.db"))
	}
}

func TestLoad_NoBoardsTable(t *testing.T) {
	dir := t.TempDir()

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if len(cfg.Boards) != 0 {
		t.Errorf("Boards = %v, want empty when no [boards] table is present", cfg.Boards)
	}
}

func TestLoad_BoardsFullySpecified(t *testing.T) {
	dir := t.TempDir()

	configContent := `
tasks_dir = "tasks"
lanes = ["backlog", "todo", "done"]

[boards.proja]
dir = "proja-tasks"
lanes = ["triage", "doing", "shipped"]
prefix = "PROJA"
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	b, ok := cfg.Boards["proja"]
	if !ok {
		t.Fatalf("expected board %q to be loaded, got %v", "proja", cfg.Boards)
	}
	if b.Dir != "proja-tasks" {
		t.Errorf("Dir = %q, want %q", b.Dir, "proja-tasks")
	}
	if len(b.Lanes) != 3 || b.Lanes[0].Name != "triage" {
		t.Errorf("Lanes = %v, want [triage doing shipped]", b.Lanes)
	}
	if b.Prefix != "PROJA" {
		t.Errorf("Prefix = %q, want %q", b.Prefix, "PROJA")
	}
}

func TestLoad_BoardPrefixDefaultsToBoardName(t *testing.T) {
	dir := t.TempDir()

	configContent := `
[boards.proja]
lanes = ["triage", "doing", "shipped"]
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	b := cfg.Boards["proja"]
	if b.Prefix != "proja" {
		t.Errorf("Prefix = %q, want board name %q", b.Prefix, "proja")
	}
}

func TestLoad_BoardPrefixDefaultsToDirNotConfigKey(t *testing.T) {
	dir := t.TempDir()

	configContent := `
[boards.proja]
dir = "project-alpha"
lanes = ["triage", "doing", "shipped"]
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	b := cfg.Boards["proja"]
	if b.Prefix != "project-alpha" {
		t.Errorf("Prefix = %q, want the board's directory name %q (not the config key %q)", b.Prefix, "project-alpha", "proja")
	}
}

func TestLoad_BoardDirDefaultsToBoardName(t *testing.T) {
	dir := t.TempDir()

	configContent := `
[boards.proja]
lanes = ["triage", "doing", "shipped"]
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	cfg, err := Load(dir)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	b := cfg.Boards["proja"]
	if b.Dir != "proja" {
		t.Errorf("Dir = %q, want board name %q", b.Dir, "proja")
	}
}

func TestLoad_BoardMissingLanesIsError(t *testing.T) {
	dir := t.TempDir()

	configContent := `
[boards.proja]
prefix = "PROJA"
`
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644)

	_, err := Load(dir)
	if err == nil {
		t.Fatal("expected error when a board has no lanes, got nil")
	}
	if !strings.Contains(err.Error(), "proja") || !strings.Contains(err.Error(), "lanes") {
		t.Errorf("expected error to mention board name and lanes, got: %v", err)
	}
}

// namedLanes builds a Lanes value from plain names, all not-hidden, for
// tests that don't care about visibility.
func namedLanes(names ...string) Lanes {
	lanes := make(Lanes, len(names))
	for i, n := range names {
		lanes[i] = Lane{Name: n}
	}
	return lanes
}

func TestResolve_BoardDirs(t *testing.T) {
	root := t.TempDir()
	externDir := t.TempDir()
	cfg := &Config{
		TasksDir: "tasks",
		Boards: map[string]BoardConfig{
			"proja":  {Dir: "proja", Lanes: namedLanes("triage")},
			"extern": {Dir: externDir, Lanes: namedLanes("triage")},
		},
	}
	cfg.Resolve(root)

	if got, want := cfg.Boards["proja"].Dir, filepath.Join(root, "tasks", "proja"); got != want {
		t.Errorf("proja Dir = %q, want %q", got, want)
	}
	if got := cfg.Boards["extern"].Dir; got != externDir {
		t.Errorf("extern Dir = %q, want unchanged absolute path %q", got, externDir)
	}
}

func TestBoardForFile(t *testing.T) {
	root := t.TempDir()
	cfg := &Config{
		TasksDir: filepath.Join(root, "tasks"),
		Boards: map[string]BoardConfig{
			"proja": {Dir: filepath.Join(root, "tasks", "proja"), Lanes: namedLanes("triage")},
		},
	}

	board, err := cfg.BoardForFile(filepath.Join(root, "tasks", "proja", "proja-1.md"))
	if err != nil {
		t.Fatalf("BoardForFile: %v", err)
	}
	if board != "proja" {
		t.Errorf("board = %q, want %q", board, "proja")
	}

	board, err = cfg.BoardForFile(filepath.Join(root, "tasks", "top-level.md"))
	if err != nil {
		t.Fatalf("BoardForFile: %v", err)
	}
	if board != "" {
		t.Errorf("board = %q, want empty (default board)", board)
	}
}

func TestLanesForBoard(t *testing.T) {
	cfg := &Config{
		Lanes: namedLanes("backlog", "todo", "done"),
		Boards: map[string]BoardConfig{
			"proja": {Lanes: namedLanes("triage", "doing", "shipped")},
		},
	}

	if got := cfg.LanesForBoard(""); len(got) != 3 || got[0] != "backlog" {
		t.Errorf("LanesForBoard(\"\") = %v, want default board lanes", got)
	}
	if got := cfg.LanesForBoard("proja"); len(got) != 3 || got[0] != "triage" {
		t.Errorf("LanesForBoard(proja) = %v, want board lanes", got)
	}
	if got := cfg.LanesForBoard("nope"); got != nil {
		t.Errorf("LanesForBoard(nope) = %v, want nil for unconfigured board", got)
	}
}

func TestLaneDetails_HiddenFlag(t *testing.T) {
	cfg := &Config{
		Lanes: Lanes{{Name: "backlog", Hidden: true}, {Name: "todo"}, {Name: "done", Hidden: true}},
		Boards: map[string]BoardConfig{
			"proja": {Lanes: Lanes{{Name: "triage"}, {Name: "shipped", Hidden: true}}},
		},
	}

	def := cfg.LaneDetails("")
	if len(def) != 3 || !def[0].Hidden || def[1].Hidden || !def[2].Hidden {
		t.Errorf("LaneDetails(\"\") = %+v, want backlog and done hidden, todo visible", def)
	}

	proja := cfg.LaneDetails("proja")
	if len(proja) != 2 || proja[0].Hidden || !proja[1].Hidden {
		t.Errorf("LaneDetails(proja) = %+v, want triage visible, shipped hidden", proja)
	}

	// LanesForBoard keeps returning plain names regardless of hidden flags.
	if got := cfg.LanesForBoard(""); len(got) != 3 || got[0] != "backlog" || got[2] != "done" {
		t.Errorf("LanesForBoard(\"\") = %v, want [backlog todo done] unaffected by hidden flags", got)
	}
}

func TestResolveBoard(t *testing.T) {
	cfg := &Config{
		TasksDir: "/project/tasks",
		Lanes:    namedLanes("backlog", "todo", "done"),
		Boards: map[string]BoardConfig{
			"proja": {Dir: "/project/tasks/proja", Lanes: namedLanes("triage"), Prefix: "PROJA"},
		},
	}

	bc, ok := cfg.ResolveBoard("")
	if !ok || bc.Dir != "/project/tasks" || len(bc.Lanes) != 3 {
		t.Errorf("ResolveBoard(\"\") = %+v, ok=%v, want default board", bc, ok)
	}

	bc, ok = cfg.ResolveBoard("proja")
	if !ok || bc.Dir != "/project/tasks/proja" || bc.Prefix != "PROJA" {
		t.Errorf("ResolveBoard(proja) = %+v, ok=%v, want proja's config", bc, ok)
	}

	if _, ok := cfg.ResolveBoard("nope"); ok {
		t.Error("ResolveBoard(nope) ok = true, want false for unconfigured board")
	}
}
