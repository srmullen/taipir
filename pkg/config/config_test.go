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
