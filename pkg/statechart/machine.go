package statechart

import (
	"bytes"
	"context"
	"fmt"
	"os/exec"
	"strings"
)

// TransitionResult describes the outcome of a Send call.
type TransitionResult struct {
	// Accepted is true when the transition fired successfully.
	Accepted bool
	// NextState is the new canonical state after the transition.
	// For parallel states this is the top-level state name (e.g. "review").
	NextState string
	// Actions are the effects to execute after the transition.
	Actions []Action
	// GuardError is non-empty when a guard rejected the transition.
	GuardError string
}

// Machine executes a statechart against a current state.
type Machine struct {
	sc *Statechart
}

// NewMachine creates a Machine for the given statechart.
func NewMachine(sc *Statechart) *Machine {
	return &Machine{sc: sc}
}

// Send attempts the transition triggered by eventName from currentState.
// taskVars is a map of template variables (e.g. {"task.verify": "go test ./..."})
// used to interpolate guard commands and action payloads.
func (m *Machine) Send(ctx context.Context, currentState string, eventName string, taskVars map[string]string) TransitionResult {
	// Resolve the top-level state from the current state (compound paths like "review.code-review").
	topLevel := strings.SplitN(currentState, ".", 2)[0]

	state, ok := m.sc.States[topLevel]
	if !ok {
		return TransitionResult{
			Accepted:   false,
			GuardError: fmt.Sprintf("unknown state %q", topLevel),
		}
	}

	// For parallel states, delegate to parallel transition logic.
	if state.Type == "parallel" {
		return m.sendParallel(ctx, currentState, state, topLevel, eventName, taskVars)
	}

	// Look up the transition for this event.
	tr, ok := state.On[eventName]
	if !ok {
		return TransitionResult{
			Accepted:   false,
			GuardError: fmt.Sprintf("no transition for event %q in state %q", eventName, currentState),
		}
	}

	// Evaluate command guard (event guards are handled by the server layer).
	if tr.Guard != nil && tr.Guard.Type == "command" {
		guardCmd := interpolate(tr.Guard.Run, taskVars)
		if err := runCommand(ctx, guardCmd); err != nil {
			return TransitionResult{
				Accepted:   false,
				GuardError: fmt.Sprintf("guard command failed: %v", err),
			}
		}
	}

	nextState := tr.Target
	// If the target is a parallel state, initialize the compound path to the
	// first region's initial sub-state so subsequent events can be routed.
	if target, ok := m.sc.States[tr.Target]; ok && target.Type == "parallel" {
		nextState = m.initialParallelState(tr.Target, target)
	}

	return TransitionResult{
		Accepted:  true,
		NextState: nextState,
		Actions:   interpolateActions(tr.Actions, taskVars),
	}
}

// initialParallelState returns the compound path for the first region of a
// parallel state, e.g. "review.code-review.pending".
func (m *Machine) initialParallelState(stateName string, state *State) string {
	for regionName, region := range state.States {
		sub := region.Initial
		if sub == "" {
			for subName := range region.States {
				sub = subName
				break
			}
		}
		if sub != "" {
			return fmt.Sprintf("%s.%s.%s", stateName, regionName, sub)
		}
		return fmt.Sprintf("%s.%s", stateName, regionName)
	}
	return stateName
}

// sendParallel handles events on parallel states.
// The current state may be a compound path like "review.code-review.pending".
// The event is applied to the active sub-machine identified by the path.
// When all parallel regions are in final sub-states, the machine can fire
// completion events (ALL_DONE / ANY_REJECT) defined on the parallel state.
func (m *Machine) sendParallel(ctx context.Context, currentState string, parallelState *State, stateName string, eventName string, taskVars map[string]string) TransitionResult {
	parts := strings.SplitN(currentState, ".", 3)

	// If we have a compound path (e.g. "review.code-review.pending"), route the
	// event to the named sub-machine.
	if len(parts) >= 2 {
		regionName := parts[1]
		region, ok := parallelState.States[regionName]
		if !ok {
			return TransitionResult{
				Accepted:   false,
				GuardError: fmt.Sprintf("unknown parallel region %q in state %q", regionName, stateName),
			}
		}

		// Determine current sub-state within the region.
		subStateName := ""
		if len(parts) >= 3 {
			subStateName = parts[2]
		} else if region.Initial != "" {
			subStateName = region.Initial
		}

		subState, ok := region.States[subStateName]
		if !ok {
			return TransitionResult{
				Accepted:   false,
				GuardError: fmt.Sprintf("unknown sub-state %q in region %q", subStateName, regionName),
			}
		}

		tr, ok := subState.On[eventName]
		if !ok {
			return TransitionResult{
				Accepted:   false,
				GuardError: fmt.Sprintf("no transition for event %q in state %q", eventName, currentState),
			}
		}

		if tr.Guard != nil && tr.Guard.Type == "command" {
			guardCmd := interpolate(tr.Guard.Run, taskVars)
			if err := runCommand(ctx, guardCmd); err != nil {
				return TransitionResult{
					Accepted:   false,
					GuardError: fmt.Sprintf("guard command failed: %v", err),
				}
			}
		}

		// Build the new compound state.
		nextState := fmt.Sprintf("%s.%s.%s", stateName, regionName, tr.Target)
		return TransitionResult{
			Accepted:  true,
			NextState: nextState,
			Actions:   interpolateActions(tr.Actions, taskVars),
		}
	}

	// Top-level event on the parallel state itself (e.g. ALL_DONE, ANY_REJECT).
	tr, ok := parallelState.On[eventName]
	if !ok {
		return TransitionResult{
			Accepted:   false,
			GuardError: fmt.Sprintf("no transition for event %q in state %q", eventName, currentState),
		}
	}

	if tr.Guard != nil && tr.Guard.Type == "command" {
		guardCmd := interpolate(tr.Guard.Run, taskVars)
		if err := runCommand(ctx, guardCmd); err != nil {
			return TransitionResult{
				Accepted:   false,
				GuardError: fmt.Sprintf("guard command failed: %v", err),
			}
		}
	}

	return TransitionResult{
		Accepted:  true,
		NextState: tr.Target,
		Actions:   interpolateActions(tr.Actions, taskVars),
	}
}

// runCommand executes a shell command and returns an error if it exits non-zero.
// Stderr is captured and included in the error message.
func runCommand(ctx context.Context, command string) error {
	cmd := exec.CommandContext(ctx, "sh", "-c", command)
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(stderr.String())
		if msg != "" {
			return fmt.Errorf("%w: %s", err, msg)
		}
		return err
	}
	return nil
}

// interpolate replaces {{key}} tokens in s with values from vars.
func interpolate(s string, vars map[string]string) string {
	for k, v := range vars {
		s = strings.ReplaceAll(s, "{{"+k+"}}", v)
	}
	return s
}

// interpolateActions returns a copy of actions with template tokens substituted.
func interpolateActions(actions []Action, vars map[string]string) []Action {
	if len(actions) == 0 {
		return nil
	}
	result := make([]Action, len(actions))
	for i, a := range actions {
		result[i] = Action{
			Type:    a.Type,
			Subject: interpolate(a.Subject, vars),
			Payload: interpolate(a.Payload, vars),
			Command: interpolate(a.Command, vars),
		}
	}
	return result
}
