package cmd

import (
	"encoding/json"
	"strings"
	"testing"
)

func TestConfigCmd_Text(t *testing.T) {
	stdout, _, err := executeCommand([]string{"config"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	for _, key := range []string{"tasks_dir", "db_path", "lanes"} {
		if !strings.Contains(stdout, key) {
			t.Errorf("expected %q in output:\n%s", key, stdout)
		}
	}
}

func TestConfigCmd_JSON(t *testing.T) {
	stdout, _, err := executeCommand([]string{"config", "--json"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	var out struct {
		TasksDir string   `json:"tasks_dir"`
		DBPath   string   `json:"db_path"`
		Lanes    []string `json:"lanes"`
	}
	if err := json.Unmarshal([]byte(strings.TrimSpace(stdout)), &out); err != nil {
		t.Fatalf("output is not valid JSON: %v\noutput: %s", err, stdout)
	}
	if out.TasksDir == "" {
		t.Error("tasks_dir should not be empty")
	}
	if out.DBPath == "" {
		t.Error("db_path should not be empty")
	}
	if len(out.Lanes) == 0 {
		t.Error("lanes should not be empty")
	}
}

func TestConfigCmd_FlagOverride(t *testing.T) {
	stdout, _, err := executeCommand([]string{"config", "--tasks-dir", "custom_tasks"})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if !strings.Contains(stdout, "custom_tasks") {
		t.Errorf("expected custom_tasks in output:\n%s", stdout)
	}
}
