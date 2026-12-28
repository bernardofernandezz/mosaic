package daemon

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Limits for one answer. They keep a request from reading a whole database into memory.
const (
	maxAgents  = 1000
	maxSamples = 20160 // a week at the default rate
	maxEvents  = 1000
)

func (d *daemon) server() *http.Server {
	mux := http.NewServeMux()
	mux.Handle("GET /v1/status", answer(d.status))
	mux.Handle("GET /v1/capabilities", answer(d.capabilities))
	mux.Handle("GET /v1/host", answer(func(*http.Request) (platform.Host, error) { return d.view.Load().host, nil }))
	mux.Handle("GET /v1/agents", answer(d.agents))
	mux.Handle("GET /v1/agents/{id}", answer(d.agent))
	mux.Handle("GET /v1/agents/{id}/samples", answer(d.samples))
	mux.Handle("GET /v1/events", answer(d.events))
	mux.Handle("GET /v1/storage", answer(d.storage))
	mux.Handle("POST /v1/shutdown", answer(func(*http.Request) (struct{}, error) {
		d.Log.Info("a client asked the daemon to stop")
		d.stop()
		return struct{}{}, nil
	}))
	mux.Handle("/", answer(func(r *http.Request) (struct{}, error) {
		return struct{}{}, &api.Error{Status: http.StatusNotFound, Message: "this daemon does not know " + r.Method + " " + strconv.Quote(r.URL.Path)}
	}))
	return &http.Server{
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       time.Minute,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(d.Log.Handler(), slog.LevelError),
	}
}

// answer turns a function into a handler that speaks JSON.
func answer[T any](f func(*http.Request) (T, error)) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		value, err := f(r)
		w.Header().Set("Content-Type", "application/json")
		if err != nil {
			var failure *api.Error
			if !errors.As(err, &failure) {
				failure = &api.Error{Status: http.StatusInternalServerError, Message: err.Error()}
			}
			w.WriteHeader(failure.Status)
			_ = json.NewEncoder(w).Encode(failure) // the client is gone if this fails
			return
		}
		_ = json.NewEncoder(w).Encode(value)
	})
}

func (d *daemon) status(*http.Request) (api.Status, error) {
	v := d.view.Load()
	status := api.Status{
		Version: d.Version, PID: os.Getpid(), StartedAt: d.started, Mode: "observe",
		StateDir: d.Paths.State, ConfigFile: d.Paths.File,
		Scans: v.scans, Usage: v.usage, Warnings: append([]string{}, v.warnings...),
	}
	for _, a := range v.agents {
		if a.Phase == agent.PhaseRunning {
			status.Agents++
		}
	}
	return status, nil
}

func (d *daemon) capabilities(*http.Request) (api.Capabilities, error) {
	return api.Capabilities{
		Environment:  platform.ReadEnvironment(),
		Capabilities: platform.Capabilities(),
		Integrations: d.Config.Integrations,
	}, nil
}

func (d *daemon) agents(r *http.Request) ([]agent.Agent, error) {
	live := d.view.Load().agents
	if r.URL.Query().Get("all") != "true" {
		return append([]agent.Agent{}, live...), nil
	}
	recorded, err := d.store.Agents(r.Context(), maxAgents)
	if err != nil {
		return nil, err
	}
	// The registry knows more than the database about agents that are being measured.
	list := append([]agent.Agent{}, live...)
	for _, a := range recorded {
		if !slices.ContainsFunc(live, func(l agent.Agent) bool { return l.ID == a.ID }) {
			list = append(list, a)
		}
	}
	slices.SortFunc(list, func(x, y agent.Agent) int { return y.StartedAt.Compare(x.StartedAt) })
	return list, nil
}

var validID = regexp.MustCompile(`^[0-9a-f]{4,12}$`)

// find resolves a prefix to one run.
func (d *daemon) find(r *http.Request) (agent.Agent, error) {
	id := r.PathValue("id")
	if !validID.MatchString(id) {
		return agent.Agent{}, &api.Error{Status: http.StatusBadRequest,
			Message: fmt.Sprintf("%q is not an agent ID. An ID has 4 to 12 hexadecimal digits", id)}
	}
	matches, err := d.store.Find(r.Context(), id, 2)
	if err != nil {
		return agent.Agent{}, err
	}
	for _, live := range d.view.Load().agents {
		if !strings.HasPrefix(live.ID, id) {
			continue
		}
		// The registry knows more than the database about an agent that is being measured.
		matches = slices.DeleteFunc(matches, func(recorded agent.Agent) bool { return recorded.ID == live.ID })
		matches = append(matches, live)
	}
	switch len(matches) {
	case 0:
		return agent.Agent{}, &api.Error{Status: http.StatusNotFound, Message: fmt.Sprintf("no agent matches %q", id)}
	case 1:
		return matches[0], nil
	default:
		return agent.Agent{}, &api.Error{Status: http.StatusConflict,
			Message: fmt.Sprintf("more than one agent starts with %q. Use more digits", id)}
	}
}

func (d *daemon) agent(r *http.Request) (api.AgentDetail, error) {
	a, err := d.find(r)
	if err != nil {
		return api.AgentDetail{}, err
	}
	history, err := d.store.History(r.Context(), a.ID)
	if err != nil {
		return api.AgentDetail{}, err
	}
	events, err := d.store.Events(r.Context(), a.ID, 20)
	if err != nil {
		return api.AgentDetail{}, err
	}
	members := append([]agent.Member{}, d.view.Load().members[a.ID]...)
	return api.AgentDetail{Agent: a, Processes: members, History: history, Events: events}, nil
}

func (d *daemon) samples(r *http.Request) ([]agent.Sample, error) {
	a, err := d.find(r)
	if err != nil {
		return nil, err
	}
	var since time.Time
	if text := r.URL.Query().Get("since"); text != "" {
		if since, err = time.Parse(time.RFC3339, text); err != nil {
			return nil, &api.Error{Status: http.StatusBadRequest, Message: fmt.Sprintf("since: %q is not a time such as 2026-01-31T12:00:00Z", text)}
		}
	}
	return d.store.Samples(r.Context(), a.ID, since, maxSamples)
}

func (d *daemon) events(r *http.Request) ([]agent.Event, error) {
	limit := 50
	if text := r.URL.Query().Get("limit"); text != "" {
		n, err := strconv.Atoi(text)
		if err != nil || n < 1 || n > maxEvents {
			return nil, &api.Error{Status: http.StatusBadRequest, Message: fmt.Sprintf("limit must be between 1 and %d", maxEvents)}
		}
		limit = n
	}
	return d.store.Events(r.Context(), "", limit)
}

func (d *daemon) storage(r *http.Request) (api.Storage, error) {
	stats, err := d.store.Stats(r.Context())
	if err != nil {
		return api.Storage{}, err
	}
	return api.Storage{
		Path: stats.Path, SizeBytes: stats.Size, LimitBytes: d.Config.MaxSize,
		RetentionDays: int(d.Config.Retention.Hours() / 24),
		Runs:          stats.Agents, Samples: stats.Samples, Events: stats.Events,
		OldestSampleAt: stats.OldestSampleAt,
	}, nil
}
