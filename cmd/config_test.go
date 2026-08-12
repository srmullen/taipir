package cmd

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
)

// setupProject creates an isolated t.TempDir() with its own taipir.toml so
// tests don't depend on this repo's own ambient taipir.toml (see #20).
func setupProject(t *testing.T, configContent string) string {
	t.Helper()
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(configContent), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}
	return dir
}

func TestConfigCmd_Text(t *testing.T) {
	dir := setupProject(t, "tasks_dir = \"tasks\"\n")

	stdout, _, err := executeCommand([]string{"config", "--root", dir})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, key := range []string{"root", "tasks_dir", "users_dir", "db_path", "lanes"} {
		if !strings.Contains(stdout, key) {
			t.Errorf("expected %q in output:\n%s", key, stdout)
		}
	}
	if !strings.Contains(stdout, dir) {
		t.Errorf("expected resolved root %q in output:\n%s", dir, stdout)
	}
	if strings.Contains(stdout, "pointer") {
		t.Errorf("did not expect a pointer line when no pointer was followed:\n%s", stdout)
	}
}

func TestConfigCmd_JSON(t *testing.T) {
	dir := setupProject(t, "tasks_dir = \"tasks\"\n")

	stdout, _, err := executeCommand([]string{"config", "--root", dir, "--json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out struct {
		Root     string   `json:"root"`
		Pointer  string   `json:"pointer"`
		TasksDir string   `json:"tasks_dir"`
		UsersDir string   `json:"users_dir"`
		DBPath   string   `json:"db_path"`
		Lanes    []string `json:"lanes"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, stdout)
	}
	if out.Root != dir {
		t.Errorf("root = %q, want %q", out.Root, dir)
	}
	if out.Pointer != "" {
		t.Errorf("pointer = %q, want empty when no pointer was followed", out.Pointer)
	}
	if out.TasksDir == "" {
		t.Error("tasks_dir should not be empty")
	}
	if out.UsersDir == "" {
		t.Error("users_dir should not be empty")
	}
	if out.DBPath == "" {
		t.Error("db_path should not be empty")
	}
	if len(out.Lanes) == 0 {
		t.Error("lanes should not be empty")
	}
}

func TestConfigCmd_FlagOverride(t *testing.T) {
	dir := setupProject(t, "tasks_dir = \"tasks\"\n")

	stdout, _, err := executeCommand([]string{"config", "--root", dir, "--tasks-dir", "custom_tasks"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, "custom_tasks") {
		t.Errorf("expected custom_tasks in output:\n%s", stdout)
	}
}

func TestConfigCmd_UsersDirFlagOverride(t *testing.T) {
	dir := setupProject(t, "tasks_dir = \"tasks\"\n")

	stdout, _, err := executeCommand([]string{"config", "--root", dir, "--users-dir", "custom_users"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, "custom_users") {
		t.Errorf("expected custom_users in output:\n%s", stdout)
	}
}

func TestConfigCmd_ShowsPointerSource(t *testing.T) {
	tasksRepo := setupProject(t, "tasks_dir = \"tasks\"\n")
	codeRepo := t.TempDir()
	pointerContent := "project_dir = " + strconv.Quote(filepath.ToSlash(tasksRepo)) + "\n"
	if err := os.WriteFile(filepath.Join(codeRepo, "taipir.toml"), []byte(pointerContent), 0644); err != nil {
		t.Fatalf("writing pointer taipir.toml: %v", err)
	}
	wantPointerPath := filepath.Join(codeRepo, "taipir.toml")

	stdout, _, err := executeCommand([]string{"config", "--root", codeRepo, "--json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out struct {
		Root    string `json:"root"`
		Pointer string `json:"pointer"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, stdout)
	}
	if out.Root != tasksRepo {
		t.Errorf("root = %q, want %q (the pointer's target)", out.Root, tasksRepo)
	}
	if out.Pointer != wantPointerPath {
		t.Errorf("pointer = %q, want %q", out.Pointer, wantPointerPath)
	}

	textOut, _, err := executeCommand([]string{"config", "--root", codeRepo})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(textOut, "pointer") || !strings.Contains(textOut, wantPointerPath) {
		t.Errorf("expected pointer line naming %q in text output:\n%s", wantPointerPath, textOut)
	}
}
