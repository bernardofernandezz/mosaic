package main

import (
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"runtime"
	"strconv"
	"strings"
	"time"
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

// synthetic is an agent that this program started.
type synthetic struct {
	*exec.Cmd
	stdin  io.Closer
	stdout *strings.Builder
}

// startAgent starts an agent that waits for the offset and then works for a number of periods.
func startAgent(program string, offset time.Duration, periods int) (synthetic, error) {
	a := synthetic{Cmd: exec.Command(program, offset.String(), strconv.Itoa(periods)), stdout: &strings.Builder{}}
	a.Env = append(os.Environ(), roleVariable+"=agent")
	a.Stdout, a.Stderr = a.stdout, os.Stderr
	var err error
	if a.stdin, err = a.StdinPipe(); err != nil {
		return a, err
	}
	return a, a.Start()
}

// waitForAgents returns how many agents finished their schedule, and the CPU time of all of them in
// seconds.
func waitForAgents(agents []synthetic) (finished int, cpu float64) {
	for _, a := range agents {
		seconds, err := a.wait()
		if err != nil {
			fmt.Fprintln(os.Stderr, "stresslab: an agent did not finish:", err)
			continue
		}
		finished++
		cpu += seconds
	}
	return finished, cpu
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

// runAgent is an agent. It follows the schedule in its arguments, and prints the CPU time of its
// children.
func runAgent() error {
	offset, err := time.ParseDuration(os.Args[1])
	if err != nil {
		return err
	}
	periods, err := strconv.Atoi(os.Args[2])
	if err != nil {
		return err
	}
	go func() { // the lab is gone
		_, _ = io.Copy(io.Discard, os.Stdin)
		os.Exit(1)
	}()
	memory := fill(agentMemory)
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
	for i := range periods {
		if i < periods-quiet {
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

// child prepares another copy of this program.
func child(role string) (*exec.Cmd, error) {
	self, err := os.Executable()
	if err != nil {
		return nil, err
	}
	cmd := exec.Command(self)
	cmd.Env = append(os.Environ(), roleVariable+"="+role)
	return cmd, nil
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
