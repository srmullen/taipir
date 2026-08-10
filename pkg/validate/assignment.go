package validate

import (
	"fmt"

	"srmullen/taipir/pkg/task"
	"srmullen/taipir/pkg/user"
)

// AssignedTo validates each task's assigned-to field against a set of known
// Users, mirroring Links' warning-only treatment of parent/depends-on/
// related: a mismatch is reported but never blocks a write, sync, or build
// (docs/adr/0019-assigned-to-references-user.md).
func AssignedTo(tasks []*task.Task, users []*user.User) (warnings []string) {
	names := make(map[string]struct{}, len(users))
	for _, u := range users {
		names[u.Name] = struct{}{}
	}

	for _, t := range tasks {
		if t.AssignedTo == "" {
			continue
		}
		if _, ok := names[t.AssignedTo]; !ok {
			warnings = append(warnings, fmt.Sprintf(
				"%s: assigned-to %q does not match any user", t.Name, t.AssignedTo))
		}
	}

	return warnings
}
