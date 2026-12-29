// Package agent decides which processes belong to which coding agent, and what each agent uses.
//
// It performs no I/O of its own. It gets a process table and a Probe, so that PID reuse, orphans and
// nested agents can be tested on invented tables. The rules are in
// docs/internals/04_workload-lifecycle.md.
package agent

import (
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Agent is one run of a coding agent: its first process and everything that process started.
type Agent struct {
	ID          string `json:"id"`
	Integration string `json:"integration"`
	Level       Level  `json:"level"`
	Phase       Phase  `json:"phase"`
	// Outcome is nil while the agent runs.
	Outcome *Outcome `json:"outcome"`
	// Process is the first process of the run.
	Process platform.Identity `json:"process"`
	// ParentID is the agent that started this one, if there is one.
	ParentID   *string `json:"parent_id"`
	Executable *string `json:"executable"`
	// Project is the working directory at the time of discovery. Nil where the system does not tell.
	Project    *string    `json:"project"`
	StartedAt  time.Time  `json:"started_at"`
	LastSeenAt time.Time  `json:"last_seen_at"`
	ExitedAt   *time.Time `json:"exited_at"`
	// Usage is the latest measurement. Nil for a recorded run that is not being measured.
	Usage *Usage `json:"usage"`
}

// Usage is what an agent used at one moment, nested agents excluded.
type Usage struct {
	MeasuredAt time.Time       `json:"measured_at"`
	Memory     platform.Memory `json:"memory"`
	// CPUPercent is the average since the previous measurement. 100 is one full CPU. Nil if there
	// is no previous measurement.
	CPUPercent *float64 `json:"cpu_percent"`
	// CPUSeconds is the total for the run, as far as the system still knew it at discovery.
	CPUSeconds float64 `json:"cpu_seconds"`
	Processes  int     `json:"processes"`
	// Zombies are processes that ended and were never collected by their parent.
	Zombies int `json:"zombies"`
	// Unmeasured counts processes whose memory could not be read. Above zero, totals are too low.
	Unmeasured int `json:"unmeasured_processes"`
}

// Member is one process of an agent.
type Member struct {
	platform.Identity
	Parent     int             `json:"parent_pid"`
	Name       string          `json:"name"`
	StartedAt  time.Time       `json:"started_at"`
	Zombie     bool            `json:"zombie"`
	Memory     platform.Memory `json:"memory"`
	CPUSeconds float64         `json:"cpu_seconds"`
}
