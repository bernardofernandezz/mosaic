package daemon

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/storage"
)

func TestRequests(t *testing.T) {
	d := idleDaemon(t)
	now := time.Unix(1_800_000_000, 0).UTC()
	recorded := agent.Agent{ID: "abcd00000001", Integration: "codex", Phase: agent.PhaseRunning, StartedAt: now, LastSeenAt: now}
	if err := recorded.Exit(now); err != nil {
		t.Fatal(err)
	}
	if err := d.store.Write(t.Context(), storage.Batch{Agents: []agent.Agent{recorded}}); err != nil {
		t.Fatal(err)
	}
	d.view.Store(&view{agents: []agent.Agent{
		{ID: "abcd00000002", Integration: "codex", Phase: agent.PhaseRunning},
		{ID: "ffff00000003", Integration: "codex", Phase: agent.PhaseRunning},
	}})
	server := httptest.NewServer(d.server().Handler)
	defer server.Close()

	for _, c := range []struct {
		method, path string
		status       int
		want         string
	}{
		{"GET", "/v1/capabilities", 200, `"name":"process.discovery"`},
		{"GET", "/v1/agents/ffff", 200, `"id":"ffff00000003"`},
		{"GET", "/v1/agents/abcd00000001", 200, `"phase":"exited"`},
		{"GET", "/v1/agents/abcd", 409, "more than one agent starts with"}, // one runs, the other is history
		{"GET", "/v1/agents/abce", 404, "no agent matches"},
		{"GET", "/v1/agents/abc", 400, "is not an agent ID"},
		{"GET", "/v1/agents/%25%27--", 400, "is not an agent ID"},
		{"GET", "/v1/agents/ffff/samples?since=yesterday", 400, "is not a time"},
		{"GET", "/v1/agents/ffff/samples", 200, "[]"},
		{"GET", "/v1/events?limit=1001", 400, "limit must be between"},
		{"GET", "/v1/events?limit=x", 400, "limit must be between"},
		{"GET", "/v1/nothing", 404, "this daemon does not know GET"},
		{"GET", "/v1/shutdown", 404, "this daemon does not know GET"}, // reading must not stop anything
		{"DELETE", "/v1/agents/ffff", 404, "this daemon does not know DELETE"},
	} {
		request, err := http.NewRequestWithContext(t.Context(), c.method, server.URL+c.path, nil)
		if err != nil {
			t.Fatal(err)
		}
		response, err := http.DefaultClient.Do(request)
		if err != nil {
			t.Fatal(err)
		}
		var body json.RawMessage
		if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
			t.Errorf("%s %s: the answer is not JSON: %v", c.method, c.path, err)
		}
		response.Body.Close()
		if response.StatusCode != c.status || !strings.Contains(string(body), c.want) {
			t.Errorf("%s %s: %d %s\nwant %d with %q", c.method, c.path, response.StatusCode, body, c.status, c.want)
		}
	}
}
