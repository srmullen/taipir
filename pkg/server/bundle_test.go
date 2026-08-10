package server

import (
	"os"
	"path/filepath"
	"testing"
)

func TestEncodeSkillFile_Text(t *testing.T) {
	content, encoding := encodeSkillFile([]byte("# Hello\n\nSome markdown."))
	if encoding != "text" {
		t.Errorf("encoding = %q, want text", encoding)
	}
	if content != "# Hello\n\nSome markdown." {
		t.Errorf("content = %q, want the original text", content)
	}
}

func TestEncodeSkillFile_InvalidUTF8FallsBackToBase64(t *testing.T) {
	data := []byte{0xff, 0xfe, 0x00, 0x01, 0x02}
	content, encoding := encodeSkillFile(data)
	if encoding != "base64" {
		t.Errorf("encoding = %q, want base64", encoding)
	}
	if content != "//4AAQI=" {
		t.Errorf("content = %q, want base64 of the raw bytes", content)
	}
}

func TestEncodeSkillFile_NullByteFallsBackToBase64(t *testing.T) {
	// Valid UTF-8 but contains a NUL byte, a common binary-file heuristic.
	data := []byte("abc\x00def")
	_, encoding := encodeSkillFile(data)
	if encoding != "base64" {
		t.Errorf("encoding = %q, want base64 for data containing a NUL byte", encoding)
	}
}

func TestLoadSkills_MissingDirReturnsEmpty(t *testing.T) {
	skills, err := loadSkills(filepath.Join(t.TempDir(), "does-not-exist"))
	if err != nil {
		t.Fatalf("loadSkills: %v", err)
	}
	if len(skills) != 0 {
		t.Errorf("expected 0 skills, got %d", len(skills))
	}
}

func TestLoadSkills_MultiSkillMultiFile(t *testing.T) {
	dir := t.TempDir()

	mustWrite := func(rel, content string) {
		t.Helper()
		full := filepath.Join(dir, rel)
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatalf("MkdirAll: %v", err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
	}

	mustWrite("triage/SKILL.md", "# Triage")
	mustWrite("triage/scripts/run.sh", "#!/bin/sh\necho hi")
	mustWrite("research/SKILL.md", "# Research")

	skills, err := loadSkills(dir)
	if err != nil {
		t.Fatalf("loadSkills: %v", err)
	}
	if len(skills) != 2 {
		t.Fatalf("expected 2 skills, got %d: %+v", len(skills), skills)
	}

	// Sorted by name.
	if skills[0].Name != "research" || skills[1].Name != "triage" {
		t.Fatalf("expected [research, triage] order, got [%s, %s]", skills[0].Name, skills[1].Name)
	}

	research := skills[0]
	if len(research.Files) != 1 || research.Files[0].Path != "SKILL.md" {
		t.Errorf("research files = %+v, want single SKILL.md", research.Files)
	}

	triage := skills[1]
	if len(triage.Files) != 2 {
		t.Fatalf("triage files = %+v, want 2 files", triage.Files)
	}
	// Sorted by path.
	if triage.Files[0].Path != "SKILL.md" || triage.Files[1].Path != "scripts/run.sh" {
		t.Errorf("triage file paths = [%s, %s], want [SKILL.md, scripts/run.sh]", triage.Files[0].Path, triage.Files[1].Path)
	}
	if triage.Files[0].Encoding != "text" || triage.Files[0].Content != "# Triage" {
		t.Errorf("triage SKILL.md = %+v, want text content # Triage", triage.Files[0])
	}
}

func TestLoadSkills_MixedTextAndBinaryFiles(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Assets"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "logo.png"), []byte{0x89, 0x50, 0x4e, 0x47, 0x00, 0x0d}, 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	skills, err := loadSkills(dir)
	if err != nil {
		t.Fatalf("loadSkills: %v", err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill, got %d", len(skills))
	}

	byPath := make(map[string]SkillFileResponse)
	for _, f := range skills[0].Files {
		byPath[f.Path] = f
	}

	md, ok := byPath["SKILL.md"]
	if !ok || md.Encoding != "text" {
		t.Errorf("SKILL.md = %+v, want text encoding", md)
	}
	png, ok := byPath["logo.png"]
	if !ok || png.Encoding != "base64" {
		t.Errorf("logo.png = %+v, want base64 encoding", png)
	}
}

func TestLoadSkills_SkipsSymlinks(t *testing.T) {
	dir := t.TempDir()
	skillDir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Assets"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	// A secret file outside skillDir, and a symlink inside skillDir pointing
	// at it — the walk must not follow the symlink and inline the secret.
	secret := filepath.Join(dir, "secret.txt")
	if err := os.WriteFile(secret, []byte("do not leak me"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	if err := os.Symlink(secret, filepath.Join(skillDir, "linked")); err != nil {
		t.Fatalf("Symlink: %v", err)
	}

	skills, err := loadSkills(dir)
	if err != nil {
		t.Fatalf("loadSkills: %v", err)
	}
	if len(skills) != 1 {
		t.Fatalf("expected 1 skill, got %d", len(skills))
	}
	if len(skills[0].Files) != 1 || skills[0].Files[0].Path != "SKILL.md" {
		t.Errorf("files = %+v, want only SKILL.md (symlink must be skipped)", skills[0].Files)
	}
}

func TestLoadSkills_IgnoresNonDirectoryEntries(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "stray-file.txt"), []byte("not a skill"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}
	skillDir := filepath.Join(dir, "real-skill")
	if err := os.MkdirAll(skillDir, 0755); err != nil {
		t.Fatalf("MkdirAll: %v", err)
	}
	if err := os.WriteFile(filepath.Join(skillDir, "SKILL.md"), []byte("# Real"), 0644); err != nil {
		t.Fatalf("WriteFile: %v", err)
	}

	skills, err := loadSkills(dir)
	if err != nil {
		t.Fatalf("loadSkills: %v", err)
	}
	if len(skills) != 1 || skills[0].Name != "real-skill" {
		t.Errorf("skills = %+v, want only real-skill", skills)
	}
}
