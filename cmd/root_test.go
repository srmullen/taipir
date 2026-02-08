package cmd

import (
	"strings"
	"testing"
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
