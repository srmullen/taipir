package validate

import (
	"fmt"

	"srmullen/taipir/pkg/task"
)

// Links validates task references (parent, depends-on, related) across a set of tasks.
// Returns hard errors (circular deps) and warnings (missing references).
func Links(tasks []*task.Task) (errs []error, warnings []string) {
	byName := make(map[string]*task.Task)
	for _, t := range tasks {
		byName[t.Name] = t
	}

	for _, t := range tasks {
		// Check parent exists
		if t.Parent != "" {
			if _, ok := byName[t.Parent]; !ok {
				warnings = append(warnings, fmt.Sprintf(
					"%s: parent %q does not exist", t.Name, t.Parent))
			}
		}

		// Check depends-on exist
		for _, dep := range t.DependsOnList() {
			if _, ok := byName[dep]; !ok {
				warnings = append(warnings, fmt.Sprintf(
					"%s: depends-on %q does not exist", t.Name, dep))
			}
		}

		// Check related exist
		for _, rel := range t.RelatedList() {
			if _, ok := byName[rel]; !ok {
				warnings = append(warnings, fmt.Sprintf(
					"%s: related %q does not exist", t.Name, rel))
			}
		}
	}

	// Check for circular dependencies in depends-on
	if cycleErrs := detectDependencyCycles(tasks, byName); len(cycleErrs) > 0 {
		errs = append(errs, cycleErrs...)
	}

	// Check for circular parent chains
	if cycleErrs := detectParentCycles(tasks, byName); len(cycleErrs) > 0 {
		errs = append(errs, cycleErrs...)
	}

	return errs, warnings
}

func detectDependencyCycles(tasks []*task.Task, byName map[string]*task.Task) []error {
	var errs []error
	visited := make(map[string]int) // 0=unvisited, 1=in-progress, 2=done

	var visit func(name string, path []string) bool
	visit = func(name string, path []string) bool {
		switch visited[name] {
		case 2:
			return false
		case 1:
			errs = append(errs, fmt.Errorf(
				"circular dependency detected: %v -> %s", path, name))
			return true
		}

		visited[name] = 1
		t, ok := byName[name]
		if !ok {
			visited[name] = 2
			return false
		}

		for _, dep := range t.DependsOnList() {
			if visit(dep, append(path, name)) {
				return true
			}
		}

		visited[name] = 2
		return false
	}

	for _, t := range tasks {
		if visited[t.Name] == 0 {
			visit(t.Name, nil)
		}
	}

	return errs
}

// DuplicateNames returns a hard error for every occurrence of a task Name
// beyond its first, identifying both the first-seen file and the duplicate's
// file. Task names must stay globally unique across all boards (ADR-0002).
func DuplicateNames(tasks []*task.Task) []error {
	var errs []error
	firstSeen := make(map[string]string) // name -> file path of first occurrence

	for _, t := range tasks {
		if existing, ok := firstSeen[t.Name]; ok {
			errs = append(errs, fmt.Errorf(
				"duplicate task name %q: %s and %s", t.Name, existing, t.FilePath))
			continue
		}
		firstSeen[t.Name] = t.FilePath
	}

	return errs
}

func detectParentCycles(tasks []*task.Task, byName map[string]*task.Task) []error {
	var errs []error

	for _, t := range tasks {
		if t.Parent == "" {
			continue
		}
		visited := make(map[string]bool)
		current := t
		for current != nil && current.Parent != "" {
			if visited[current.Name] {
				errs = append(errs, fmt.Errorf(
					"circular parent chain detected involving %q", t.Name))
				break
			}
			visited[current.Name] = true
			current = byName[current.Parent]
		}
	}

	return errs
}
