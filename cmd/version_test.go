package cmd

import (
	"strings"
	"testing"
)

func TestVersionCommand(t *testing.T) {
	stdout, _, err := executeCommand([]string{"version"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, Version) {
		t.Errorf("expected stdout to contain %q, got: %s", Version, stdout)
	}
}

func TestVersionFlag(t *testing.T) {
	stdout, _, err := executeCommand([]string{"--version"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, Version) {
		t.Errorf("expected stdout to contain %q, got: %s", Version, stdout)
	}
}
