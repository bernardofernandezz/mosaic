package agent

import (
	"fmt"
	"slices"
	"time"
)

// Phase is where a run stands. docs/internals/04_workload-lifecycle.md has the phases that later
// versions add.
type Phase string

// The phases that this version can observe.
const (
	PhaseRunning Phase = "running"
	PhaseExited  Phase = "exited"
)

// Outcome says how a run ended.
type Outcome string

// OutcomeUnknown is the only honest answer for a process that MOSAIC did not start: the system does
// not tell strangers the exit code.
const OutcomeUnknown Outcome = "unknown"

// transitions lists every change of phase that is allowed. Exited is final.
var transitions = map[Phase][]Phase{
	"":           {PhaseRunning},
	PhaseRunning: {PhaseExited},
}

func (a *Agent) enter(next Phase) error {
	if !slices.Contains(transitions[a.Phase], next) {
		return fmt.Errorf("agent %s cannot change from %q to %q", a.ID, a.Phase, next)
	}
	a.Phase = next
	return nil
}

// Exit records that the process was found to be gone. It ended between LastSeenAt and noticed.
func (a *Agent) Exit(noticed time.Time) error {
	if err := a.enter(PhaseExited); err != nil {
		return err
	}
	a.ExitedAt = &noticed
	a.Outcome = new(OutcomeUnknown)
	return nil
}
