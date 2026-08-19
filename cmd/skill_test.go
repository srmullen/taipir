package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// mustWriteFile writes content to path, creating any missing parent
// directories.
func mustWriteFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(path, []byte(content), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
}

func TestSkillInstallCmd_Success(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}

	canonical, err := os.ReadFile(filepath.Join(dir, ".taipir", "skill", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading canonical skill: %v", err)
	}

	target := filepath.Join(dir, "runtime")
	stdout, stderr, err := executeCommand([]string{"skill", "install", "--target", target})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, "Installed") {
		t.Errorf("expected success message in stdout:\n%s", stdout)
	}

	installed, err := os.ReadFile(filepath.Join(target, "taipir-execution", "SKILL.md"))
	if err != nil {
		t.Fatalf("expected <target>/taipir-execution/SKILL.md to be created: %v", err)
	}
	if string(installed) != string(canonical) {
		t.Errorf("installed content does not match canonical:\ninstalled: %q\ncanonical: %q", installed, canonical)
	}
}

func TestSkillInstallCmd_MissingTarget(t *testing.T) {
	chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}

	_, _, err := executeCommand([]string{"skill", "install"})
	if err == nil {
		t.Fatal("expected an error when --target is omitted, got nil")
	}
	if !strings.Contains(err.Error(), `"target" is required`) {
		t.Errorf("expected a clear usage error, got: %v", err)
	}
}

func TestSkillInstallCmd_NoCanonicalSkill(t *testing.T) {
	dir := chdirTemp(t)
	// A project exists (so config resolution succeeds) but 'taipir init'
	// was never run against it, so no canonical .taipir/skill/SKILL.md has
	// been scaffolded.
	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks\"\n"), 0644); err != nil {
		t.Fatalf("writing taipir.toml: %v", err)
	}

	_, _, err := executeCommand([]string{"skill", "install", "--target", filepath.Join(dir, "runtime")})
	if err == nil {
		t.Fatal("expected an error when no canonical skill exists, got nil")
	}
	if !strings.Contains(err.Error(), "no canonical Execution skill found") || !strings.Contains(err.Error(), "taipir init") {
		t.Errorf("expected a clear error pointing at 'taipir init', got: %v", err)
	}
}

func TestSkillInstallCmd_WithUser_MultiFileSkill(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}
	if _, stderr, err := executeCommand([]string{"user", "create", "--name", "triage-bot", "--kind", "agent"}); err != nil {
		t.Fatalf("user create failed: %v\nstderr: %s", err, stderr)
	}

	skillsDir := filepath.Join(dir, "users", "triage-bot", "skills")
	mustWriteFile(t, filepath.Join(skillsDir, "triage", "SKILL.md"), "# Triage")
	mustWriteFile(t, filepath.Join(skillsDir, "triage", "scripts", "run.sh"), "#!/bin/sh\necho hi")

	target := filepath.Join(dir, "runtime")
	stdout, stderr, err := executeCommand([]string{"skill", "install", "--target", target, "--user", "triage-bot"})
	if err != nil {
		t.Fatalf("unexpected error: %v\nstderr: %s", err, stderr)
	}
	if !strings.Contains(stdout, `Installed skill "triage"`) {
		t.Errorf("expected skill install message in stdout:\n%s", stdout)
	}

	if _, err := os.Stat(filepath.Join(target, "taipir-execution", "SKILL.md")); err != nil {
		t.Errorf("expected Execution skill to still be installed alongside --user: %v", err)
	}

	md, err := os.ReadFile(filepath.Join(target, "triage", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading installed SKILL.md: %v", err)
	}
	if string(md) != "# Triage" {
		t.Errorf("SKILL.md content = %q, want %q", md, "# Triage")
	}

	script, err := os.ReadFile(filepath.Join(target, "triage", "scripts", "run.sh"))
	if err != nil {
		t.Fatalf("reading installed scripts/run.sh: %v", err)
	}
	if string(script) != "#!/bin/sh\necho hi" {
		t.Errorf("scripts/run.sh content = %q, want the source bytes exactly", script)
	}
}

func TestSkillInstallCmd_WithUser_OverwritesOnRerun(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}
	if _, stderr, err := executeCommand([]string{"user", "create", "--name", "triage-bot", "--kind", "agent"}); err != nil {
		t.Fatalf("user create failed: %v\nstderr: %s", err, stderr)
	}

	skillPath := filepath.Join(dir, "users", "triage-bot", "skills", "triage", "SKILL.md")
	mustWriteFile(t, skillPath, "# Triage v1")

	target := filepath.Join(dir, "runtime")
	if _, stderr, err := executeCommand([]string{"skill", "install", "--target", target, "--user", "triage-bot"}); err != nil {
		t.Fatalf("first install failed: %v\nstderr: %s", err, stderr)
	}

	mustWriteFile(t, skillPath, "# Triage v2")
	if _, stderr, err := executeCommand([]string{"skill", "install", "--target", target, "--user", "triage-bot"}); err != nil {
		t.Fatalf("second install failed: %v\nstderr: %s", err, stderr)
	}

	got, err := os.ReadFile(filepath.Join(target, "triage", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading installed SKILL.md: %v", err)
	}
	if string(got) != "# Triage v2" {
		t.Errorf("installed content = %q, want the overwritten %q (copy, not symlink)", got, "# Triage v2")
	}
}

