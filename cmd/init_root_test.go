package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mustInit runs 'taipir init' with args and returns its output.
func mustInit(t *testing.T, args ...string) (stdout, stderr string) {
	t.Helper()
	stdout, stderr, err := executeCommand(append([]string{"init"}, args...))
	if err != nil {
		t.Fatalf("init %v: %v\nstderr: %s", args, err, stderr)
	}
	return stdout, stderr
}

func assertExists(t *testing.T, paths ...string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Stat(path); err != nil {
			t.Errorf("expected %s to exist: %v", path, err)
		}
	}
}

func assertEmptyDir(t *testing.T, dir string) {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, e := range entries {
		t.Errorf("expected nothing in %s, found %s", dir, e.Name())
	}
}

// --root names the exact project root: everything is scaffolded there,
// creating missing parents, and nothing lands in the current directory.
func TestInitCmd_Root_CreatesProjectThere(t *testing.T) {
	cwd := chdirTemp(t)
	root := filepath.Join(t.TempDir(), "missing", "proj")

	mustInit(t, "--root", root)

	assertExists(t,
		filepath.Join(root, "taipir.toml"),
		filepath.Join(root, "tasks", "main-1.md"),
		filepath.Join(root, "boards", "main", "todo.md"),
		filepath.Join(root, "users"),
		filepath.Join(root, ".taipir", "index.db"),
		filepath.Join(root, ".taipir", "skill", "SKILL.md"),
		filepath.Join(root, ".gitignore"),
	)
	assertEmptyDir(t, cwd)
}

// A relative --root is relative to the current directory; relative paths in
// the other flags are relative to --root.
func TestInitCmd_Root_RelativePaths(t *testing.T) {
	cwd := chdirTemp(t)

	mustInit(t, "--root", "proj", "--tasks-dir", "work", "--db-path", "data/index.db")

	root := filepath.Join(cwd, "proj")
	assertExists(t,
		filepath.Join(root, "taipir.toml"),
		filepath.Join(root, "work", "main-1.md"),
		filepath.Join(root, "data", "index.db"),
	)
	entries, err := os.ReadDir(cwd)
	if err != nil {
		t.Fatal(err)
	}
	if len(entries) != 1 {
		t.Errorf("expected only proj in the current directory, got %v", entries)
	}

	list, stderr, err := executeCommand([]string{"list", "--root", "proj"})
	if err != nil {
		t.Fatalf("list: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(list, "main-1") {
		t.Errorf("expected the seed task to be listed:\n%s", list)
	}
}

// A project in a parent directory does not capture init.
func TestInitCmd_Root_IgnoresParentProject(t *testing.T) {
	parent := chdirTemp(t)
	mustInit(t)
	before := readTree(t, parent)

	mustInit(t, "--root", "nested")

	assertExists(t, filepath.Join(parent, "nested", "taipir.toml"))
	after := readTree(t, parent)
	for path, content := range before {
		if after[path] != content {
			t.Errorf("init --root nested changed the parent project's %s", path)
		}
	}
}

// The already-initialized check and --force look at the taipir.toml in
// --root, not at one in the current directory. A pointer there is
// overwritten, not followed.
func TestInitCmd_Root_ForceAppliesThere(t *testing.T) {
	cwd := chdirTemp(t)
	const existing = "project_dir = \"../elsewhere\"\n"
	rootConfig := filepath.Join(cwd, "proj", "taipir.toml")
	cwdConfig := filepath.Join(cwd, "taipir.toml")
	if err := os.Mkdir(filepath.Join(cwd, "proj"), 0755); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{rootConfig, cwdConfig} {
		if err := os.WriteFile(path, []byte(existing), 0644); err != nil {
			t.Fatal(err)
		}
	}
	read := func(path string) string {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		return string(data)
	}

	stdout, _ := mustInit(t, "--root", "proj")
	if !strings.Contains(stdout, "already initialized") {
		t.Errorf("expected an already-initialized message, got:\n%s", stdout)
	}
	if got := read(rootConfig); got != existing {
		t.Errorf("init without --force rewrote the config:\n%s", got)
	}

	mustInit(t, "--root", "proj", "--force")
	if got := read(rootConfig); !strings.Contains(got, `tasks_dir = "tasks"`) {
		t.Errorf("init --force did not rewrite the config in --root:\n%s", got)
	}
	if got := read(cwdConfig); got != existing {
		t.Errorf("init --root proj --force touched the current directory's config:\n%s", got)
	}
	if _, err := os.Stat(filepath.Join(cwd, "elsewhere")); err == nil {
		t.Error("init followed the pointer")
	}
}
