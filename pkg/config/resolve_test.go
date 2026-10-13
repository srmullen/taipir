package config

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestFindProjectRoot_FoundAtStart(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "taipir.toml"), "tasks_dir = \"tasks\"\n")

	got, err := FindProjectRoot(dir)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if got.Dir != dir {
		t.Errorf("Dir = %q, want %q", got.Dir, dir)
	}
	if got.PointerPath != "" {
		t.Errorf("PointerPath = %q, want empty (no pointer involved)", got.PointerPath)
	}
}

func TestFindProjectRoot_FoundSeveralLevelsUp(t *testing.T) {
	root := t.TempDir()
	writeFile(t, filepath.Join(root, "taipir.toml"), "tasks_dir = \"tasks\"\n")

	start := filepath.Join(root, "a", "b", "c")
	if err := os.MkdirAll(start, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	got, err := FindProjectRoot(start)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if got.Dir != root {
		t.Errorf("Dir = %q, want %q", got.Dir, root)
	}
}

func TestFindProjectRoot_NotFound(t *testing.T) {
	// A directory with no taipir.toml anywhere above it. /tmp itself
	// almost certainly has no taipir.toml, so a fresh temp dir under it
	// is a reasonable isolated fixture, consistent with other tests in
	// this codebase (e.g. cmd/schema_test.go) that make the same
	// assumption about test-machine isolation.
	dir := t.TempDir()

	_, err := FindProjectRoot(dir)
	if err == nil {
		t.Fatal("expected an error when no taipir.toml exists above the start dir, got nil")
	}
	if !strings.Contains(err.Error(), dir) {
		t.Errorf("expected error to name the searched-from directory %q, got: %v", dir, err)
	}
	if !strings.Contains(err.Error(), "taipir init") || !strings.Contains(err.Error(), "--root") {
		t.Errorf("expected error to suggest 'taipir init' or '--root', got: %v", err)
	}
}

func TestFindProjectRoot_Pointer_ResolvesToReal(t *testing.T) {
	tasksRepo := t.TempDir()
	writeFile(t, filepath.Join(tasksRepo, "taipir.toml"), "tasks_dir = \"tasks\"\n")

	codeRepo := t.TempDir()
	writeFile(t, filepath.Join(codeRepo, "taipir.toml"), "project_dir = "+quoted(tasksRepo)+"\n")

	got, err := FindProjectRoot(codeRepo)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if got.Dir != tasksRepo {
		t.Errorf("Dir = %q, want %q", got.Dir, tasksRepo)
	}
	if got.PointerPath != filepath.Join(codeRepo, "taipir.toml") {
		t.Errorf("PointerPath = %q, want %q", got.PointerPath, filepath.Join(codeRepo, "taipir.toml"))
	}
}

func TestFindProjectRoot_PointerRelativeDir_ResolvesAgainstPointerFileDir(t *testing.T) {
	// Layout: root/tasks-repo (real config), root/code-repo (pointer with a
	// relative project_dir). The relative path must resolve against the
	// pointer file's own directory (root/code-repo), not the cwd used to
	// call FindProjectRoot, and not the original search-start directory.
	root := t.TempDir()
	tasksRepo := filepath.Join(root, "tasks-repo")
	codeRepo := filepath.Join(root, "code-repo")
	writeFile(t, filepath.Join(tasksRepo, "taipir.toml"), "tasks_dir = \"tasks\"\n")
	writeFile(t, filepath.Join(codeRepo, "taipir.toml"), "project_dir = \"../tasks-repo\"\n")

	start := filepath.Join(codeRepo, "subdir")
	if err := os.MkdirAll(start, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	got, err := FindProjectRoot(start)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if got.Dir != tasksRepo {
		t.Errorf("Dir = %q, want %q", got.Dir, tasksRepo)
	}
}

func TestFindProjectRoot_PointerAbsoluteDir(t *testing.T) {
	tasksRepo := t.TempDir()
	writeFile(t, filepath.Join(tasksRepo, "taipir.toml"), "tasks_dir = \"tasks\"\n")

	codeRepo := t.TempDir()
	writeFile(t, filepath.Join(codeRepo, "taipir.toml"), "project_dir = "+quoted(tasksRepo)+"\n")

	got, err := FindProjectRoot(codeRepo)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if got.Dir != tasksRepo {
		t.Errorf("Dir = %q, want %q", got.Dir, tasksRepo)
	}
}

func TestFindProjectRoot_PointerToPointer_IsError(t *testing.T) {
	real := t.TempDir()
	writeFile(t, filepath.Join(real, "taipir.toml"), "tasks_dir = \"tasks\"\n")

	middle := t.TempDir()
	writeFile(t, filepath.Join(middle, "taipir.toml"), "project_dir = "+quoted(real)+"\n")

	start := t.TempDir()
	writeFile(t, filepath.Join(start, "taipir.toml"), "project_dir = "+quoted(middle)+"\n")

	_, err := FindProjectRoot(start)
	if err == nil {
		t.Fatal("expected an error for a pointer chain (pointer -> pointer), got nil")
	}
}

func TestFindProjectRoot_MixedFields_IsError(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "taipir.toml"), "project_dir = \"../other\"\ntasks_dir = \"tasks\"\n")

	_, err := FindProjectRoot(dir)
	if err == nil {
		t.Fatal("expected an error when project_dir is mixed with other config fields, got nil")
	}
	if !strings.Contains(err.Error(), "project_dir") {
		t.Errorf("expected error to mention project_dir, got: %v", err)
	}
}

// A legacy taipir.toml is still a project root: it has to be found before
// Load can refuse it, or 'taipir migrate' could never reach it.
func TestFindProjectRoot_LegacyConfigIsStillAProject(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "taipir.toml"), "lanes = [\"todo\"]\n\n[boards.proja]\nlanes = [\"triage\"]\n")

	got, err := FindProjectRoot(dir)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if got.Dir != dir {
		t.Errorf("Dir = %q, want %q", got.Dir, dir)
	}
}

func TestFindProjectRoot_PointerWithLegacyKey_IsError(t *testing.T) {
	target := t.TempDir()
	writeFile(t, filepath.Join(target, "taipir.toml"), "tasks_dir = \"tasks\"\n")
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "taipir.toml"), "project_dir = "+quoted(target)+"\nlanes = [\"todo\"]\n")

	if _, err := FindProjectRoot(dir); err == nil {
		t.Fatal("expected an error for a pointer that also carries a legacy key, got nil")
	}
}

func quoted(s string) string {
	return `"` + filepath.ToSlash(s) + `"`
}
