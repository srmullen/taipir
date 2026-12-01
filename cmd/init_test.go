package cmd

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// chdirTemp creates a temp dir, chdirs into it for the duration of the test,
// and returns the temp dir path.
func chdirTemp(t *testing.T) string {
	t.Helper()
	dir := t.TempDir()

	origWD, err := os.Getwd()
	if err != nil {
		t.Fatalf("Getwd: %v", err)
	}
	if err := os.Chdir(dir); err != nil {
		t.Fatalf("Chdir: %v", err)
	}
	t.Cleanup(func() { os.Chdir(origWD) })

	return dir
}

// clearGitEnv unsets git's repo-specific environment variables (GIT_DIR etc.)
// for the duration of the test, so git commands find their repo from the
// working directory. Git exports these to hooks, and an inherited GIT_DIR
// would point 'git init' at the repo being pushed instead of the temp dir.
func clearGitEnv(t *testing.T) {
	t.Helper()
	out, err := exec.Command("git", "rev-parse", "--local-env-vars").Output()
	if err != nil {
		t.Fatalf("git rev-parse --local-env-vars: %v", err)
	}
	for _, name := range strings.Fields(string(out)) {
		t.Setenv(name, "") // registers restoring the original value on cleanup
		if err := os.Unsetenv(name); err != nil {
			t.Fatalf("Unsetenv %s: %v", name, err)
		}
	}
}

