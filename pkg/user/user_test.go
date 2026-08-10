package user

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestParse_ValidUser(t *testing.T) {
	content := `---
name: sean
kind: human
description: Project maintainer
created-at: "2026-08-10"
created-by: Claude
---

Some notes about Sean.
`
	u, err := Parse(content, "/project/users/sean/user.md")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}

	if u.Name != "sean" {
		t.Errorf("Name = %q, want %q", u.Name, "sean")
	}
	if u.Kind != KindHuman {
		t.Errorf("Kind = %q, want %q", u.Kind, KindHuman)
	}
	if u.Description != "Project maintainer" {
		t.Errorf("Description = %q, want %q", u.Description, "Project maintainer")
	}
	if u.CreatedAt != "2026-08-10" {
		t.Errorf("CreatedAt = %q, want %q", u.CreatedAt, "2026-08-10")
	}
	if u.CreatedBy != "Claude" {
		t.Errorf("CreatedBy = %q, want %q", u.CreatedBy, "Claude")
	}
	if u.FilePath != "/project/users/sean/user.md" {
		t.Errorf("FilePath = %q, want %q", u.FilePath, "/project/users/sean/user.md")
	}
	if u.Dir != filepath.Clean("/project/users/sean") {
		t.Errorf("Dir = %q, want %q", u.Dir, filepath.Clean("/project/users/sean"))
	}
	if u.BodyMD == "" {
		t.Error("BodyMD should not be empty")
	}
}

func TestParse_MissingName(t *testing.T) {
	content := "---\nkind: human\n---\n"
	u, err := Parse(content, "test.md")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	errs := u.Validate()
	if len(errs) != 1 || errs[0].Error() != `"name" is required` {
		t.Fatalf("errs = %v, want 1 error about name", errs)
	}
}

func TestParse_MissingKind(t *testing.T) {
	content := "---\nname: agent-1\n---\n"
	u, err := Parse(content, "test.md")
	if err != nil {
		t.Fatalf("unexpected parse error: %v", err)
	}
	errs := u.Validate()
	if len(errs) != 1 || errs[0].Error() != `"kind" is required` {
		t.Fatalf("errs = %v, want 1 error about kind", errs)
	}
}

func TestValidate_InvalidKind(t *testing.T) {
	u := &User{Name: "bad", Kind: "robot"}
	errs := u.Validate()
	if len(errs) != 1 {
		t.Fatalf("errs = %v, want 1 error about kind", errs)
	}
}

func TestValidate_ValidKinds(t *testing.T) {
	for _, kind := range []string{KindHuman, KindAgent} {
		u := &User{Name: "ok", Kind: kind}
		if errs := u.Validate(); len(errs) != 0 {
			t.Errorf("kind %q: unexpected errors %v", kind, errs)
		}
	}
}

func TestParse_BadYAML(t *testing.T) {
	content := "---\nname: [invalid yaml\n---\n"
	_, err := Parse(content, "test.md")
	if err == nil {
		t.Fatal("expected error for bad YAML")
	}
}

func TestParse_NoFrontmatter(t *testing.T) {
	content := `# Just a markdown file`
	_, err := Parse(content, "test.md")
	if err == nil {
		t.Fatal("expected error for missing frontmatter")
	}
}

func TestFormat_MinimalUser(t *testing.T) {
	u := User{Name: "sean", Kind: KindHuman}
	out := Format(u)

	if !strings.Contains(out, "name: sean") {
		t.Errorf("missing name field, got:\n%s", out)
	}
	if !strings.Contains(out, "kind: human") {
		t.Errorf("missing kind field, got:\n%s", out)
	}
	if strings.Contains(out, "description:") {
		t.Errorf("empty description should be omitted, got:\n%s", out)
	}
}

func TestFormat_RoundTrip(t *testing.T) {
	original := User{
		Name:        "agent-1",
		Kind:        KindAgent,
		Description: "Handles triage",
		CreatedAt:   "2026-08-10",
		CreatedBy:   "Claude",
		BodyMD:      "\n# System prompt\n\nYou triage incoming tasks.\n",
	}

	out := Format(original)
	parsed, err := Parse(out, "test.md")
	if err != nil {
		t.Fatalf("Parse(Format(...)) failed: %v\noutput:\n%s", err, out)
	}

	checks := []struct {
		field string
		got   string
		want  string
	}{
		{"Name", parsed.Name, original.Name},
		{"Kind", parsed.Kind, original.Kind},
		{"Description", parsed.Description, original.Description},
		{"CreatedAt", parsed.CreatedAt, original.CreatedAt},
		{"CreatedBy", parsed.CreatedBy, original.CreatedBy},
	}
	for _, c := range checks {
		if c.got != c.want {
			t.Errorf("%s = %q, want %q", c.field, c.got, c.want)
		}
	}
	if strings.TrimSpace(parsed.BodyMD) != strings.TrimSpace(original.BodyMD) {
		t.Errorf("BodyMD = %q, want %q", parsed.BodyMD, original.BodyMD)
	}
}

func TestParseDir_MissingDirReturnsNilNil(t *testing.T) {
	users, err := ParseDir(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if users != nil {
		t.Errorf("users = %v, want nil for missing dir", users)
	}
}

func TestParseDir_ReadsDirectoryPerUser(t *testing.T) {
	dir := t.TempDir()

	writeUser(t, dir, "sean", "---\nname: sean\nkind: human\n---\n")
	writeUser(t, dir, "agent-1", "---\nname: agent-1\nkind: agent\n---\n")

	// A stray non-directory entry directly under users_dir should be ignored.
	if err := os.WriteFile(filepath.Join(dir, "README.md"), []byte("not a user"), 0644); err != nil {
		t.Fatalf("writing stray file: %v", err)
	}

	// A directory without a user.md should be ignored (e.g. skills/ scaffolding
	// living loose, or a half-created user).
	if err := os.MkdirAll(filepath.Join(dir, "empty-dir"), 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}

	users, err := ParseDir(dir)
	if err != nil {
		t.Fatalf("ParseDir: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("ParseDir returned %d users, want 2: %+v", len(users), users)
	}

	names := map[string]bool{}
	for _, u := range users {
		names[u.Name] = true
	}
	if !names["sean"] || !names["agent-1"] {
		t.Errorf("names = %v, want sean and agent-1", names)
	}
}

func writeUser(t *testing.T, usersDir, name, content string) {
	t.Helper()
	dir := filepath.Join(usersDir, name)
	if err := os.MkdirAll(dir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "user.md"), []byte(content), 0644); err != nil {
		t.Fatalf("writing user.md: %v", err)
	}
}
