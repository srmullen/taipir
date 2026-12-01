package cmd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"srmullen/taipir/pkg/config"
)

func TestRootCommand(t *testing.T) {
	tests := []struct {
		name           string
		args           []string
		wantErr        bool
		stdoutContains string
	}{
		{
			name:           "help flag prints usage",
			args:           []string{"--help"},
			wantErr:        false,
			stdoutContains: "Taipir is a task manager for agents and humans",
		},
		{
			name:           "no args prints usage",
			args:           []string{},
			wantErr:        false,
			stdoutContains: "Taipir is a task manager for agents and humans",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			stdout, _, err := executeCommand(tt.args)

			if (err != nil) != tt.wantErr {
				t.Fatalf("wantErr=%v, got err=%v", tt.wantErr, err)
			}

			if tt.stdoutContains != "" && !strings.Contains(stdout, tt.stdoutContains) {
				t.Errorf("expected stdout to contain %q, got:\n%s", tt.stdoutContains, stdout)
			}
		})
	}
}

// TestConfigReloader_Load_ReflectsFileWhenNoOverride confirms that with no
// CLI overrides captured, Load simply reflects whatever is on disk right
// now — the case a hot-reloading Server relies on for fields the user
// actually wants to edit live.
func TestConfigReloader_Load_ReflectsFileWhenNoOverride(t *testing.T) {
	dir := setupProject(t, "tasks_dir = \"tasks-a\"\n")
	r := configReloader{resolved: config.ResolvedRoot{Dir: dir}}

	cfg, err := r.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if want := filepath.Join(dir, "tasks-a"); cfg.TasksDir != want {
		t.Errorf("TasksDir = %q, want %q", cfg.TasksDir, want)
	}

	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks-b\"\n"), 0644); err != nil {
		t.Fatalf("rewriting taipir.toml: %v", err)
	}

	cfg, err = r.Load()
	if err != nil {
		t.Fatalf("Load after file change: %v", err)
	}
	if want := filepath.Join(dir, "tasks-b"); cfg.TasksDir != want {
		t.Errorf("TasksDir after file change = %q, want %q", cfg.TasksDir, want)
	}
}

// TestConfigReloader_Load_PointerStaysFixed confirms a pointer file's hop is
// resolved once, at the initial loadConfigResolved call: edits to the
// resolved target's real taipir.toml keep reloading normally, but re-
// pointing the pointer file itself to a different directory has no live
// effect, since configReloader captures resolved.Dir once rather than
// re-running config.FindProjectRoot on every Load.
func TestConfigReloader_Load_PointerStaysFixed(t *testing.T) {
	targetDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(targetDir, "taipir.toml"), []byte("title = \"Target\"\n"), 0644); err != nil {
		t.Fatalf("writing target taipir.toml: %v", err)
	}

	pointerDir := t.TempDir()
	pointerPath := filepath.Join(pointerDir, "taipir.toml")
	if err := os.WriteFile(pointerPath, []byte("project_dir = \""+targetDir+"\"\n"), 0644); err != nil {
		t.Fatalf("writing pointer taipir.toml: %v", err)
	}

	resolved, err := config.FindProjectRoot(pointerDir)
	if err != nil {
		t.Fatalf("FindProjectRoot: %v", err)
	}
	if resolved.Dir != targetDir {
		t.Fatalf("resolved.Dir = %q, want %q (sanity check on the pointer hop)", resolved.Dir, targetDir)
	}

	r := configReloader{resolved: resolved}
	cfg, err := r.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Title != "Target" {
		t.Fatalf("Title = %q, want %q", cfg.Title, "Target")
	}

	// Editing the resolved target's real config hot-reloads normally.
	if err := os.WriteFile(filepath.Join(targetDir, "taipir.toml"), []byte("title = \"TargetChanged\"\n"), 0644); err != nil {
		t.Fatalf("rewriting target taipir.toml: %v", err)
	}
	cfg, err = r.Load()
	if err != nil {
		t.Fatalf("Load after target edit: %v", err)
	}
	if cfg.Title != "TargetChanged" {
		t.Errorf("Title after target edit = %q, want %q", cfg.Title, "TargetChanged")
	}

	// Re-pointing the pointer file itself to a third directory has no live
	// effect: r.resolved.Dir was captured once and never re-derived.
	otherDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(otherDir, "taipir.toml"), []byte("title = \"Other\"\n"), 0644); err != nil {
		t.Fatalf("writing other taipir.toml: %v", err)
	}
	if err := os.WriteFile(pointerPath, []byte("project_dir = \""+otherDir+"\"\n"), 0644); err != nil {
		t.Fatalf("re-pointing taipir.toml: %v", err)
	}

	cfg, err = r.Load()
	if err != nil {
		t.Fatalf("Load after re-pointing: %v", err)
	}
	if cfg.Title != "TargetChanged" {
		t.Errorf("Title after re-pointing = %q, want %q (unaffected by the pointer moving)", cfg.Title, "TargetChanged")
	}
}

// TestConfigReloader_Load_OverrideWinsAcrossReloads confirms a captured
// --tasks-dir/--boards-dir/--users-dir/--db-path override keeps winning over the file on
// every call to Load, not just the first — the flag's precedence must
// survive a hot reload exactly as it holds at startup.
func TestConfigReloader_Load_OverrideWinsAcrossReloads(t *testing.T) {
	dir := setupProject(t, "tasks_dir = \"tasks-a\"\nboards_dir = \"boards-a\"\nusers_dir = \"users-a\"\ndb_path = \"db-a\"\n")
	r := configReloader{
		resolved:          config.ResolvedRoot{Dir: dir},
		tasksDirOverride:  filepath.Join(dir, "override-tasks"),
		boardsDirOverride: filepath.Join(dir, "override-boards"),
		usersDirOverride:  filepath.Join(dir, "override-users"),
		dbPathOverride:    filepath.Join(dir, "override.db"),
	}

	assertOverridesWin := func(t *testing.T) {
		t.Helper()
		cfg, err := r.Load()
		if err != nil {
			t.Fatalf("Load: %v", err)
		}
		if cfg.TasksDir != r.tasksDirOverride {
			t.Errorf("TasksDir = %q, want override %q", cfg.TasksDir, r.tasksDirOverride)
		}
		if cfg.BoardsDir != r.boardsDirOverride {
			t.Errorf("BoardsDir = %q, want override %q", cfg.BoardsDir, r.boardsDirOverride)
		}
		if cfg.UsersDir != r.usersDirOverride {
			t.Errorf("UsersDir = %q, want override %q", cfg.UsersDir, r.usersDirOverride)
		}
		if cfg.DBPath != r.dbPathOverride {
			t.Errorf("DBPath = %q, want override %q", cfg.DBPath, r.dbPathOverride)
		}
	}

	assertOverridesWin(t)

	// Rewriting the file to different values must not dislodge the
	// overrides on a subsequent reload.
	if err := os.WriteFile(filepath.Join(dir, "taipir.toml"), []byte("tasks_dir = \"tasks-c\"\nboards_dir = \"boards-c\"\nusers_dir = \"users-c\"\ndb_path = \"db-c\"\n"), 0644); err != nil {
		t.Fatalf("rewriting taipir.toml: %v", err)
	}
	assertOverridesWin(t)
}
