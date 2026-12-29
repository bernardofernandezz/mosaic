// Command stresslab runs synthetic agents with a fixed schedule, with and without MOSAIC, and
// prints what they and the daemon used. BENCHMARKS.md explains the modes and the rules for
// publishing a number.
package main

import (
	"context"
	"crypto/sha256"
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// The workload. Changing a value makes new results incomparable with published ones.
const (
	agentMemory  = 96 << 20 // held by every agent, like the runtime of a real one
	helperMemory = 32 << 20 // held by a child that lives as long as its agent, like a tool server
	burstMemory  = 48 << 20 // held by a child that works and ends, like a compiler
	burstWork    = 1000     // MiB that a burst hashes. Fixed work, so a slower machine takes longer
	period       = 5 * time.Second
	quiet        = 2 // periods without a burst at the end, so that every scan has seen all work
)

// programName is how the daemon recognises the synthetic agents.
const programName = "stress-agent"

type options struct {
	modes    []string
	agents   int
	duration time.Duration
	runs     int
	mosaic   string
}

func main() {
	switch os.Getenv("STRESSLAB_ROLE") {
	case "agent":
		check(runAgent())
	case "helper":
		runHelper()
	case "burst":
		runBurst()
	default:
		var o options
		mode := flag.String("mode", "baseline,observed", "baseline, observed, or both separated by a comma")
		flag.IntVar(&o.agents, "agents", 8, "synthetic agents at the same time")
		flag.DurationVar(&o.duration, "duration", 60*time.Second, "length of one run, at least 20s")
		flag.IntVar(&o.runs, "runs", 3, "repetitions")
		flag.StringVar(&o.mosaic, "mosaic", "", "mosaic program to measure (default: build it from this repository)")
		flag.Parse()
		o.modes = strings.Split(*mode, ",")
		check(lab(context.Background(), o, os.Stdout))
	}
}

func check(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, "stresslab:", err)
		os.Exit(1)
	}
}

// metric is one line of the result.
type metric struct {
	name, unit string
	value      float64
}

