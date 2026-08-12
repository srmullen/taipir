package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// userIsolatedDir chdirs into a fresh temp dir, writes a bare taipir.toml
// (tasks_dir/users_dir both relative, no boards — see writeIsolatedConfig's
// comment for why isolation matters), and initializes an empty index at
// dir/test.db. Returns dir, the resolved users dir, and the db path.
func userIsolatedDir(t *testing.T) (dir, usersDir, dbPath string) {
	t.Helper()
	dir = chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \".\"\nusers_dir = \"users\"\n"), 0644)
	usersDir = filepath.Join(dir, "users")
	dbPath = filepath.Join(dir, "test.db")
	initDB(t, dir, dbPath)
	return dir, usersDir, dbPath
}

func TestUserCreateCmd_WithFlags(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	stdout, stderr, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--name", "sean",
		"--kind", "human",
		"--description", "Project maintainer",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created user "sean"`) {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	data, err := os.ReadFile(filepath.Join(usersDir, "sean", "user.md"))
	if err != nil {
		t.Fatalf("user file not created: %v", err)
	}
	content := string(data)
	for _, want := range []string{"name: sean", "kind: human", "description: Project maintainer", "created-by:"} {
		if !strings.Contains(content, want) {
			t.Errorf("user file missing %q:\n%s", want, content)
		}
	}
}

func TestUserCreateCmd_UsersDirFlagOverride(t *testing.T) {
	dir, _, dbPath := userIsolatedDir(t)
	overrideDir := filepath.Join(dir, "other-users")

	stdout, stderr, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--users-dir", overrideDir,
		"--name", "sean",
		"--kind", "human",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Created user "sean"`) {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	if _, err := os.Stat(filepath.Join(overrideDir, "sean", "user.md")); err != nil {
		t.Errorf("expected user file under the --users-dir override, not the configured default: %v", err)
	}
}

func TestUserCreateCmd_AgentKind(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	_, stderr, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--name", "triage-bot",
		"--kind", "agent",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	// No skills/ scaffolding on creation, per docs/adr/0021-user-cli-surface.md.
	if _, err := os.Stat(filepath.Join(usersDir, "triage-bot", "skills")); !os.IsNotExist(err) {
		t.Errorf("expected no skills/ directory to be scaffolded, stat err = %v", err)
	}
}

func TestUserCreateCmd_RequiresName(t *testing.T) {
	_, _, dbPath := userIsolatedDir(t)

	_, _, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--kind", "human",
	})
	if err == nil {
		t.Fatal("expected error when --name is omitted, got nil")
	}
}

func TestUserCreateCmd_InvalidKind(t *testing.T) {
	_, _, dbPath := userIsolatedDir(t)

	_, stderr, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--name", "bad",
		"--kind", "robot",
	})
	if err == nil {
		t.Fatal("expected error for invalid kind, got nil")
	}
	if !strings.Contains(stderr, `"kind" must be`) {
		t.Errorf("expected kind validation message in stderr:\n%s", stderr)
	}
}

