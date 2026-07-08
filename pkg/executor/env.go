package executor

import (
	"fmt"
	"srmullen/taipir/pkg/task"
)

// TaskEnv converts a task's fields into a slice of KEY=VALUE strings
// suitable for passing to exec.Cmd.Env. All fields use a TAIPIR_ prefix.
// Empty fields are omitted.
func TaskEnv(t *task.Task) []string {
	pairs := []struct{ key, val string }{
		{"TAIPIR_TASK_NAME", t.Name},
		{"TAIPIR_TASK_LANE", t.Lane},
		{"TAIPIR_TASK_DESCRIPTION", t.Description},
		{"TAIPIR_TASK_STATUS", t.Status},
		{"TAIPIR_TASK_TAGS", t.Tags},
		{"TAIPIR_TASK_CREATED_AT", t.CreatedAt},
		{"TAIPIR_TASK_CREATED_BY", t.CreatedBy},
		{"TAIPIR_TASK_ASSIGNED_TO", t.AssignedTo},
		{"TAIPIR_TASK_PRIORITY", t.Priority},
		{"TAIPIR_TASK_PARENT", t.Parent},
		{"TAIPIR_TASK_DEPENDS_ON", t.DependsOn},
		{"TAIPIR_TASK_RELATED", t.Related},
		{"TAIPIR_TASK_DUE_DATE", t.DueDate},
		{"TAIPIR_TASK_ESTIMATE", t.Estimate},
		{"TAIPIR_TASK_EXECUTOR", t.Executor},
		{"TAIPIR_TASK_FILE_PATH", t.FilePath},
	}
	var env []string
	for _, p := range pairs {
		if p.val != "" {
			env = append(env, fmt.Sprintf("%s=%s", p.key, p.val))
		}
	}
	return env
}
