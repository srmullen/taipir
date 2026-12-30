package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// assertConfigHas checks that root's taipir.toml has each of the given lines.
func assertConfigHas(t *testing.T, root string, lines ...string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join(root, "taipir.toml"))
	if err != nil {
		t.Fatal(err)
	}
	for _, line := range lines {
		if !strings.Contains(string(data), "\n"+line+"\n") {
			t.Errorf("expected %s in taipir.toml:\n%s", line, data)
		}
	}
}

// --base-dir nests the three entity directories; everything else stays at
// the project root, and the result is a working project.
func TestInitCmd_BaseDir(t *testing.T) {
	dir := chdirTemp(t)

	mustInit(t, "--base-dir", "taipir")

	assertConfigHas(t, dir,
		`tasks_dir = "taipir/tasks"`,
		`boards_dir = "taipir/boards"`,
		`users_dir = "taipir/users"`,
		`db_path = ".taipir/index.db"`,
	)
	assertExists(t,
		filepath.Join(dir, "taipir", "tasks", "main-1.md"),
		filepath.Join(dir, "taipir", "boards", "main", "todo.md"),
		filepath.Join(dir, "taipir", "users"),
		filepath.Join(dir, ".gitignore"),
		filepath.Join(dir, ".taipir", "index.db"),
		filepath.Join(dir, ".taipir", "skill", "SKILL.md"),
	)
	for _, name := range []string{"tasks", "boards", "users"} {
		if _, err := os.Stat(filepath.Join(dir, name)); err == nil {
			t.Errorf("expected no %s directory at the project root", name)
		}
	}

	for _, args := range [][]string{
		{"lane", "workflow", "todo", "--board", "main"},
		{"show", "main-1"},
	} {
		if _, stderr, err := executeCommand(args); err != nil {
			t.Fatalf("%v: %v\nstderr: %s", args, err, stderr)
		}
	}
	for _, path := range []string{"taipir/tasks/main-1.md", "taipir/boards/main/todo.md"} {
		data, err := os.ReadFile(filepath.Join(dir, path))
		if err != nil {
			t.Fatal(err)
		}
		if !strings.Contains(string(data), "`taipir/boards/main/`") {
			t.Errorf("expected %s to name the nested board directory:\n%s", path, data)
		}
	}

	if _, stderr, err := executeCommand([]string{"build"}); err != nil {
		t.Fatalf("build: %v\nstderr: %s", err, stderr)
	}
	list, stderr, err := executeCommand([]string{"list"})
	if err != nil {
		t.Fatalf("list: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(list, "main-1") {
		t.Errorf("expected the seed task to be listed:\n%s", list)
	}
}

// Whatever form the path takes, it is cleaned and expanded into the three
// directory keys; an explicit per-directory flag is never nested.
func TestInitCmd_BaseDir_Expansion(t *testing.T) {
	abs := filepath.ToSlash(t.TempDir())
	cases := map[string]struct {
		args                 []string
		tasks, boards, users string
	}{
		"nested":        {[]string{"--base-dir", "docs/pm"}, "docs/pm/tasks", "docs/pm/boards", "docs/pm/users"},
		"cleaned":       {[]string{"--base-dir", "./taipir/"}, "taipir/tasks", "taipir/boards", "taipir/users"},
		"project root":  {[]string{"--base-dir", "."}, "tasks", "boards", "users"},
		"absolute":      {[]string{"--base-dir", abs}, abs + "/tasks", abs + "/boards", abs + "/users"},
		"outside":       {[]string{"--root", "proj", "--base-dir", "../shared"}, "../shared/tasks", "../shared/boards", "../shared/users"},
		"explicit dir":  {[]string{"--base-dir", "taipir", "--tasks-dir", "work"}, "work", "taipir/boards", "taipir/users"},
		"explicit dirs": {[]string{"--base-dir", "taipir", "--boards-dir", "b", "--users-dir", "u"}, "taipir/tasks", "b", "u"},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			root := chdirTemp(t)
			if tc.args[0] == "--root" {
				root = filepath.Join(root, tc.args[1])
			}

			mustInit(t, tc.args...)

			assertConfigHas(t, root,
				`tasks_dir = "`+tc.tasks+`"`,
				`boards_dir = "`+tc.boards+`"`,
				`users_dir = "`+tc.users+`"`,
			)
			for _, path := range []string{tc.tasks + "/main-1.md", tc.boards + "/main/todo.md", tc.users} {
				if !filepath.IsAbs(path) {
					path = filepath.Join(root, path)
				}
				assertExists(t, path)
			}
			list, stderr, err := executeCommand([]string{"list", "--root", root})
			if err != nil {
				t.Fatalf("list: %v\nstderr: %s", err, stderr)
			}
			if !strings.Contains(list, "main-1") {
				t.Errorf("expected the seed task to be listed:\n%s", list)
			}
		})
	}
}

// --db-path still moves the index, unaffected by --base-dir.
func TestInitCmd_BaseDir_DBPath(t *testing.T) {
	dir := chdirTemp(t)

	mustInit(t, "--base-dir", "taipir", "--db-path", "data/index.db")

	assertConfigHas(t, dir, `db_path = "data/index.db"`)
	assertExists(t, filepath.Join(dir, "data", "index.db"))
}

// No other command knows about a base directory.
func TestBaseDirFlag_InitOnly(t *testing.T) {
	chdirTemp(t)
	mustInit(t)

	for _, name := range []string{"build", "list", "config"} {
		if _, _, err := executeCommand([]string{name, "--base-dir", "taipir"}); err == nil {
			t.Errorf("expected %s to refuse --base-dir", name)
		}
	}
}
