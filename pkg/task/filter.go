package task

// Filter holds equality/membership predicates for narrowing a task list.
// A zero-value Filter matches every task.
type Filter struct {
	Status     string
	AssignedTo string
	Tags       string
	Priority   string
	Parent     string
	Board      string
	Lane       string
}

// isZero reports whether f has no active predicates.
func (f Filter) isZero() bool {
	return f.Status == "" && f.AssignedTo == "" && f.Tags == "" &&
		f.Priority == "" && f.Parent == "" && f.Board == "" && f.Lane == ""
}

// Apply returns the subset of tasks matching every non-empty field in f.
// A zero-value Filter returns tasks unchanged.
func (f Filter) Apply(tasks []*Task) []*Task {
	if f.isZero() {
		return tasks
	}

	var filtered []*Task
	for _, t := range tasks {
		if f.Status != "" && t.Status != f.Status {
			continue
		}
		if f.AssignedTo != "" && t.AssignedTo != f.AssignedTo {
			continue
		}
		if f.Tags != "" && !matchesAnyTag(t.Tags, f.Tags) {
			continue
		}
		if f.Priority != "" && t.Priority != f.Priority {
			continue
		}
		if f.Parent != "" && t.Parent != f.Parent {
			continue
		}
		if f.Board != "" && t.Board != f.Board {
			continue
		}
		if f.Lane != "" && t.Lane != f.Lane {
			continue
		}
		filtered = append(filtered, t)
	}
	return filtered
}

// matchesAnyTag reports whether csv contains any one of the comma-separated
// tags in selected (OR-match, case-insensitive).
func matchesAnyTag(csv, selected string) bool {
	for _, tag := range splitCSV(selected) {
		if ContainsValue(csv, tag) {
			return true
		}
	}
	return false
}
