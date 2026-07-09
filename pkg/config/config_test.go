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

	if cfg.TasksDir != "tasks" {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, "tasks")
	}
	if cfg.DBPath != filepath.Join(".taipir", "index.db") {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, filepath.Join(".taipir", "index.db"))
	}
	if len(cfg.Lanes) != 6 {
		t.Errorf("Lanes = %v, want 6 default lanes", cfg.Lanes)
	}
}

func TestLoad_CustomConfig(t *testing.T) {
	dir := t.TempDir()

	configContent := `
tasks_dir = "my-tasks"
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
	if cfg.DBPath != "data/tasks.db" {
		t.Errorf("DBPath = %q, want %q", cfg.DBPath, "data/tasks.db")
	}
	if len(cfg.Lanes) != 3 || cfg.Lanes[0] != "idea" {
		t.Errorf("Lanes = %v, want [idea doing shipped]", cfg.Lanes)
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
		DBPath:   filepath.Join(".taipir", "index.db"),
	}
	cfg.Resolve("/project")

	if cfg.TasksDir != filepath.Join("/project", "tasks") {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, filepath.Join("/project", "tasks"))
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
	if len(b.Lanes) != 3 || b.Lanes[0] != "triage" {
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

func TestResolve_BoardDirs(t *testing.T) {
	cfg := &Config{
		TasksDir: "tasks",
		Boards: map[string]BoardConfig{
			"proja":  {Dir: "proja", Lanes: []string{"triage"}},
			"extern": {Dir: "/absolute/elsewhere", Lanes: []string{"triage"}},
		},
	}
	cfg.Resolve("/project")

	if got := cfg.Boards["proja"].Dir; got != filepath.Join("/project", "tasks", "proja") {
		t.Errorf("proja Dir = %q, want %q", got, filepath.Join("/project", "tasks", "proja"))
	}
	if got := cfg.Boards["extern"].Dir; got != "/absolute/elsewhere" {
		t.Errorf("extern Dir = %q, want unchanged absolute path %q", got, "/absolute/elsewhere")
	}
}

func TestBoardForFile(t *testing.T) {
	cfg := &Config{
		TasksDir: filepath.Join("/project", "tasks"),
		Boards: map[string]BoardConfig{
			"proja": {Dir: filepath.Join("/project", "tasks", "proja"), Lanes: []string{"triage"}},
		},
	}

	board, err := cfg.BoardForFile(filepath.Join("/project", "tasks", "proja", "proja-1.md"))
	if err != nil {
		t.Fatalf("BoardForFile: %v", err)
	}
	if board != "proja" {
		t.Errorf("board = %q, want %q", board, "proja")
	}

	board, err = cfg.BoardForFile(filepath.Join("/project", "tasks", "top-level.md"))
	if err != nil {
		t.Fatalf("BoardForFile: %v", err)
	}
	if board != "" {
		t.Errorf("board = %q, want empty (default board)", board)
	}
}

func TestLanesForBoard(t *testing.T) {
	cfg := &Config{
		Lanes: []string{"backlog", "todo", "done"},
		Boards: map[string]BoardConfig{
			"proja": {Lanes: []string{"triage", "doing", "shipped"}},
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

func TestResolveBoard(t *testing.T) {
	cfg := &Config{
		TasksDir: "/project/tasks",
		Lanes:    []string{"backlog", "todo", "done"},
		Boards: map[string]BoardConfig{
			"proja": {Dir: "/project/tasks/proja", Lanes: []string{"triage"}, Prefix: "PROJA"},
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