func lab(ctx context.Context, o options, out io.Writer) error {
	for _, mode := range o.modes {
		switch mode {
		case "baseline", "observed":
		case "limited", "managed":
			return fmt.Errorf("mode %q needs MOSAIC v0.2.0, which does not exist yet", mode)
		default:
			return fmt.Errorf("unknown mode %q. Use baseline or observed", mode)
		}
	}
	switch {
	case o.duration < (quiet+2)*period:
		return fmt.Errorf("a run needs at least %v", (quiet+2)*period)
	case o.agents < 1 || o.runs < 1:
		return errors.New("agents and runs must be at least 1")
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
	if slices.Contains(o.modes, "observed") && o.mosaic == "" {
		o.mosaic = filepath.Join(dir, "mosaic"+filepath.Ext(program))
		build := exec.CommandContext(ctx, "go", "build", "-trimpath", "-o", o.mosaic, "github.com/bernardofernandezz/mosaic/cmd/mosaic")
		build.Env = append(os.Environ(), "CGO_ENABLED=0")
		if output, err := build.CombinedOutput(); err != nil {
			return fmt.Errorf("build mosaic: %w\n%s", err, output)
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

// synthetic is an agent that this program started.
type synthetic struct {
	*exec.Cmd
	stdin  io.Closer
	stdout *strings.Builder
}

func run(ctx context.Context, o options, mode, program, home string) ([]metric, error) {
	var observer *observer
	if mode == "observed" {
		var err error
		if observer, err = startObserver(ctx, o.mosaic, home); err != nil {
			return nil, err
		}
		defer observer.kill()
	}
	reader, err := platform.NewReader()
	if err != nil {
		return nil, err
	}
	registry := agent.NewRegistry([]agent.Integration{agent.NewIntegration("synthetic", []string{programName}, nil)}, reader, os.Getpid())

	agents := make([]synthetic, o.agents)
	cycles := int(o.duration / period)
	for i := range agents {
		// Bursts are spread evenly over a period, in the same way in every run.
		offset := period * time.Duration(i) / time.Duration(o.agents)
		if agents[i], err = startAgent(program, offset, cycles); err != nil {
			return nil, err
		}
		defer agents[i].stdin.Close() // ends the agent if this function gives up
	}

	var samples, memory, peak, cpuPressure, memoryPressure float64
	begin := time.Now()
	for tick := time.NewTicker(time.Second); time.Since(begin) < o.duration-time.Second; <-tick.C {
		processes, err := reader.Processes(registry.Interesting)
		if err != nil {
			return nil, err
		}
		registry.Update(time.Now(), processes)
		var total float64
		for _, a := range registry.Agents() {
			if _, bytes := a.Usage.Memory.Primary(); bytes != nil {
				total += float64(*bytes) / (1 << 20)
			}
		}
		host, err := reader.Host()
		if err != nil {
			return nil, err
		}
		if host.Pressure != nil {
			cpuPressure += host.Pressure.CPUSome
			memoryPressure += host.Pressure.MemorySome
		}
		samples, memory, peak = samples+1, memory+total, max(peak, total)
	}
	var observed []metric
	if observer != nil {
		if observed, err = observer.look(ctx); err != nil {
			return nil, err
		}
	}

	var completed, cpu float64
	for _, a := range agents {
		seconds, err := a.wait()
		if err == nil {
			completed++
		} else {
			fmt.Fprintln(os.Stderr, "stresslab: an agent did not finish:", err)
		}
		cpu += seconds
	}
	average := memory / samples
	result := []metric{
		{"Agents that finished", "%", 100 * completed / float64(o.agents)},
		{"Memory of the agents, average", "MiB", average},
		{"Memory of the agents, peak", "MiB", peak},
		{"Agents per GiB", "", float64(o.agents) / (average / 1024)},
		{"CPU time of the agents", "s", cpu},
	}
	if platformHasPressure(reader) {
		result = append(result,
			metric{"Pressure, CPU some", "%", cpuPressure / samples},
			metric{"Pressure, memory some", "%", memoryPressure / samples})
	}
	for _, m := range observed {
		if m.name == attributed {
			m = metric{attributed, "%", 100 * m.value / cpu}
		}
		result = append(result, m)
	}
	if observer != nil {
		return result, observer.stop(ctx)
	}
	return result, nil
}

func platformHasPressure(reader *platform.Reader) bool {
	host, err := reader.Host()
	return err == nil && host.Pressure != nil
}

func startAgent(program string, offset time.Duration, cycles int) (synthetic, error) {
	a := synthetic{Cmd: exec.Command(program, offset.String(), strconv.Itoa(cycles)), stdout: &strings.Builder{}}
	a.Env = append(os.Environ(), "STRESSLAB_ROLE=agent")
	a.Stdout, a.Stderr = a.stdout, os.Stderr
	var err error
	if a.stdin, err = a.StdinPipe(); err != nil {
		return a, err
	}
	return a, a.Start()
}

// wait returns the CPU time of the agent and its children, as the system counted it at their end.
func (a synthetic) wait() (seconds float64, err error) {
	if err := a.Wait(); err != nil {
		return 0, err
	}
	total := a.ProcessState.UserTime() + a.ProcessState.SystemTime()
	if runtime.GOOS == "windows" { // Linux has already added the finished children
		children, err := time.ParseDuration(strings.TrimSpace(a.stdout.String()))
		if err != nil {
			return 0, err
		}
		total += children
	}
	return total.Seconds(), nil
}

// attributed is the share of the real CPU time that the daemon assigned to the agents.
const attributed = "CPU time that MOSAIC attributed"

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
	d := &observer{cmd: exec.Command(program, "daemon", "run", "--log-file", filepath.Join(home, "daemon.log")), client: api.NewClient(home)}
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

// look asks the daemon what it saw and what it costs. It does so once, near the end of the run,
// because every question adds to the cost.
func (d *observer) look(ctx context.Context) ([]metric, error) {
	status, err := d.client.Status(ctx)
	if err != nil {
		return nil, err
	}
	agents, err := d.client.Agents(ctx, false)
	if err != nil {
		return nil, err
	}
	database, err := d.client.Storage(ctx)
	if err != nil {
		return nil, err
	}
	var cpu, processes float64
	for _, a := range agents {
		processes += float64(a.Usage.Processes)
		if a.Integration == "synthetic" {
			cpu += a.Usage.CPUSeconds
		}
	}
	var memory float64
	if _, bytes := status.Usage.Memory.Primary(); bytes != nil {
		memory = float64(*bytes) / (1 << 20)
	}
	return []metric{
		{attributed, "s", cpu},
		{"Daemon, memory", "MiB", memory},
		{"Daemon, CPU", "% of one CPU", status.Usage.CPUPercent},
		{"Daemon, one scan", "ms", status.Scans.AverageMS},
		{"Daemon, processes measured", "", processes},
		{"Daemon, database", "KiB", float64(database.SizeBytes) / 1024},
	}, nil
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

// report prints a table for BENCHMARKS.md.
func report(out io.Writer, mode string, runs [][]metric) error {
	fmt.Fprintf(out, "\n| Mode `%s` | Median | Lowest | Highest |\n| --- | ---: | ---: | ---: |\n", mode)
	for i, m := range runs[0] {
		var values []float64
		for _, r := range runs {
			values = append(values, r[i].value)
		}
		slices.Sort(values)
		if m.unit != "" {
			m.name += " (" + m.unit + ")"
		}
		_, err := fmt.Fprintf(out, "| %s | %.4g | %.4g | %.4g |\n", m.name, values[len(values)/2], values[0], values[len(values)-1])
		if err != nil {
			return err
		}
	}
	return nil
}

// runAgent follows the schedule in its arguments: an offset and a number of periods.
func runAgent() error {
	offset, err := time.ParseDuration(os.Args[1])
	if err != nil {
		return err
	}
	cycles, err := strconv.Atoi(os.Args[2])
	if err != nil {
		return err
	}
	go func() { // the lab is gone
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(1)
	}()
	memory := fill(agentMemory)
	child := func(role string) (*exec.Cmd, error) {
		self, err := os.Executable()
		cmd := exec.Command(self)
		cmd.Env = append(os.Environ(), "STRESSLAB_ROLE="+role)
		return cmd, err
	}
	helper, err := child("helper")
	if err != nil {
		return err
	}
	stdin, err := helper.StdinPipe()
	if err != nil {
		return err
	}
	if err := helper.Start(); err != nil {
		return err
	}
	time.Sleep(offset)
	var spent time.Duration
	tick := time.NewTicker(period)
	for i := range cycles {
		if i < cycles-quiet {
			burst, err := child("burst")
			if err != nil {
				return err
			}
			if err := burst.Run(); err != nil {
				return fmt.Errorf("burst: %w", err)
			}
			spent += burst.ProcessState.UserTime() + burst.ProcessState.SystemTime()
		}
		<-tick.C
	}
	stdin.Close()
	if err := helper.Wait(); err != nil {
		return fmt.Errorf("helper: %w", err)
	}
	spent += helper.ProcessState.UserTime() + helper.ProcessState.SystemTime()
	runtime.KeepAlive(memory)
	fmt.Println(spent)
	return nil
}

func runHelper() {
	memory := fill(helperMemory)
	_, _ = io.Copy(io.Discard, os.Stdin) // until the agent ends
	runtime.KeepAlive(memory)
}

func runBurst() {
	memory := fill(burstMemory)
	hash := sha256.New()
	for i := range burstWork {
		start := i % (burstMemory >> 20) << 20
		hash.Write(memory[start : start+1<<20])
	}
	runtime.KeepAlive(memory)
}

// fill returns memory in which every page is used and no two pages are equal, so that the system
// cannot share or drop them.
func fill(bytes int) []byte {
	memory := make([]byte, bytes)
	for i := 0; i < len(memory); i += 512 {
		copy(memory[i:], strconv.Itoa(i^os.Getpid()))
	}
	return memory
}
