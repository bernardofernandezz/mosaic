package agent

import (
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// EventKind names an entry of the audit log.
type EventKind string

// Everything that MOSAIC records about agents and about itself.
const (
	EventStarted          EventKind = "agent.started"
	EventExited           EventKind = "agent.exited"
	EventLeftoversEnded   EventKind = "agent.leftovers_ended"
	EventDaemonStarted    EventKind = "daemon.started"
	EventDaemonStopped    EventKind = "daemon.stopped"
	EventHistoryRemoved   EventKind = "storage.removed"
	EventDatabaseReplaced EventKind = "storage.replaced"
)

// Event is an entry of the audit log.
type Event struct {
	At      time.Time `json:"at"`
	Kind    EventKind `json:"kind"`
	AgentID *string   `json:"agent_id"`
	Message string    `json:"message"`
}

// Sample is a recorded measurement.
type Sample struct {
	At     time.Time       `json:"at"`
	Memory platform.Memory `json:"memory"`
	// PeakBytes is the highest primary measure since the previous sample.
	PeakBytes  *uint64 `json:"peak_bytes"`
	CPUSeconds float64 `json:"cpu_seconds"`
	Processes  int     `json:"processes"`
}

// History summarises the samples of one run.
type History struct {
	Samples int       `json:"samples"`
	FirstAt time.Time `json:"first_at"`
	LastAt  time.Time `json:"last_at"`
	// Measure says which way of counting the two sizes use.
	Measure      string `json:"measure"`
	AverageBytes uint64 `json:"average_bytes"`
	PeakBytes    uint64 `json:"peak_bytes"`
}
