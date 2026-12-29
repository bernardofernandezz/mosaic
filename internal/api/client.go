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
	"path/filepath"
	"strconv"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Client talks to the daemon of one state directory. Every method returns ipc.ErrNotRunning if there
// is none.
type Client struct {
	stateDir string
	http     http.Client
	// timeout limits each request. A daemon that hangs must not hang the command.
	timeout time.Duration
}

// NewClient prepares a client. It does not connect yet.
func NewClient(stateDir string) *Client {
	return &Client{stateDir: stateDir, timeout: 10 * time.Second, http: http.Client{Transport: &http.Transport{
		DisableKeepAlives: true, // one question per command
		DialContext: func(ctx context.Context, _, _ string) (net.Conn, error) {
			return ipc.Dial(ctx, stateDir)
		},
	}}}
}

// Status asks how the daemon is.
func (c *Client) Status(ctx context.Context) (Status, error) {
	return request[Status](ctx, c, http.MethodGet, "/v1/status", nil)
}

// Host asks for the state of the machine.
func (c *Client) Host(ctx context.Context) (platform.Host, error) {
	return request[platform.Host](ctx, c, http.MethodGet, "/v1/host", nil)
}

// Agents asks for running agents and leftovers, or for all recorded runs.
func (c *Client) Agents(ctx context.Context, all bool) ([]agent.Agent, error) {
	return request[[]agent.Agent](ctx, c, http.MethodGet, "/v1/agents", url.Values{"all": {strconv.FormatBool(all)}})
}

// Agent asks for one run. A unique prefix of the ID is enough.
func (c *Client) Agent(ctx context.Context, id string) (AgentDetail, error) {
	return request[AgentDetail](ctx, c, http.MethodGet, "/v1/agents/"+url.PathEscape(id), nil)
}

// Samples asks for recorded measurements since a moment, oldest first.
func (c *Client) Samples(ctx context.Context, id string, since time.Time) ([]agent.Sample, error) {
	return request[[]agent.Sample](ctx, c, http.MethodGet, "/v1/agents/"+url.PathEscape(id)+"/samples",
		url.Values{"since": {since.UTC().Format(time.RFC3339)}})
}

// Events asks for the audit log, newest first.
func (c *Client) Events(ctx context.Context, limit int) ([]agent.Event, error) {
	return request[[]agent.Event](ctx, c, http.MethodGet, "/v1/events", url.Values{"limit": {strconv.Itoa(limit)}})
}

// Storage asks for the state of the database.
func (c *Client) Storage(ctx context.Context) (Storage, error) {
	return request[Storage](ctx, c, http.MethodGet, "/v1/storage", nil)
}

// Shutdown asks the daemon to stop. It returns when the daemon accepted, not when it has stopped.
func (c *Client) Shutdown(ctx context.Context) error {
	_, err := request[struct{}](ctx, c, http.MethodPost, "/v1/shutdown", nil)
	return err
}

// request sends one request and decodes the answer. Answers above 399 become an *Error.
func request[T any](ctx context.Context, c *Client, method, path string, query url.Values) (T, error) {
	var answer T
	ctx, cancel := context.WithTimeout(ctx, c.timeout)
	defer cancel()
	address := url.URL{Scheme: "http", Host: "mosaic", RawPath: path, RawQuery: query.Encode()}
	address.Path, _ = url.PathUnescape(path)
	req, err := http.NewRequestWithContext(ctx, method, address.String(), nil)
	if err != nil {
		return answer, err
	}
	response, err := c.http.Do(req)
	if errors.Is(err, ipc.ErrNotRunning) {
		return answer, ipc.ErrNotRunning
	} else if errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return answer, fmt.Errorf("the daemon did not answer within %v. Its log is %s", c.timeout, filepath.Join(c.stateDir, "daemon.log"))
	} else if err != nil {
		if outer, ok := errors.AsType[*url.Error](err); ok {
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
