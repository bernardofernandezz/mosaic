package daemon

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
)

const (
	startTimeout = 15 * time.Second
	stopTimeout  = 15 * time.Second
)

// Started describes the result of Start.
type Started struct {
	Status api.Status
	// Already is true if the daemon was running before.
	Already bool
	// Hint is a limitation of the way the daemon was started. Usually empty.
	Hint string
}

// Start starts the daemon in the background and returns when it answers.
func Start(ctx context.Context, paths config.Paths) (Started, error) {
	if err := ipc.PrepareDir(paths.State); err != nil {
		return Started{}, err
	}
	// Shells that open together can all run this. One starts the daemon, and the others find it running.
	release, err := lock(ctx, paths.State, ipc.StartLock, startTimeout)
	if errors.Is(err, ipc.ErrLocked) {
		return Started{}, fmt.Errorf("another \"mosaic daemon start\" is still waiting for the daemon after %v", startTimeout)
	} else if err != nil {
		return Started{}, err
	}
	defer release()
	client := api.NewClient(paths.State)
	status, err := client.Status(ctx)
	if err == nil {
		return Started{Status: status, Already: true}, nil
	} else if !errors.Is(err, ipc.ErrNotRunning) {
		return Started{}, err
	}
	// This would stop the daemon too, but here the user sees the reason at once.
	if _, err := config.Load(paths.File); err != nil {
		return Started{}, err
	}
	program, err := os.Executable()
	if err != nil {
		return Started{}, fmt.Errorf("find the mosaic program: %w", err)
	}
	logPath := filepath.Join(paths.State, "daemon.log")
	log, err := OpenLog(logPath) // systemd would create it with permissions for others
	if err != nil {
		return Started{}, err
	}
	logged := log.size
	log.Close()
	hint, err := launch(program, []string{"daemon", "run", "--log-file", logPath}, logPath, paths)
	if err != nil {
		return Started{}, fmt.Errorf("start the daemon: %w", err)
	}
	if status, err = waitForAnswer(ctx, client, logPath, logged); err != nil {
		return Started{}, err
	}
	return Started{Status: status, Hint: hint}, nil
}

// waitForAnswer returns when the new daemon answers, or when it says in its log why it gave up. The
// log is read from an offset, because earlier daemons wrote to it too.
func waitForAnswer(ctx context.Context, client *api.Client, logPath string, offset int64) (api.Status, error) {
	ctx, cancel := context.WithTimeout(ctx, startTimeout)
	defer cancel()
	for {
		if status, err := client.Status(ctx); err == nil {
			return status, nil
		}
		if reason := lastError(logPath, offset); reason != "" {
			return api.Status{}, fmt.Errorf("the daemon could not start: %s", reason)
		}
		select {
		case <-ctx.Done():
			return api.Status{}, fmt.Errorf("the daemon did not answer within %v. Its log is %s", startTimeout, logPath)
		case <-time.After(50 * time.Millisecond):
		}
	}
}

// lastError returns why the daemon gave up, if its log says so after an offset.
func lastError(path string, offset int64) string {
	content, err := os.ReadFile(path)
	if err != nil || int64(len(content)) < offset {
		return ""
	}
	for line := range bytes.Lines(content[offset:]) {
		var entry struct{ Msg, Error string }
		if json.Unmarshal(line, &entry) == nil && entry.Msg == failedMessage {
			return entry.Error
		}
	}
	return ""
}

// Stop asks the daemon to stop and returns when it has. It returns ipc.ErrNotRunning if there is
// nothing to stop.
func Stop(ctx context.Context, paths config.Paths) error {
	client := api.NewClient(paths.State)
	status, err := client.Status(ctx)
	if err != nil {
		return err
	}
	if err := client.Shutdown(ctx); err != nil {
		return err
	}
	// The daemon releases the lock as its very last action.
	release, err := lock(ctx, paths.State, ipc.DaemonLock, stopTimeout)
	if errors.Is(err, ipc.ErrLocked) {
		return fmt.Errorf("the daemon accepted the request but still runs after %v. Its process is %d", stopTimeout, status.PID)
	} else if err != nil {
		return err
	}
	release()
	return nil
}
