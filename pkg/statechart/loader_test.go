package statechart

import (
	"path/filepath"
	"runtime"
	"testing"

	"gopkg.in/yaml.v3"
)

// repoRoot returns the absolute path to the repository root.
func repoRoot() string {
	_, filename, _, _ := runtime.Caller(0)
	// pkg/statechart/loader_test.go → repo root is two levels up
	return filepath.Join(filepath.Dir(filename), "..", "..")
}

func mustParseYAML(t *testing.T, src string) *Statechart {
	t.Helper()
	var sc Statechart
	if err := yaml.Unmarshal([]byte(src), &sc); err != nil {
		t.Fatalf("yaml.Unmarshal: %v", err)
	}
	return &sc
}

func TestLoad_StoryYAML(t *testing.T) {
	path := filepath.Join(repoRoot(), "statecharts", "story.yaml")
	sc, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q) error: %v", path, err)
	}
	if sc == nil {
		t.Fatal("Load returned nil statechart")
	}
	if sc.Version != "1" {
		t.Errorf("Version = %q, want %q", sc.Version, "1")
	}
	if _, ok := sc.States["backlog"]; !ok {
		t.Error("expected state 'backlog'")
	}
}

func TestLoad_DefaultYAML(t *testing.T) {
	path := filepath.Join(repoRoot(), "statecharts", "default.yaml")
	sc, err := Load(path)
	if err != nil {
		t.Fatalf("Load(%q) error: %v", path, err)
	}
	if sc == nil {
		t.Fatal("Load returned nil statechart")
	}
}

func TestValidate_UnknownTransitionTarget(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  open:
    on:
      CLOSE:
        target: nonexistent
`)
	if err := Validate(sc); err == nil {
		t.Fatal("expected validation error for unknown target, got nil")
	}
}

func TestValidate_UnsupportedGuardType(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  open:
    on:
      CLOSE:
        target: done
        guard:
          type: magic
  done:
    type: final
`)
	if err := Validate(sc); err == nil {
		t.Fatal("expected validation error for unsupported guard type, got nil")
	}
}

func TestValidate_MinimalFinalState(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  done:
    type: final
`)
	if err := Validate(sc); err != nil {
		t.Fatalf("expected valid statechart, got error: %v", err)
	}
}

func TestValidate_FinalStateWithTransition(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  done:
    type: final
    on:
      REOPEN:
        target: done
`)
	if err := Validate(sc); err == nil {
		t.Fatal("expected validation error for final state with transitions, got nil")
	}
}
