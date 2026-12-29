package main

import (
	"context"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// programName is how the daemon recognises the synthetic agents.
const programName = "stress-agent"

// lab runs every mode as often as the options say, and prints a table for each one.
func lab(ctx context.Context, o options, out io.Writer) error {
	if err := o.validate(); err != nil {
		return err
	}
	dir, err := os.MkdirTemp("", "stresslab")
	if err != nil {
		return err
	}
	defer os.RemoveAll(dir)
	program, err := copySelf(dir)
	if err != nil {
		return err
	}
	if o.mosaic == "" && slices.Contains(o.modes, "observed") {
		o.mosaic = filepath.Join(dir, "mosaic"+filepath.Ext(program))
		if err := buildMosaic(ctx, o.mosaic); err != nil {
			return err
		}
	}
	// The modes take turns, so that whatever else happens on the machine affects them equally.
	runs := map[string][][]metric{}
	for i := range o.runs {
		for _, mode := range o.modes {
			result, err := run(ctx, o, mode, program, filepath.Join(dir, "home"+strconv.Itoa(i)))
			if err != nil {
				return fmt.Errorf("run %d of %s: %w", i+1, mode, err)
			}
			runs[mode] = append(runs[mode], result)
		}
	}
	e := platform.ReadEnvironment()
	fmt.Fprintf(out, "%s %s, %s, %s, %d CPUs. %d agents, %v per run, %d runs per mode\n",
		e.OS, e.Version, e.Kind, e.Arch, runtime.NumCPU(), o.agents, o.duration, o.runs)
	for _, mode := range o.modes {
		if err := report(out, mode, runs[mode]); err != nil {
			return err
		}
	}
	return nil
}

// copySelf gives this program the name that marks a synthetic agent.
func copySelf(dir string) (string, error) {
	self, err := os.Executable()
	if err != nil {
		return "", err
	}
	content, err := os.ReadFile(self)
	if err != nil {
		return "", err
	}
	path := filepath.Join(dir, programName)
	if runtime.GOOS == "windows" {
		path += ".exe"
	}
	return path, os.WriteFile(path, content, 0o700)
}

func buildMosaic(ctx context.Context, path string) error {
	build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", path, "github.com/bernardofernandezz/mosaic/cmd/mosaic")
	build.Env = append(os.Environ(), "CGO_ENABLED=0")
	if output, err := build.CombinedOutput(); err != nil {
		return fmt.Errorf("build mosaic: %w\n%s", err, output)
	}
	return nil
}

// run measures one mode once.
func run(ctx context.Context, o options, mode, program, home string) ([]metric, error) {
	var daemon *observer
	if mode == "observed" {
		var err error
		if daemon, err = startObserver(ctx, o.mosaic, home); err != nil {
			return nil, err
		}
		defer daemon.kill()
	}
	agents := make([]synthetic, o.agents)
	for i := range agents {
		// Bursts are spread evenly over a period, in the same way in every run.
		offset := period * time.Duration(i) / time.Duration(o.agents)
		var err error
		if agents[i], err = startAgent(program, offset, int(o.duration/period)); err != nil {
			return nil, err
		}
		defer agents[i].stdin.Close() // ends the agent if this function gives up
	}
	use, err := sampleAgents(o.duration)
	if err != nil {
		return nil, err
	}
	var seen observation
	if daemon != nil {
		if seen, err = daemon.ask(ctx); err != nil {
			return nil, err
		}
	}
	finished, cpu := waitForAgents(agents)

	result := []metric{
		{"Agents that finished", "%", 100 * float64(finished) / float64(o.agents)},
		{"Memory of the agents, average", "MiB", use.memory},
		{"Memory of the agents, peak", "MiB", use.peak},
		{"Agents per GiB", "", float64(o.agents) / (use.memory / 1024)},
		{"CPU time of the agents", "s", cpu},
	}
	if use.hasPressure {
		result = append(result,
			metric{"Pressure, CPU some", "%", use.cpuPressure},
			metric{"Pressure, memory some", "%", use.memoryPressure})
	}
	if daemon == nil {
		return result, nil
	}
	result = append(result, metric{"CPU time that MOSAIC attributed", "%", 100 * seen.cpuSeconds / cpu})
	return append(result, seen.cost...), daemon.stop(ctx)
}

// usage is what the samples of one run say, on average except for the peak.
type usage struct {
	memory, peak                float64 // MiB
	hasPressure                 bool    // only Linux reports it
	cpuPressure, memoryPressure float64
}

// sampleAgents measures once per second, and stops before the first agent ends.
func sampleAgents(duration time.Duration) (usage, error) {
	reader, err := platform.NewReader()
	if err != nil {
		return usage{}, err
	}
	synthetic := agent.NewIntegration("synthetic", []string{programName}, nil)
	registry := agent.NewRegistry([]agent.Integration{synthetic}, reader, os.Getpid())

	var u usage
	var samples float64
	begin := time.Now()
	for tick := time.NewTicker(time.Second); time.Since(begin) < duration-time.Second; <-tick.C {
		processes, err := reader.Processes(registry.Candidate)
		if err != nil {
			return usage{}, err
		}
		registry.Update(time.Now(), processes)
		var total float64
		for _, a := range registry.Agents() {
			if _, bytes := a.Usage.Memory.Primary(); bytes != nil {
				total += mebibytes(*bytes)
			}
		}
		host, err := reader.Host()
		if err != nil {
			return usage{}, err
		}
		if p := host.Pressure; p != nil {
			u.hasPressure = true
			u.cpuPressure += p.CPUSome
			u.memoryPressure += p.MemorySome
		}
		samples, u.memory, u.peak = samples+1, u.memory+total, max(u.peak, total)
	}
	u.memory /= samples
	u.cpuPressure /= samples
	u.memoryPressure /= samples
	return u, nil
}

func mebibytes(bytes uint64) float64 { return float64(bytes) / (1 << 20) }
