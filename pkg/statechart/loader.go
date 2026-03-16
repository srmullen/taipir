package statechart

import (
	"fmt"
	"os"

	"gopkg.in/yaml.v3"
)

// Load reads a statechart YAML file and returns a validated Statechart.
func Load(path string) (*Statechart, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading statechart %s: %w", path, err)
	}

	var sc Statechart
	if err := yaml.Unmarshal(data, &sc); err != nil {
		return nil, fmt.Errorf("parsing statechart %s: %w", path, err)
	}

	if err := Validate(&sc); err != nil {
		return nil, fmt.Errorf("invalid statechart %s: %w", path, err)
	}

	return &sc, nil
}

// Validate checks internal consistency of a parsed Statechart.
func Validate(sc *Statechart) error {
	if len(sc.States) == 0 {
		return fmt.Errorf("statechart must define at least one state")
	}
	return validateStates(sc.States, sc.States)
}

// validateStates recursively validates a state map.
// topLevel is the root states map and is used to resolve top-level transition targets.
func validateStates(states, topLevel map[string]*State) error {
	for name, s := range states {
		if s == nil {
			return fmt.Errorf("state %q is nil", name)
		}

		switch s.Type {
		case "", "parallel", "final":
			// valid
		default:
			return fmt.Errorf("state %q: unsupported type %q (must be \"parallel\", \"final\", or omitted)", name, s.Type)
		}

		if s.Type == "final" && len(s.On) > 0 {
			return fmt.Errorf("state %q: final states must not have transitions", name)
		}

		if s.Type == "parallel" {
			if len(s.States) < 2 {
				return fmt.Errorf("state %q: parallel states must have at least two sub-states", name)
			}
		}

		// Validate sub-states recursively.
		if len(s.States) > 0 {
			if err := validateStates(s.States, topLevel); err != nil {
				return fmt.Errorf("state %q: %w", name, err)
			}
		}

		// Validate transitions.
		for event, tr := range s.On {
			if tr == nil {
				return fmt.Errorf("state %q event %q: transition is nil", name, event)
			}
			if tr.Target == "" {
				return fmt.Errorf("state %q event %q: transition target is required", name, event)
			}
			// Targets are resolved in the peer states map (same level as the current state).
			// For top-level states, targets must also be top-level. For sub-states, targets
			// must be siblings. We check only top-level targets for now since that covers
			// the common case; parallel sub-state completion is handled by the executor.
			if _, ok := states[tr.Target]; !ok {
				// Allow self-referential targets within sub-states by checking if it exists
				// anywhere in topLevel.
				if _, ok2 := topLevel[tr.Target]; !ok2 {
					return fmt.Errorf("state %q event %q: unknown target %q", name, event, tr.Target)
				}
			}

			// Validate guard.
			if tr.Guard != nil {
				switch tr.Guard.Type {
				case "command":
					if tr.Guard.Run == "" {
						return fmt.Errorf("state %q event %q: command guard requires \"run\" field", name, event)
					}
				case "event":
					if tr.Guard.Subject == "" {
						return fmt.Errorf("state %q event %q: event guard requires \"subject\" field", name, event)
					}
				default:
					return fmt.Errorf("state %q event %q: unknown guard type %q (must be \"command\" or \"event\")", name, event, tr.Guard.Type)
				}
			}

			// Validate actions.
			for i, a := range tr.Actions {
				switch a.Type {
				case "publish":
					if a.Subject == "" {
						return fmt.Errorf("state %q event %q action %d: publish action requires \"subject\"", name, event, i)
					}
				case "run":
					if a.Command == "" {
						return fmt.Errorf("state %q event %q action %d: run action requires \"command\"", name, event, i)
					}
				default:
					return fmt.Errorf("state %q event %q action %d: unknown action type %q (must be \"publish\" or \"run\")", name, event, i, a.Type)
				}
			}
		}
	}
	return nil
}
