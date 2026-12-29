package main

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/api"
)

// observer is a MOSAIC daemon with a private state directory.
type observer struct {
	cmd    *exec.Cmd
	client *api.Client
}

func startObserver(ctx context.Context, program, home string) (*observer, error) {
	if err := os.Mkdir(home, 0o700); err != nil {
		return nil, err
	}
	content := fmt.Sprintf("[[agents]]\nname = \"synthetic\"\nprograms = [%q]\n", programName)
	if err := os.WriteFile(filepath.Join(home, "config.toml"), []byte(content), 0o600); err != nil {
		return nil, err
	}
	d := &observer{
		cmd:    exec.Command(program, "daemon", "run", "--log-file", filepath.Join(home, "daemon.log")),
		client: api.NewClient(home),
	}
	d.cmd.Env = append(os.Environ(), "MOSAIC_HOME="+home)
	d.cmd.Stderr = os.Stderr
	if err := d.cmd.Start(); err != nil {
		return nil, err
	}
	for deadline := time.Now().Add(15 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		if _, err := d.client.Status(ctx); err == nil {
			return d, nil
		} else if time.Now().After(deadline) {
			d.kill()
			return nil, fmt.Errorf("the daemon does not answer: %w", err)
		}
	}
}

// observation is what the daemon saw and what it cost.
type observation struct {
	cpuSeconds float64 // CPU time that it assigned to the synthetic agents
	cost       []metric
}

// ask must run once, near the end of a run, because every question adds to the cost.
func (d *observer) ask(ctx context.Context) (observation, error) {
	status, err := d.client.Status(ctx)
	if err != nil {
		return observation{}, err
	}
	agents, err := d.client.Agents(ctx, false)
	if err != nil {
		return observation{}, err
	}
	database, err := d.client.Storage(ctx)
	if err != nil {
		return observation{}, err
	}
	var cpu, processes, memory float64
	for _, a := range agents {
		processes += float64(a.Usage.Processes)
		if a.Integration == "synthetic" {
			cpu += a.Usage.CPUSeconds
		}
	}
	if _, bytes := status.Usage.Memory.Primary(); bytes != nil {
		memory = mebibytes(*bytes)
	}
	return observation{cpuSeconds: cpu, cost: []metric{
		{"Daemon, memory", "MiB", memory},
		{"Daemon, CPU", "% of one CPU", status.Usage.CPUPercent},
		{"Daemon, one scan", "ms", status.Scans.AverageMS},
		{"Daemon, processes measured", "", processes},
		{"Daemon, database", "KiB", float64(database.SizeBytes) / 1024},
	}}, nil
}

func (d *observer) stop(ctx context.Context) error {
	if err := d.client.Shutdown(ctx); err != nil {
		return err
	}
	return d.cmd.Wait()
}

func (d *observer) kill() {
	if d.cmd.ProcessState == nil {
		_ = d.cmd.Process.Kill()
		_ = d.cmd.Wait()
	}
}