func TestInitCmd_Default(t *testing.T) {
	dir := chdirTemp(t)

	stdout, stderr, err := executeCommand([]string{"init"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Initialized") {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	configData, err := os.ReadFile(filepath.Join(dir, "taipir.toml"))
	if err != nil {
		t.Fatalf("taipir.toml not created: %v", err)
	}
	content := string(configData)
	if !strings.Contains(content, `tasks_dir = "tasks"`) {
		t.Errorf("expected default tasks_dir in config:\n%s", content)
	}
	if !strings.Contains(content, `boards_dir = "boards"`) {
		t.Errorf("expected default boards_dir in config:\n%s", content)
	}
	if strings.Contains(content, "lanes") || strings.Contains(content, "[boards") {
		t.Errorf("expected no lanes or [boards] keys in the generated config:\n%s", content)
	}
	if !strings.Contains(content, `users_dir = "users"`) {
		t.Errorf("expected default users_dir in config:\n%s", content)
	}
	if !strings.Contains(content, `db_path = ".taipir/index.db"`) {
		t.Errorf("expected default db_path in config:\n%s", content)
	}

	info, err := os.Stat(filepath.Join(dir, "tasks"))
	if err != nil || !info.IsDir() {
		t.Errorf("expected tasks directory to be created: %v", err)
	}

	info, err = os.Stat(filepath.Join(dir, "users"))
	if err != nil || !info.IsDir() {
		t.Errorf("expected users directory to be created: %v", err)
	}

	info, err = os.Stat(filepath.Join(dir, "boards"))
	if err != nil || !info.IsDir() {
		t.Errorf("expected boards directory to be created: %v", err)
	}

	// The project init just wrote loads: no legacy keys for the loader to
	// refuse.
	if _, stderr, err := executeCommand([]string{"list"}); err != nil {
		t.Errorf("list failed in a freshly initialized project: %v\nstderr: %s", err, stderr)
	}

	if _, err := os.Stat(filepath.Join(dir, ".taipir", "index.db")); err != nil {
		t.Errorf("expected index db to be created: %v", err)
	}

	gitignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf(".gitignore not created: %v", err)
	}
	if !strings.Contains(string(gitignore), ".taipir/") {
		t.Errorf("expected .taipir/ entry in .gitignore:\n%s", gitignore)
	}

	skill, err := os.ReadFile(filepath.Join(dir, ".taipir", "skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("expected .taipir/skill/SKILL.md to be created: %v", err)
	}
	if len(skill) == 0 {
		t.Error("expected scaffolded SKILL.md to be non-empty")
	}
	if !strings.Contains(string(skill), "lane") {
		t.Errorf("expected scaffolded SKILL.md to reference lane workflows:\n%s", skill)
	}
}

func TestInitCmd_FlagOverrides(t *testing.T) {
	dir := chdirTemp(t)

	_, stderr, err := executeCommand([]string{"init", "--tasks-dir", "my-tasks", "--boards-dir", "my-boards", "--users-dir", "my-users", "--db-path", "data/tasks.db"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	content, err := os.ReadFile(filepath.Join(dir, "taipir.toml"))
	if err != nil {
		t.Fatalf("taipir.toml not created: %v", err)
	}
	if !strings.Contains(string(content), `tasks_dir = "my-tasks"`) {
		t.Errorf("expected overridden tasks_dir in config:\n%s", content)
	}
	if !strings.Contains(string(content), `users_dir = "my-users"`) {
		t.Errorf("expected overridden users_dir in config:\n%s", content)
	}
	if !strings.Contains(string(content), `db_path = "data/tasks.db"`) {
		t.Errorf("expected overridden db_path in config:\n%s", content)
	}

	if _, err := os.Stat(filepath.Join(dir, "my-tasks")); err != nil {
		t.Errorf("expected my-tasks directory to be created: %v", err)
	}
	if !strings.Contains(string(content), `boards_dir = "my-boards"`) {
		t.Errorf("expected overridden boards_dir in config:\n%s", content)
	}
	if _, err := os.Stat(filepath.Join(dir, "my-boards")); err != nil {
		t.Errorf("expected my-boards directory to be created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "my-users")); err != nil {
		t.Errorf("expected my-users directory to be created: %v", err)
	}
	if _, err := os.Stat(filepath.Join(dir, "data", "tasks.db")); err != nil {
		t.Errorf("expected db to be created at overridden path: %v", err)
	}

	gitignore, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf(".gitignore not created: %v", err)
	}
	if !strings.Contains(string(gitignore), "data/") {
		t.Errorf("expected data/ entry in .gitignore:\n%s", gitignore)
	}
}

func TestInitCmd_NoForce_IsNoop(t *testing.T) {
	dir := chdirTemp(t)

	if _, _, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	// Hand-edit the config to prove a second run leaves it alone.
	configPath := filepath.Join(dir, "taipir.toml")
	customContent := "# hand edited\ntasks_dir = \"custom\"\n"
	if err := os.WriteFile(configPath, []byte(customContent), 0644); err != nil {
		t.Fatalf("writing custom config: %v", err)
	}

	stdout, stderr, err := executeCommand([]string{"init"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "already initialized") {
		t.Errorf("expected already-initialized message:\n%s", stdout)
	}

	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("reading config after no-op init: %v", err)
	}
	if string(after) != customContent {
		t.Errorf("expected taipir.toml to be untouched, got:\n%s", after)
	}
}

func TestInitCmd_Force_Overwrites(t *testing.T) {
	dir := chdirTemp(t)

	if _, _, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("first init failed: %v", err)
	}

	configPath := filepath.Join(dir, "taipir.toml")
	if err := os.WriteFile(configPath, []byte("# hand edited\ntasks_dir = \"custom\"\n"), 0644); err != nil {
		t.Fatalf("writing custom config: %v", err)
	}

	_, stderr, err := executeCommand([]string{"init", "--force", "--tasks-dir", "reset-tasks", "--users-dir", "reset-users"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	after, err := os.ReadFile(configPath)
	if err != nil {
		t.Fatalf("reading config after forced init: %v", err)
	}
	if !strings.Contains(string(after), `tasks_dir = "reset-tasks"`) {
		t.Errorf("expected forced config to reflect new tasks_dir:\n%s", after)
	}
	if !strings.Contains(string(after), `users_dir = "reset-users"`) {
		t.Errorf("expected forced config to reflect new users_dir:\n%s", after)
	}
}

func TestInitCmd_AppendsToExistingGitignore(t *testing.T) {
	dir := chdirTemp(t)

	existing := "node_modules/\n*.log\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(existing), 0644); err != nil {
		t.Fatalf("writing existing .gitignore: %v", err)
	}

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("reading .gitignore: %v", err)
	}
	if !strings.Contains(string(content), "node_modules/") || !strings.Contains(string(content), "*.log") {
		t.Errorf("expected existing .gitignore entries to be preserved:\n%s", content)
	}
	if !strings.Contains(string(content), ".taipir/") {
		t.Errorf("expected .taipir/ entry to be appended:\n%s", content)
	}
}

func TestInitCmd_GitignoreAlreadyHasEntry_Noop(t *testing.T) {
	dir := chdirTemp(t)

	existing := "node_modules/\n.taipir/\n"
	if err := os.WriteFile(filepath.Join(dir, ".gitignore"), []byte(existing), 0644); err != nil {
		t.Fatalf("writing existing .gitignore: %v", err)
	}

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	content, err := os.ReadFile(filepath.Join(dir, ".gitignore"))
	if err != nil {
		t.Fatalf("reading .gitignore: %v", err)
	}
	if string(content) != existing {
		t.Errorf(".gitignore should be untouched when entry already present:\ngot:  %q\nwant: %q", content, existing)
	}
}

// TestInitCmd_SkillFileNotGitignored guards against the scaffolded
// .taipir/skill/SKILL.md being swept up by the .gitignore entry that
// ignores the derived index database, which by default lives in the same
// .taipir/ directory. Unlike the database, SKILL.md is meant to be
// committed, so it must remain trackable. Uses a real git repo and 'git
// check-ignore' rather than re-deriving gitignore pattern semantics in the
// test itself.
func TestInitCmd_SkillFileNotGitignored(t *testing.T) {
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not available")
	}

	clearGitEnv(t)
	dir := chdirTemp(t)

	if out, err := exec.Command("git", "init").CombinedOutput(); err != nil {
		t.Fatalf("git init: %v\n%s", err, out)
	}

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	skillPath := filepath.Join(dir, ".taipir", "skill", "SKILL.md")
	if err := exec.Command("git", "check-ignore", "--quiet", skillPath).Run(); err == nil {
		t.Error("expected .taipir/skill/SKILL.md to NOT be gitignored, but git check-ignore found it ignored")
	}

	dbPath := filepath.Join(dir, ".taipir", "index.db")
	if err := exec.Command("git", "check-ignore", "--quiet", dbPath).Run(); err != nil {
		t.Error("expected .taipir/index.db to still be gitignored")
	}
}

// TestInitCmd_ScaffoldsBoard: a fresh project has one board, "main", with a
// single todo lane whose Lane workflow teaches how to add lanes, and a seed
// task on that board and lane asking for the project's lanes to be defined.
func TestInitCmd_ScaffoldsBoard(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	entries, err := os.ReadDir(filepath.Join(dir, "boards"))
	if err != nil {
		t.Fatalf("reading boards dir: %v", err)
	}
	if len(entries) != 1 || entries[0].Name() != "main" || !entries[0].IsDir() {
		t.Fatalf("expected exactly one board directory, main, got %v", entries)
	}
	laneFiles, err := os.ReadDir(filepath.Join(dir, "boards", "main"))
	if err != nil {
		t.Fatalf("reading board dir: %v", err)
	}
	if len(laneFiles) != 1 || laneFiles[0].Name() != "todo.md" {
		t.Fatalf("expected a single todo.md Lane file, got %v", laneFiles)
	}

	workflow, stderr, err := executeCommand([]string{"lane", "workflow", "todo", "--board", "main"})
	if err != nil {
		t.Fatalf("lane workflow failed: %v\nstderr: %s", err, stderr)
	}
	for _, want := range []string{
		"boards/main/",   // lanes are files in the board directory
		"<lane>.md",      // flat Lane file form
		"<lane>/lane.md", // directory Lane file form
		"order:",
		"completed:",
	} {
		if !strings.Contains(workflow, want) {
			t.Errorf("expected todo Lane workflow to mention %q:\n%s", want, workflow)
		}
	}

	// build on the fresh project succeeds and list shows the seed task in
	// the scaffolded board and lane.
	if _, stderr, err := executeCommand([]string{"build"}); err != nil {
		t.Fatalf("build failed in a freshly initialized project: %v\nstderr: %s", err, stderr)
	}
	list, stderr, err := executeCommand([]string{"list", "--board", "main", "--lane", "todo"})
	if err != nil {
		t.Fatalf("list failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(list, "main-1") {
		t.Errorf("expected seed task main-1 in list output:\n%s", list)
	}

	seed, stderr, err := executeCommand([]string{"show", "main-1"})
	if err != nil {
		t.Fatalf("show failed: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(strings.ToLower(seed), "lanes") || !strings.Contains(seed, "workflow") {
		t.Errorf("expected the seed task to ask for lanes and their workflows to be defined:\n%s", seed)
	}
}
