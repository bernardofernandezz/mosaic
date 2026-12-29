package agent

import (
	"testing"
	"time"
)

func TestInvalidTransitionsAreRejected(t *testing.T) {
	a := Agent{ID: "a"}
	if a.Exit(time.Now()) == nil {
		t.Error("an agent that never ran exited")
	}
	if err := a.enter(PhaseRunning); err != nil {
		t.Fatal(err)
	}
	if err := a.Exit(time.Now()); err != nil {
		t.Fatal(err)
	}
	before := a
	for _, next := range []Phase{PhaseRunning, PhaseExited, "suspended", ""} {
		if a.enter(next) == nil {
			t.Errorf("exited changed to %q", next)
		}
	}
	if a.Exit(time.Now().Add(time.Hour)) == nil || a.ExitedAt != before.ExitedAt {
		t.Error("the time of an exit was overwritten")
	}
}
