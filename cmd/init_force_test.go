package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// warnedDirs returns the directories init warned about leaving behind,
// relative to root.
func warnedDirs(t *testing.T, root, stderr string) []string {
	t.Helper()
	root, err := filepath.EvalSymlinks(root)
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, line := range strings.Split(stderr, "\n") {
		if !strings.HasPrefix(line, "warning: ") {
			continue
		}
		_, rest, ok := strings.Cut(line, root+string(filepath.Separator))
		if !ok {
			t.Fatalf("warning does not name a directory under %s: %s", root, line)
		}
		dir, _, _ := strings.Cut(rest, " ")
		dirs = append(dirs, dir)
	}
	return dirs
}

// Switching layout with --force warns about each directory of the old
// layout, and leaves its contents alone.
func TestInitCmd_Force_WarnsAboutOrphanedDirs(t *testing.T) {
	dir := chdirTemp(t)
	mustInit(t)
	before := readTree(t, dir)

	_, stderr := mustInit(t, "--force", "--base-dir", "taipir")

	if got := strings.Join(warnedDirs(t, dir, stderr), " "); got != "tasks boards users" {
		t.Errorf("warned about %q, want tasks, boards and users; stderr:\n%s", got, stderr)
	}
	after := readTree(t, dir)
	for path, content := range before {
		if path != "taipir.toml" && after[path] != content {
			t.Errorf("init --force changed %s", path)
		}
	}
	assertExists(t, filepath.Join(dir, "users"))
}

func TestInitCmd_Force_OrphanWarningCases(t *testing.T) {
	cases := map[string]struct {
		previous string   // the taipir.toml being replaced
		dirs     []string // directories that exist beforehand
		args     []string
		pointsTo string // directory to make a project, for a pointer to resolve to
		want     string // directories warned about
	}{
		"omitted keys were using the defaults": {
			previous: "title = \"Acme\"\n",
			dirs:     []string{"tasks", "boards", "users"},
			args:     []string{"--base-dir", "taipir"},
			want:     "tasks boards users",
		},
		"custom directory": {
			previous: "tasks_dir = \"work\"\n",
			dirs:     []string{"work", "boards", "users"},
			want:     "work",
		},
		"directory that does not exist": {
			previous: "tasks_dir = \"work\"\n",
		},
		"directory that only exists as a parent of the new one": {
			previous: "tasks_dir = \"work\"\n",
			args:     []string{"--tasks-dir", "work/tasks"},
		},
		"unchanged layout": {
			previous: "",
			dirs:     []string{"tasks", "boards", "users"},
		},
		"same path spelt differently": {
			previous: "tasks_dir = \"./x/../tasks/\"\n",
			dirs:     []string{"x", "tasks", "boards", "users"},
		},
		"still referenced by another key": {
			previous: "tasks_dir = \"shared\"\n",
			dirs:     []string{"shared"},
			args:     []string{"--users-dir", "shared"},
		},
		"pointer": {
			previous: "project_dir = \"other\"\n",
			pointsTo: "other",
			dirs:     []string{"tasks", "boards", "users", "other"},
			args:     []string{"--base-dir", "taipir"},
		},
		"legacy layout": {
			previous: "lanes = [\"todo\"]\n",
			dirs:     []string{"tasks", "boards", "users"},
			args:     []string{"--base-dir", "taipir"},
		},
		"unparseable": {
			previous: "tasks_dir = [oops",
			dirs:     []string{"tasks", "boards", "users"},
			args:     []string{"--base-dir", "taipir"},
		},
	}
	for name, tc := range cases {
		t.Run(name, func(t *testing.T) {
			dir := chdirTemp(t)
			for _, d := range tc.dirs {
				if err := os.Mkdir(filepath.Join(dir, d), 0755); err != nil {
					t.Fatal(err)
				}
			}
			if tc.pointsTo != "" {
				// The pointer resolves, so it is not skipped merely for
				// being broken.
				if err := os.WriteFile(filepath.Join(dir, tc.pointsTo, "taipir.toml"), nil, 0644); err != nil {
					t.Fatal(err)
				}
			}
			if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte(tc.previous), 0644); err != nil {
				t.Fatal(err)
			}

			_, stderr := mustInit(t, append([]string{"--force"}, tc.args...)...)

			if got := strings.Join(warnedDirs(t, dir, stderr), " "); got != tc.want {
				t.Errorf("warned about %q, want %q; stderr:\n%s", got, tc.want, stderr)
			}
			assertConfigHas(t, dir, `db_path = ".taipir/index.db"`)
		})
	}
}

// With no taipir.toml in the root there is no previous layout, even if a
// parent directory has a project.
func TestInitCmd_Force_NoWarningForParentProject(t *testing.T) {
	chdirTemp(t)
	mustInit(t)

	_, stderr := mustInit(t, "--force", "--root", "nested", "--base-dir", "taipir")

	if stderr != "" {
		t.Errorf("expected no warnings, got:\n%s", stderr)
	}
}

// If the new layout cannot be created, the old taipir.toml stays in effect,
// so the project keeps working and a retry still warns.
func TestInitCmd_Force_FailureKeepsPreviousConfig(t *testing.T) {
	dir := chdirTemp(t)
	mustInit(t)
	if err := os.WriteFile(filepath.Join(dir, "file"), nil, 0644); err != nil {
		t.Fatal(err)
	}

	if _, _, err := executeCommand([]string{"init", "--force", "--base-dir", "file"}); err == nil {
		t.Fatal("expected an error when --base-dir is a regular file")
	}

	assertConfigHas(t, dir, `tasks_dir = "tasks"`)
}