func TestSkillInstallCmd_UserOmitted_UnchangedBehavior(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}
	if _, stderr, err := executeCommand([]string{"user", "create", "--name", "triage-bot", "--kind", "agent"}); err != nil {
		t.Fatalf("user create failed: %v\nstderr: %s", err, stderr)
	}
	mustWriteFile(t, filepath.Join(dir, "users", "triage-bot", "skills", "triage", "SKILL.md"), "# Triage")

	target := filepath.Join(dir, "runtime")
	if _, stderr, err := executeCommand([]string{"skill", "install", "--target", target}); err != nil {
		t.Fatalf("install failed: %v\nstderr: %s", err, stderr)
	}

	if _, err := os.Stat(filepath.Join(target, "taipir-execution", "SKILL.md")); err != nil {
		t.Errorf("expected Execution skill to be installed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(target, "triage")); !os.IsNotExist(err) {
		t.Errorf("expected no agent skills copied without --user, stat err = %v", err)
	}
}

func TestSkillInstallCmd_UserNotFound(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}

	target := filepath.Join(dir, "runtime")
	_, _, err := executeCommand([]string{"skill", "install", "--target", target, "--user", "ghost"})
	if err == nil {
		t.Fatal("expected an error for a nonexistent user, got nil")
	}
	if !strings.Contains(err.Error(), "not found") {
		t.Errorf("expected a clear not-found error, got: %v", err)
	}
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Errorf("expected no partial install for a nonexistent user, but %s exists", target)
	}
}

func TestSkillInstallCmd_UserIsHuman(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}
	if _, stderr, err := executeCommand([]string{"user", "create", "--name", "sean", "--kind", "human"}); err != nil {
		t.Fatalf("user create failed: %v\nstderr: %s", err, stderr)
	}

	target := filepath.Join(dir, "runtime")
	_, _, err := executeCommand([]string{"skill", "install", "--target", target, "--user", "sean"})
	if err == nil {
		t.Fatal("expected an error for a human-kind user, got nil")
	}
	if _, statErr := os.Stat(target); !os.IsNotExist(statErr) {
		t.Errorf("expected no partial install for a human-kind user, but %s exists", target)
	}
}

func TestSkillInstallCmd_UserWithNoSkillsDir(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}
	if _, stderr, err := executeCommand([]string{"user", "create", "--name", "empty-bot", "--kind", "agent"}); err != nil {
		t.Fatalf("user create failed: %v\nstderr: %s", err, stderr)
	}

	target := filepath.Join(dir, "runtime")
	stdout, stderr, err := executeCommand([]string{"skill", "install", "--target", target, "--user", "empty-bot"})
	if err != nil {
		t.Fatalf("expected success for an agent with no skills/ directory, got error: %v\nstderr: %s", err, stderr)
	}
	if strings.Contains(stdout, "Installed skill ") {
		t.Errorf("expected zero skills copied, got:\n%s", stdout)
	}
	if _, err := os.Stat(filepath.Join(target, "taipir-execution", "SKILL.md")); err != nil {
		t.Errorf("expected Execution skill to still be installed: %v", err)
	}
}

func TestSkillInstallCmd_TwoTargetsIndependent(t *testing.T) {
	dir := chdirTemp(t)

	if _, stderr, err := executeCommand([]string{"init"}); err != nil {
		t.Fatalf("init failed: %v\nstderr: %s", err, stderr)
	}

	targetA := filepath.Join(dir, "runtime-a")
	targetB := filepath.Join(dir, "runtime-b")

	if _, stderr, err := executeCommand([]string{"skill", "install", "--target", targetA}); err != nil {
		t.Fatalf("first install failed: %v\nstderr: %s", err, stderr)
	}
	contentA, err := os.ReadFile(filepath.Join(targetA, "taipir-execution", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading first install's content: %v", err)
	}

	if _, stderr, err := executeCommand([]string{"skill", "install", "--target", targetB}); err != nil {
		t.Fatalf("second install failed: %v\nstderr: %s", err, stderr)
	}

	// The first target must be untouched by the second run.
	contentAAfter, err := os.ReadFile(filepath.Join(targetA, "taipir-execution", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading first install's content after second run: %v", err)
	}
	if string(contentAAfter) != string(contentA) {
		t.Errorf("first target's content changed after installing to a second target")
	}

	contentB, err := os.ReadFile(filepath.Join(targetB, "taipir-execution", "SKILL.md"))
	if err != nil {
		t.Fatalf("reading second install's content: %v", err)
	}
	if string(contentB) != string(contentA) {
		t.Errorf("second target's content does not match the first's")
	}
}
