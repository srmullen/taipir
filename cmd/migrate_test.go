package cmd

import (
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// writeProject chdirs into a fresh temp directory and writes files (paths
// relative to it) there, the way a project is laid out by hand. It returns
// the directory.
func writeProject(t *testing.T, files map[string]string) string {
	t.Helper()
	dir := chdirTemp(t)
	writeBoards(t, dir, files)
	return dir
}

// snapshot reads every file under dir (skipping the derived .taipir index)
// into a map of slash-separated relative path to content.
func snapshot(t *testing.T, dir string) map[string]string {
	t.Helper()
	files := map[string]string{}
	err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == ".taipir" {
				return filepath.SkipDir
			}
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		files[filepath.ToSlash(rel)] = string(data)
		return nil
	})
	if err != nil {
		t.Fatalf("walking %s: %v", dir, err)
	}
	return files
}

// assertUnchanged fails when dir's files differ from the before snapshot.
func assertUnchanged(t *testing.T, dir string, before map[string]string) {
	t.Helper()
	after := snapshot(t, dir)
	for path, content := range before {
		got, ok := after[path]
		if !ok {
			t.Errorf("%s was removed", path)
		} else if got != content {
			t.Errorf("%s was changed to:\n%s", path, got)
		}
	}
	for path := range after {
		if _, ok := before[path]; !ok {
			t.Errorf("%s was created", path)
		}
	}
}

// paths returns the sorted keys of a snapshot.
func paths(files map[string]string) []string {
	out := make([]string, 0, len(files))
	for p := range files {
		out = append(out, p)
	}
	sort.Strings(out)
	return out
}

// legacyProject is a project in the pre-ADR-0028 layout: lanes and boards
// declared in taipir.toml, tasks in per-board directories, and lane
// workflows in workflows/<lane>.md side files.
var legacyProject = map[string]string{
	"taipir.toml": `# My project
title = "Legacy"

# Where tasks live
tasks_dir = "tasks"
users_dir = "users"

# Ordered list of board lanes.
lanes = [
    { name = "backlog", hidden = true },
    "todo",
    "in-progress",
    "done",
    "cancelled",
]

[executors.local]
script_dir = "scripts" # where scripts live

# The support board
[boards.support]
dir = "support-tickets"
prefix = "sup"
lanes = ["inbox", "done"]

[boards.ops]
lanes = ["queue", { name = "archive", hidden = true }]
`,
	"tasks/write-docs.md":                      "---\nname: write-docs\ndescription: Write the docs\nlane: todo\ncustom-field: kept\n---\n\nDocs body.\n",
	"tasks/old-idea.md":                        "---\nname: old-idea\nlane: backlog\n---\n",
	"tasks/workflows/todo.md":                  "# Todo\n\nPick up and start work.\n",
	"tasks/support-tickets/sup-1.md":           "---\nname: sup-1\nlane: inbox\n---\n\nHelp!\n",
	"tasks/support-tickets/workflows/inbox.md": "Triage within a day.\n",
	"tasks/ops/rotate-keys.md":                 "---\nname: rotate-keys\nlane: archive\n---\n",
	"users/sam/user.md":                        "---\nname: sam\nkind: human\n---\n",
}

func TestMigrateCmd_RefusesProjectWithNoLegacyKeys(t *testing.T) {
	dir := writeProject(t, map[string]string{
		"taipir.toml":         "title = \"Modern\"\ntasks_dir = \"tasks\"\n",
		"tasks/a.md":          "---\nname: a\nlane: todo\n---\n",
		"boards/main/todo.md": "---\norder: 1\n---\n",
	})
	before := snapshot(t, dir)

	_, _, err := executeCommand([]string{"migrate", "--default-board", "main"})
	if err == nil {
		t.Fatal("expected migrate to refuse a project with no legacy keys")
	}
	if !strings.Contains(err.Error(), "nothing to migrate") {
		t.Errorf("error = %v, want it to say there is nothing to migrate", err)
	}
	assertUnchanged(t, dir, before)
}

func TestMigrateCmd_RequiresDefaultBoardBeforeChangingAnything(t *testing.T) {
	dir := writeProject(t, legacyProject)
	before := snapshot(t, dir)

	_, _, err := executeCommand([]string{"migrate"})
	if err == nil {
		t.Fatal("expected migrate to fail without --default-board")
	}
	if !strings.Contains(err.Error(), "--default-board") {
		t.Errorf("error = %v, want it to name --default-board", err)
	}
	assertUnchanged(t, dir, before)
}

