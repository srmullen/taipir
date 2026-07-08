package executor

import (
	"slices"
	"testing"

	"srmullen/taipir/pkg/task"
)

func TestTaskEnv(t *testing.T) {
	tk := &task.Task{
		Name:        "my-task",
		Lane:        "todo",
		Description: "A test task",
		Tags:        "go, cli",
	}
	env := TaskEnv(tk)

	must := []string{
		"TAIPIR_TASK_NAME=my-task",
		"TAIPIR_TASK_LANE=todo",
		"TAIPIR_TASK_DESCRIPTION=A test task",
		"TAIPIR_TASK_TAGS=go, cli",
	}
	for _, want := range must {
		if !slices.Contains(env, want) {
			t.Errorf("expected env to contain %q", want)
		}
	}

	// Empty fields must not appear
	for _, e := range env {
		if e == "TAIPIR_TASK_PRIORITY=" {
			t.Errorf("expected empty PRIORITY to be omitted")
		}
	}
}
