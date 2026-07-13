package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRootFlag_ResolvesOutOfTreeProject(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "taipir.toml"), []byte("tasks_dir = \"my-tasks\"\n"), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}

	stdout, _, err := executeCommand([]string{"config", "--root", project})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	wantTasksDir := filepath.Join(project, "my-tasks")
	if !strings.Contains(stdout, wantTasksDir) {
		t.Errorf("expected resolved tasks_dir %q in output:\n%s", wantTasksDir, stdout)
	}
}

func TestRootFlag_WalksUpFromGivenDir(t *testing.T) {
	project := t.TempDir()
	if err := os.WriteFile(filepath.Join(project, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n"), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}
	sub := filepath.Join(project, "a", "b")
	if err := os.MkdirAll(sub, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	stdout, _, err := executeCommand([]string{"config", "--root", sub})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, project) {
		t.Errorf("expected root %q (walked up from --root %q) in output:\n%s", project, sub, stdout)
	}
}

func TestRootFlag_RelativeResolvesAgainstCwd(t *testing.T) {
	parent := t.TempDir()
	project := filepath.Join(parent, "proj")
	if err := os.MkdirAll(project, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(project, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n"), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(parent); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { os.Chdir(origWD) })

	stdout, _, err := executeCommand([]string{"config", "--root", "proj"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, project) {
		t.Errorf("expected relative --root to resolve against cwd to %q:\n%s", project, stdout)
	}
}

func TestNoProjectFound_HardError(t *testing.T) {
	dir := t.TempDir()

	_, _, err := executeCommand([]string{"list", "--root", dir})
	if err == nil {
		t.Fatal("expected an error when no taipir.toml exists above --root, got nil")
	}
	if !strings.Contains(err.Error(), "taipir init") || !strings.Contains(err.Error(), "--root") {
		t.Errorf("expected error to hint at 'taipir init' or '--root', got: %v", err)
	}
}

func TestInitCmd_UnaffectedByAncestorConfig(t *testing.T) {
	ancestor := t.TempDir()
	if err := os.WriteFile(filepath.Join(ancestor, "taipir.toml"), []byte("tasks_dir = \"ancestor-tasks\"\n"), 0644); err != nil {
		t.Fatalf("writing ancestor taipir.toml: %v", err)
	}

	nested := filepath.Join(ancestor, "nested-project")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(nested); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { os.Chdir(origWD) })

	stdout, stderr, err := executeCommand([]string{"init"})
	if err != nil {
		t.Fatalf("expected init to succeed despite an ancestor taipir.toml: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Initialized") {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	content, err := os.ReadFile(filepath.Join(nested, "taipir.toml"))
	if err != nil {
		t.Fatalf("expected taipir.toml to be created in the nested cwd, not the ancestor: %v", err)
	}
	if !strings.Contains(string(content), `tasks_dir = "tasks"`) {
		t.Errorf("expected nested config to use its own default tasks_dir, not the ancestor's:\n%s", content)
	}
}

func TestInitCmd_UnaffectedByAncestorPointer(t *testing.T) {
	ancestor := t.TempDir()
	elsewhere := t.TempDir()
	pointerContent := "project_dir = " + filepathToTOMLString(elsewhere) + "\n"
	if err := os.WriteFile(filepath.Join(ancestor, "taipir.toml"), []byte(pointerContent), 0644); err != nil {
		t.Fatalf("writing ancestor pointer: %v", err)
	}

	nested := filepath.Join(ancestor, "nested-project")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(nested); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { os.Chdir(origWD) })

	stdout, stderr, err := executeCommand([]string{"init"})
	if err != nil {
		t.Fatalf("expected init to succeed despite an ancestor pointer: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Initialized") {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(nested, "taipir.toml")); err != nil {
		t.Errorf("expected taipir.toml to be created in the nested cwd: %v", err)
	}
}

func filepathToTOMLString(p string) string {
	return `"` + filepath.ToSlash(p) + `"`
}