func TestMigrateCmd_DefaultBoardNotNeededWithoutDefaultTasksOrLanes(t *testing.T) {
	dir := writeProject(t, map[string]string{
		"taipir.toml":         "[boards.ops]\nlanes = [\"queue\", \"done\"]\n",
		"tasks/ops/rotate.md": "---\nname: rotate\nlane: queue\n---\n",
	})

	_, stderr, err := executeCommand([]string{"migrate"})
	if err != nil {
		t.Fatalf("migrate: %v\nstderr: %s", err, stderr)
	}
	got := snapshot(t, dir)
	want := []string{"boards/ops/done.md", "boards/ops/queue.md", "taipir.toml", "tasks/rotate.md"}
	if strings.Join(paths(got), "\n") != strings.Join(want, "\n") {
		t.Errorf("files = %v, want %v", paths(got), want)
	}
}

func TestMigrateCmd_ConvertsLegacyProject(t *testing.T) {
	dir := writeProject(t, legacyProject)

	stdout, stderr, err := executeCommand([]string{"migrate", "--default-board", "main"})
	if err != nil {
		t.Fatalf("migrate: %v\nstderr: %s", err, stderr)
	}

	want := map[string]string{
		// lanes and [boards] are gone, boards_dir is added, and everything
		// else — comments included — is still there.
		"taipir.toml": `# My project
title = "Legacy"

# Where tasks live
tasks_dir = "tasks"

# Directory of boards: one subdirectory per board, holding its Lane files
boards_dir = "boards"

users_dir = "users"

[executors.local]
script_dir = "scripts" # where scripts live
`,
		// The old default board, named by --default-board. Its prefix was
		// the tasks directory's name, so that is carried over.
		"boards/main/board.md":       "---\nprefix: tasks\n---\n",
		"boards/main/backlog.md":     "---\norder: 1\n---\n",
		"boards/main/todo.md":        "---\norder: 2\n---\n\n# Todo\n\nPick up and start work.\n",
		"boards/main/in-progress.md": "---\norder: 3\n---\n",
		"boards/main/done.md":        "---\norder: 4\ncompleted: true\n---\n",
		"boards/main/cancelled.md":   "---\norder: 5\n---\n",
		// A named board with a prefix override and its own directory.
		"boards/support/board.md": "---\nprefix: sup\n---\n",
		"boards/support/inbox.md": "---\norder: 1\n---\n\nTriage within a day.\n",
		"boards/support/done.md":  "---\norder: 2\ncompleted: true\n---\n",
		// A named board whose prefix was its own name needs no board.md.
		"boards/ops/queue.md":   "---\norder: 1\n---\n",
		"boards/ops/archive.md": "---\norder: 2\n---\n",
		// Every task is in the flat tasks_dir, naming its old board.
		"tasks/write-docs.md":  "---\nname: write-docs\ndescription: Write the docs\nboard: main\nlane: todo\ncustom-field: kept\n---\n\nDocs body.\n",
		"tasks/old-idea.md":    "---\nname: old-idea\nboard: main\nlane: backlog\n---\n",
		"tasks/sup-1.md":       "---\nname: sup-1\nboard: support\nlane: inbox\n---\n\nHelp!\n",
		"tasks/rotate-keys.md": "---\nname: rotate-keys\nboard: ops\nlane: archive\n---\n",
		"users/sam/user.md":    "---\nname: sam\nkind: human\n---\n",
	}
	got := snapshot(t, dir)
	for path, content := range want {
		if g, ok := got[path]; !ok {
			t.Errorf("%s is missing", path)
		} else if g != content {
			t.Errorf("%s =\n%s\nwant:\n%s", path, g, content)
		}
	}
	for path := range got {
		if _, ok := want[path]; !ok {
			t.Errorf("unexpected file %s", path)
		}
	}

	for _, w := range []string{
		"main", "support", "ops",
		"4 tasks",
		`boards_dir = "boards"`,
	} {
		if !strings.Contains(stdout, w) {
			t.Errorf("stdout missing %q:\n%s", w, stdout)
		}
	}

	// The index was rebuilt: list works straight away and shows the same
	// tasks in the same lanes, now with their boards.
	list, stderr, err := executeCommand([]string{"list"})
	if err != nil {
		t.Fatalf("list after migrate: %v\nstderr: %s", err, stderr)
	}
	rows := map[string]string{}
	for _, line := range strings.Split(strings.TrimSpace(list), "\n")[1:] {
		f := strings.Fields(line)
		rows[f[0]] = f[1] + " " + f[2]
	}
	wantRows := map[string]string{
		"write-docs":  "todo main",
		"old-idea":    "backlog main",
		"sup-1":       "inbox support",
		"rotate-keys": "archive ops",
	}
	if len(rows) != len(wantRows) {
		t.Errorf("list shows %d tasks, want %d:\n%s", len(rows), len(wantRows), list)
	}
	for name, w := range wantRows {
		if rows[name] != w {
			t.Errorf("list: %s is in %q, want %q", name, rows[name], w)
		}
	}

	// The lane workflow that was a side file is now the Lane file's body.
	workflow, _, err := executeCommand([]string{"lane", "workflow", "inbox", "--board", "support"})
	if err != nil {
		t.Fatalf("lane workflow after migrate: %v", err)
	}
	if workflow != "Triage within a day.\n" {
		t.Errorf("lane workflow = %q", workflow)
	}

	// Running it again finds nothing legacy and changes nothing.
	_, _, err = executeCommand([]string{"migrate", "--default-board", "main"})
	if err == nil || !strings.Contains(err.Error(), "nothing to migrate") {
		t.Errorf("second migrate: err = %v, want a refusal", err)
	}
	assertUnchanged(t, dir, got)
}

