// Package api defines what the daemon and its clients say to each other, and implements the client.
//
// The API is HTTP with JSON over a local channel. It is not stable before v1.0.0.
package api

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"strconv"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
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

// Client talks to the daemon of one state directory. Every method returns ipc.ErrNotRunning if there
// is none.
type Client struct{ http http.Client }

// NewClient prepares a client. It does not connect yet.
func NewClient(stateDir string) *Client {
	return &Client{http.Client{Transport: &http.Transport{
		DisableKeepAlives: true, // one question per command
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return ipc.Dial(ctx, stateDir)
		},
	}}}
}

// Status asks how the daemon is.
func (c *Client) Status(ctx context.Context) (Status, error) {
	return ask[Status](ctx, c, http.MethodGet, "/v1/status", nil)
}

// Capabilities asks what the machine and the integrations offer.
func (c *Client) Capabilities(ctx context.Context) (Capabilities, error) {
	return ask[Capabilities](ctx, c, http.MethodGet, "/v1/capabilities", nil)
}

// Host asks for the state of the machine.
func (c *Client) Host(ctx context.Context) (platform.Host, error) {
	return ask[platform.Host](ctx, c, http.MethodGet, "/v1/host", nil)
}

// Agents asks for running agents and leftovers, or for all recorded runs.
func (c *Client) Agents(ctx context.Context, all bool) ([]agent.Agent, error) {
	return ask[[]agent.Agent](ctx, c, http.MethodGet, "/v1/agents", url.Values{"all": {strconv.FormatBool(all)}})
}

// Agent asks for one run. A unique prefix of the ID is enough.
func (c *Client) Agent(ctx context.Context, id string) (AgentDetail, error) {
	return ask[AgentDetail](ctx, c, http.MethodGet, "/v1/agents/"+url.PathEscape(id), nil)
}

// Samples asks for recorded measurements since a moment, oldest first.
func (c *Client) Samples(ctx context.Context, id string, since time.Time) ([]agent.Sample, error) {
	return ask[[]agent.Sample](ctx, c, http.MethodGet, "/v1/agents/"+url.PathEscape(id)+"/samples",
		url.Values{"since": {since.UTC().Format(time.RFC3339)}})
}

// Events asks for the audit log, newest first.
func (c *Client) Events(ctx context.Context, limit int) ([]agent.Event, error) {
	return ask[[]agent.Event](ctx, c, http.MethodGet, "/v1/events", url.Values{"limit": {strconv.Itoa(limit)}})
}

// Storage asks for the state of the database.
func (c *Client) Storage(ctx context.Context) (Storage, error) {
	return ask[Storage](ctx, c, http.MethodGet, "/v1/storage", nil)
}

// Shutdown asks the daemon to stop. It returns when the daemon accepted, not when it has stopped.
func (c *Client) Shutdown(ctx context.Context) error {
	_, err := ask[struct{}](ctx, c, http.MethodPost, "/v1/shutdown", nil)
	return err
}

func ask[T any](ctx context.Context, c *Client, method, path string, query url.Values) (T, error) {
	var answer T
	address := url.URL{Scheme: "http", Host: "mosaic", RawPath: path, RawQuery: query.Encode()}
	address.Path, _ = url.PathUnescape(path)
	request, err := http.NewRequestWithContext(ctx, method, address.String(), nil)
	if err != nil {
		return answer, err
	}
	response, err := c.http.Do(request)
	if errors.Is(err, ipc.ErrNotRunning) {
		return answer, ipc.ErrNotRunning
	} else if err != nil {
		var outer *url.Error
		if errors.As(err, &outer) {
			err = outer.Err // without the address, which means nothing to a user
		}
		return answer, fmt.Errorf("talk to the daemon: %w", err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return answer, fmt.Errorf("talk to the daemon: %w", err)
	}
	if response.StatusCode >= 400 {
		failure := &Error{Status: response.StatusCode}
		if json.Unmarshal(body, failure) != nil || failure.Message == "" {
			failure.Message = "the daemon answered " + response.Status
		}
		return answer, failure
	}
	if err := json.Unmarshal(body, &answer); err != nil {
		return answer, fmt.Errorf("understand the daemon: %w", err)
	}
	return answer, nil
}