func TestUserCreateCmd_KindPrompt(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	stdin := strings.NewReader("2\n") // 1=human, 2=agent
	_, stderr, err := executeCommandWithStdin(stdin, []string{
		"user", "create",
		"--db-path", dbPath,
		"--name", "prompted-agent",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}

	data, err := os.ReadFile(filepath.Join(usersDir, "prompted-agent", "user.md"))
	if err != nil {
		t.Fatalf("user file not created: %v", err)
	}
	if !strings.Contains(string(data), "kind: agent") {
		t.Errorf("expected kind: agent from prompt selection, got:\n%s", data)
	}
}

func TestUserCreateCmd_AlreadyExists(t *testing.T) {
	_, _, dbPath := userIsolatedDir(t)

	create := func() (string, string, error) {
		return executeCommand([]string{
			"user", "create",
			"--db-path", dbPath,
			"--name", "dup",
			"--kind", "human",
		})
	}

	if _, stderr, err := create(); err != nil {
		t.Fatalf("first create failed: %v\nstderr: %s", err, stderr)
	}

	_, _, err := create()
	if err == nil {
		t.Fatal("expected error creating a duplicate user, got nil")
	}
}

func TestUserListCmd(t *testing.T) {
	_, _, dbPath := userIsolatedDir(t)

	for _, args := range [][]string{
		{"user", "create", "--db-path", dbPath, "--name", "human-1", "--kind", "human"},
		{"user", "create", "--db-path", dbPath, "--name", "agent-1", "--kind", "agent"},
		{"user", "create", "--db-path", dbPath, "--name", "agent-2", "--kind", "agent"},
	} {
		if _, stderr, err := executeCommand(args); err != nil {
			t.Fatalf("seeding user: %v\nstderr: %s", err, stderr)
		}
	}

	stdout, stderr, err := executeCommand([]string{"user", "list", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	for _, want := range []string{"human-1", "agent-1", "agent-2", "NAME", "KIND"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected %q in list output:\n%s", want, stdout)
		}
	}

	stdout, stderr, err = executeCommand([]string{"user", "list", "--db-path", dbPath, "--kind", "agent"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if strings.Contains(stdout, "human-1") {
		t.Errorf("expected --kind=agent to exclude human-1:\n%s", stdout)
	}
	if !strings.Contains(stdout, "agent-1") || !strings.Contains(stdout, "agent-2") {
		t.Errorf("expected --kind=agent to include both agents:\n%s", stdout)
	}
}

func TestUserShowCmd(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	if _, stderr, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--name", "agent-1",
		"--kind", "agent",
		"--description", "Handles triage",
	}); err != nil {
		t.Fatalf("seeding user: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := executeCommand([]string{"user", "show", "agent-1", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	for _, want := range []string{"Name:        agent-1", "Kind:        agent", "Description: Handles triage", "Skills:      none"} {
		if !strings.Contains(stdout, want) {
			t.Errorf("expected %q in show output:\n%s", want, stdout)
		}
	}

	// Once a skill exists on disk, show should report it live rather than
	// from an index, per docs/adr/0021-user-cli-surface.md.
	skillDir := filepath.Join(usersDir, "agent-1", "skills", "triage")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Triage"), 0644); err != nil {
		t.Fatalf("writing SKILL.md: %v", err)
	}

	stdout, stderr, err = executeCommand([]string{"user", "show", "agent-1", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Skills:      1") {
		t.Errorf("expected show to report 1 skill live from disk:\n%s", stdout)
	}
}

func TestUserShowCmd_HumanHasNoSkillsLine(t *testing.T) {
	_, _, dbPath := userIsolatedDir(t)

	if _, stderr, err := executeCommand([]string{
		"user", "create",
		"--db-path", dbPath,
		"--name", "sean",
		"--kind", "human",
	}); err != nil {
		t.Fatalf("seeding user: %v\nstderr: %s", err, stderr)
	}

	stdout, stderr, err := executeCommand([]string{"user", "show", "sean", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if strings.Contains(stdout, "Skills:") {
		t.Errorf("expected no Skills line for a human user:\n%s", stdout)
	}
}

func TestUserSyncCmd(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	dir := filepath.Join(usersDir, "hand-written")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	filePath := filepath.Join(dir, "user.md")
	if err := os.WriteFile(filePath, []byte("---\nname: hand-written\nkind: human\n---\n"), 0644); err != nil {
		t.Fatalf("writing user.md: %v", err)
	}

	stdout, stderr, err := executeCommand([]string{"user", "sync", filePath, "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Synced user "hand-written"`) {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	showOut, showErr, err := executeCommand([]string{"user", "show", "hand-written", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("show after sync: %v\nstderr: %s", err, showErr)
	}
	if !strings.Contains(showOut, "Name:        hand-written") {
		t.Errorf("expected synced user to be queryable:\n%s", showOut)
	}
}

func TestUserSyncCmd_ValidationFailure(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	dir := filepath.Join(usersDir, "bad")
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	filePath := filepath.Join(dir, "user.md")
	if err := os.WriteFile(filePath, []byte("---\nname: bad\n---\n"), 0644); err != nil {
		t.Fatalf("writing user.md: %v", err)
	}

	_, stderr, err := executeCommand([]string{"user", "sync", filePath, "--db-path", dbPath})
	if err == nil {
		t.Fatal("expected error for user missing required kind, got nil")
	}
	if !strings.Contains(stderr, `"kind" is required`) {
		t.Errorf("expected kind-required message in stderr:\n%s", stderr)
	}
}

func TestBuildCmd_IndexesUsers(t *testing.T) {
	dir, usersDir, dbPath := userIsolatedDir(t)
	_ = dir

	if err := os.MkdirAll(filepath.Join(usersDir, "sean"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(usersDir, "sean", "user.md"), []byte("---\nname: sean\nkind: human\n---\n"), 0644); err != nil {
		t.Fatalf("writing user.md: %v", err)
	}

	stdout, stderr, err := executeCommand([]string{"build", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Parsed 1 users from") {
		t.Errorf("expected build to report parsed users:\n%s", stdout)
	}

	listOut, listErr, err := executeCommand([]string{"user", "list", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("user list after build: %v\nstderr: %s", err, listErr)
	}
	if !strings.Contains(listOut, "sean") {
		t.Errorf("expected build to have indexed sean:\n%s", listOut)
	}
}

func TestBuildCmd_UserValidationErrors(t *testing.T) {
	_, usersDir, dbPath := userIsolatedDir(t)

	if err := os.MkdirAll(filepath.Join(usersDir, "bad"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(usersDir, "bad", "user.md"), []byte("---\nname: bad\n---\n"), 0644); err != nil {
		t.Fatalf("writing user.md: %v", err)
	}

	_, stderr, err := executeCommand([]string{"build", "--db-path", dbPath})
	if err == nil {
		t.Fatal("expected error for a user missing required kind, got nil")
	}
	if !strings.Contains(stderr, `"kind" is required`) {
		t.Errorf("expected kind-required message in stderr:\n%s", stderr)
	}
}

func TestBuildCmd_NoUsersDirStillSucceeds(t *testing.T) {
	dir := chdirTemp(t)
	os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \".\"\n"), 0644)
	dbPath := filepath.Join(dir, "test.db")

	stdout, stderr, err := executeCommand([]string{"build", "--db-path", dbPath})
	if err != nil {
		t.Fatalf("expected build to succeed with no users_dir on disk: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Parsed 0 users from") {
		t.Errorf("expected 0 users parsed:\n%s", stdout)
	}
}