// The old completion logic fell back to the second-to-last lane when no
// lane was called done/complete/finished/shipped.
func TestMigrateCmd_CompletedFallsBackToSecondToLastLane(t *testing.T) {
	dir := writeProject(t, map[string]string{
		"taipir.toml": "lanes = [\"open\", \"closed\", \"dropped\"]\n",
		"tasks/a.md":  "---\nname: a\nlane: open\n---\n",
	})

	_, stderr, err := executeCommand([]string{"migrate", "--default-board", "main"})
	if err != nil {
		t.Fatalf("migrate: %v\nstderr: %s", err, stderr)
	}
	got := snapshot(t, dir)
	for path, want := range map[string]string{
		"boards/main/open.md":    "---\norder: 1\n---\n",
		"boards/main/closed.md":  "---\norder: 2\ncompleted: true\n---\n",
		"boards/main/dropped.md": "---\norder: 3\n---\n",
	} {
		if got[path] != want {
			t.Errorf("%s = %q, want %q", path, got[path], want)
		}
	}
}

// Every lane name the old heuristic recognised is completed, not just the
// first.
func TestMigrateCmd_CompletesEveryLaneTheOldHeuristicMatched(t *testing.T) {
	dir := writeProject(t, map[string]string{
		"taipir.toml": "lanes = [\"todo\", \"shipped\", \"finished\", \"cancelled\"]\n",
	})

	_, stderr, err := executeCommand([]string{"migrate", "--default-board", "main"})
	if err != nil {
		t.Fatalf("migrate: %v\nstderr: %s", err, stderr)
	}
	got := snapshot(t, dir)
	for path, want := range map[string]string{
		"boards/main/todo.md":      "---\norder: 1\n---\n",
		"boards/main/shipped.md":   "---\norder: 2\ncompleted: true\n---\n",
		"boards/main/finished.md":  "---\norder: 3\ncompleted: true\n---\n",
		"boards/main/cancelled.md": "---\norder: 4\n---\n",
	} {
		if got[path] != want {
			t.Errorf("%s = %q, want %q", path, got[path], want)
		}
	}
}

func TestMigrateCmd_FollowsPointerToTheResolvedProject(t *testing.T) {
	project := t.TempDir()
	writeBoards(t, project, map[string]string{
		"taipir.toml": "lanes = [\"todo\", \"done\"]\n",
		"tasks/a.md":  "---\nname: a\nlane: todo\n---\n",
	})
	pointer := "project_dir = " + strconv.Quote(filepath.ToSlash(project)) + "\n"
	elsewhere := writeProject(t, map[string]string{"taipir.toml": pointer})

	_, stderr, err := executeCommand([]string{"migrate", "--default-board", "main"})
	if err != nil {
		t.Fatalf("migrate: %v\nstderr: %s", err, stderr)
	}

	assertUnchanged(t, elsewhere, map[string]string{"taipir.toml": pointer})
	got := snapshot(t, project)
	if got["tasks/a.md"] != "---\nname: a\nboard: main\nlane: todo\n---\n" {
		t.Errorf("tasks/a.md = %q, want board: main added", got["tasks/a.md"])
	}
	if got["boards/main/done.md"] != "---\norder: 2\ncompleted: true\n---\n" {
		t.Errorf("boards/main/done.md = %q", got["boards/main/done.md"])
	}
	if strings.Contains(got["taipir.toml"], "lanes") || !strings.Contains(got["taipir.toml"], `boards_dir = "boards"`) {
		t.Errorf("resolved taipir.toml not rewritten:\n%s", got["taipir.toml"])
	}
}

