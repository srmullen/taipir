package statechart

import (
	"context"
	"path/filepath"
	"testing"
)

func loadStory(t *testing.T) *Machine {
	t.Helper()
	path := filepath.Join(repoRoot(), "statecharts", "story.yaml")
	sc, err := Load(path)
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	return NewMachine(sc)
}

func TestMachine_SimpleLinearTransition(t *testing.T) {
	m := loadStory(t)
	result := m.Send(context.Background(), "backlog", "START", nil)
	if !result.Accepted {
		t.Fatalf("expected accepted, got GuardError: %s", result.GuardError)
	}
	if result.NextState != "in-progress" {
		t.Errorf("NextState = %q, want %q", result.NextState, "in-progress")
	}
}

func TestMachine_UnknownEvent(t *testing.T) {
	m := loadStory(t)
	result := m.Send(context.Background(), "backlog", "NONEXISTENT", nil)
	if result.Accepted {
		t.Fatal("expected rejected transition for unknown event")
	}
	if result.GuardError == "" {
		t.Error("expected non-empty GuardError")
	}
}

func TestMachine_CommandGuardPasses(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  open:
    on:
      CLOSE:
        target: done
        guard:
          type: command
          run: "true"
  done:
    type: final
`)
	m := NewMachine(sc)
	result := m.Send(context.Background(), "open", "CLOSE", nil)
	if !result.Accepted {
		t.Fatalf("expected accepted, got GuardError: %s", result.GuardError)
	}
	if result.NextState != "done" {
		t.Errorf("NextState = %q, want %q", result.NextState, "done")
	}
}

func TestMachine_CommandGuardFails(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  open:
    on:
      CLOSE:
        target: done
        guard:
          type: command
          run: "false"
  done:
    type: final
`)
	m := NewMachine(sc)
	result := m.Send(context.Background(), "open", "CLOSE", nil)
	if result.Accepted {
		t.Fatal("expected rejected transition when guard fails")
	}
	if result.GuardError == "" {
		t.Error("expected non-empty GuardError")
	}
}

func TestMachine_ParallelSubStateTransition(t *testing.T) {
	m := loadStory(t)
	// Simulate being in the "code-review" region of "review" in the "pending" sub-state.
	result := m.Send(context.Background(), "review.code-review.pending", "APPROVE", nil)
	if !result.Accepted {
		t.Fatalf("expected accepted, got GuardError: %s", result.GuardError)
	}
	if result.NextState != "review.code-review.approved" {
		t.Errorf("NextState = %q, want %q", result.NextState, "review.code-review.approved")
	}
}

func TestMachine_TemplateInterpolation(t *testing.T) {
	sc := mustParseYAML(t, `
version: "1"
states:
  open:
    on:
      VERIFY:
        target: done
        guard:
          type: command
          run: "{{task.verify}}"
  done:
    type: final
`)
	m := NewMachine(sc)
	// task.verify resolves to "true" (always passes)
	result := m.Send(context.Background(), "open", "VERIFY", map[string]string{
		"task.verify": "true",
	})
	if !result.Accepted {
		t.Fatalf("expected accepted, got GuardError: %s", result.GuardError)
	}
}
