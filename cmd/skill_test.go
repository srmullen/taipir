package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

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