// A problem found anywhere in the project stops the migration before the
// first file is touched.
func TestMigrateCmd_FailsBeforeChangingAnything(t *testing.T) {
	tests := map[string]struct {
		files   map[string]string
		wantErr string
	}{
		"two boards hold a task file of the same name": {
			files: map[string]string{
				"taipir.toml":    "[boards.ops]\nlanes = [\"queue\"]\n",
				"tasks/a.md":     "---\nname: a\nlane: todo\n---\n",
				"tasks/ops/a.md": "---\nname: a2\nlane: queue\n---\n",
			},
			wantErr: "a.md",
		},
		"default board name is already a named board": {
			files: map[string]string{
				"taipir.toml": "lanes = [\"todo\"]\n[boards.main]\nlanes = [\"queue\"]\n",
			},
			wantErr: `"main"`,
		},
		"a lane uses the reserved name board": {
			files: map[string]string{
				"taipir.toml": "lanes = [\"todo\", \"board\"]\n",
			},
			wantErr: `"board"`,
		},
		"boards directory already has content": {
			files: map[string]string{
				"taipir.toml":      "lanes = [\"todo\"]\n",
				"boards/x/todo.md": "",
			},
			wantErr: "boards",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := writeProject(t, tt.files)
			before := snapshot(t, dir)

			_, _, err := executeCommand([]string{"migrate", "--default-board", "main"})
			if err == nil {
				t.Fatal("expected migrate to fail")
			}
			if !strings.Contains(err.Error(), tt.wantErr) {
				t.Errorf("error = %v, want it to mention %s", err, tt.wantErr)
			}
			assertUnchanged(t, dir, before)
		})
	}
}

// taipir.toml is edited as text: only the legacy keys go, however they
// were written, and boards_dir lands among the top-level keys.
func TestMigrateCmd_RewritesConfigShapes(t *testing.T) {
	const added = "# Directory of boards: one subdirectory per board, holding its Lane files\n"
	tests := map[string]struct{ in, want string }{
		"dotted keys and no tasks_dir": {
			in:   "title = \"T\"\nboards.ops.lanes = [\"a\", \"b\"]\nboards.ops.prefix = \"o\"\n\n[executors.local]\nscript_dir = \"s\"\n",
			want: "title = \"T\"\n\n" + added + "boards_dir = \"boards\"\n\n[executors.local]\nscript_dir = \"s\"\n",
		},
		"tasks_dir in a subdirectory puts boards beside it": {
			in:   "tasks_dir = \"pm/tasks\"\nlanes = [\n  \"a\", # first ]\n  \"b\",\n]\n",
			want: "tasks_dir = \"pm/tasks\"\n\n" + added + "boards_dir = \"pm/boards\"\n",
		},
		"boards table between other tables": {
			in:   "lanes = [\"a\"]\n\n# keep me\n[executors.local]\nscript_dir = \"s\"\n\n[boards]\n[boards.\"ops\"]\nlanes = [{ name = \"q\", hidden = true }]\n\n# and me\n[executors.other]\nscript_dir = \"o\"\n",
			want: added + "boards_dir = \"boards\"\n\n# keep me\n[executors.local]\nscript_dir = \"s\"\n\n# and me\n[executors.other]\nscript_dir = \"o\"\n",
		},
		"boards_dir already set is kept": {
			in:   "boards_dir = \"lanes-and-boards\"\nlanes = [\"a\"]\n",
			want: "boards_dir = \"lanes-and-boards\"\n",
		},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			dir := writeProject(t, map[string]string{"taipir.toml": tt.in})

			_, stderr, err := executeCommand([]string{"migrate", "--default-board", "main"})
			if err != nil {
				t.Fatalf("migrate: %v\nstderr: %s", err, stderr)
			}
			if got := snapshot(t, dir)["taipir.toml"]; got != tt.want {
				t.Errorf("taipir.toml =\n%s\nwant:\n%s", got, tt.want)
			}
			if _, stderr, err := executeCommand([]string{"list"}); err != nil {
				t.Errorf("list after migrate: %v\nstderr: %s", err, stderr)
			}
		})
	}
}
