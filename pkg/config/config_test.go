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
	if cfg.BoardsDir != "boards" {
		t.Errorf("BoardsDir = %q, want %q", cfg.BoardsDir, "boards")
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
boards_dir = "my-boards"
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
	if cfg.BoardsDir != "my-boards" {
		t.Errorf("BoardsDir = %q, want %q", cfg.BoardsDir, "my-boards")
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
	if cfg.BoardsDir != "boards" {
		t.Errorf("BoardsDir = %q, want default %q", cfg.BoardsDir, "boards")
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
		TasksDir:  "tasks",
		UsersDir:  "users",
		BoardsDir: "boards",
		DBPath:    filepath.Join(".taipir", "index.db"),
	}
	cfg.Resolve("/project")

	if cfg.BoardsDir != filepath.Join("/project", "boards") {
		t.Errorf("BoardsDir = %q, want %q", cfg.BoardsDir, filepath.Join("/project", "boards"))
	}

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

func TestResolve_AbsoluteBoardsDirUnchanged(t *testing.T) {
	abs := t.TempDir()
	cfg := &Config{TasksDir: "tasks", UsersDir: "users", BoardsDir: abs, DBPath: "db"}
	cfg.Resolve("/project")

	if cfg.BoardsDir != abs {
		t.Errorf("BoardsDir = %q, want unchanged absolute path %q", cfg.BoardsDir, abs)
	}
}

// A taipir.toml still carrying the legacy board/lane keys is refused, with
// an error that names the command that fixes it (ADR-0028).
func TestLoad_LegacyKeysAreRefused(t *testing.T) {
	cases := map[string]string{
		"lanes":             `lanes = ["backlog", "todo", "done"]`,
		"empty lanes":       `lanes = []`,
		"per-lane tables":   `lanes = [{ name = "backlog", hidden = true }]`,
		"boards table":      "[boards.proja]\nlanes = [\"triage\"]",
		"boards, no lanes":  "[boards.proja]\nprefix = \"PROJA\"",
		"lanes with others": "tasks_dir = \"tasks\"\nlanes = [\"todo\"]",
	}
	for name, content := range cases {
		t.Run(name, func(t *testing.T) {
			dir := t.TempDir()
			os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(content+"\n"), 0644)

			_, err := Load(dir)
			if err == nil {
				t.Fatal("expected an error for a legacy taipir.toml, got nil")
			}
			if !strings.Contains(err.Error(), "taipir migrate") {
				t.Errorf("error = %q, want it to name 'taipir migrate'", err)
			}
		})
	}
}
