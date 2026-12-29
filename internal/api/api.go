// Package api defines what the daemon and its clients say to each other, and implements the client.
//
// The API is HTTP with JSON over a local channel. It is not stable before v1.0.0.
package api

import (
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Status answers GET /v1/status.
type Status struct {
	Version   string    `json:"version"`
	PID       int       `json:"pid"`
	StartedAt time.Time `json:"started_at"`
	// Mode is always "observe" in this version.
	Mode       string `json:"mode"`
	StateDir   string `json:"state_dir"`
	ConfigFile string `json:"config_file"`
	// Agents counts running agents, without leftovers.
	Agents int        `json:"agents"`
	Scans  ScanStatus `json:"scans"`
	// Usage is what the daemon itself consumes.
	Usage DaemonUsage `json:"usage"`
	// Warnings are problems that did not stop the daemon, one sentence each.
	Warnings []string `json:"warnings"`
}

// ScanStatus says how observing goes.
type ScanStatus struct {
	IntervalSeconds float64    `json:"interval_seconds"`
	Count           int        `json:"count"`
	Failed          int        `json:"failed"`
	LastAt          *time.Time `json:"last_at"`
	LastMS          float64    `json:"last_ms"`
	AverageMS       float64    `json:"average_ms"`
}

// DaemonUsage is what the daemon costs.
type DaemonUsage struct {
	Memory     platform.Memory `json:"memory"`
	CPUSeconds float64         `json:"cpu_seconds"`
	// CPUPercent is the average since the start. 100 is one full CPU.
	CPUPercent float64 `json:"cpu_percent"`
}

// Capabilities answers GET /v1/capabilities.
type Capabilities struct {
	Environment  platform.Environment  `json:"platform"`
	Capabilities []platform.Capability `json:"capabilities"`
	Integrations []agent.Integration   `json:"integrations"`
}

// AgentDetail answers GET /v1/agents/{id}.
type AgentDetail struct {
	agent.Agent
	Processes []agent.Member `json:"processes"`
	// History is nil until the first sample was recorded.
	History *agent.History `json:"history"`
	// Events are the newest entries of the audit log about this agent.
	Events []agent.Event `json:"events"`
}

// Storage answers GET /v1/storage.
type Storage struct {
	Path string `json:"path"`
	// SizeBytes includes the write-ahead log.
	SizeBytes      int64      `json:"size_bytes"`
	LimitBytes     int64      `json:"limit_bytes"`
	RetentionDays  int        `json:"retention_days"`
	Runs           int        `json:"runs"`
	Samples        int        `json:"samples"`
	Events         int        `json:"events"`
	OldestSampleAt *time.Time `json:"oldest_sample_at"`
}

// Error is what the daemon answers when it cannot do what was asked.
type Error struct {
	Status  int    `json:"-"`
	Message string `json:"error"`
}

func (e *Error) Error() string { return e.Message }
