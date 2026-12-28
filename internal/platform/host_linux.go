package platform

import (
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"strings"
	"time"

	"golang.org/x/sys/unix"
)

type cpuReading struct{ busy, total uint64 }

// Host reads the state of the machine.
func (r *Reader) Host() (Host, error) {
	content, err := os.ReadFile("/proc/meminfo")
	if err != nil {
		return Host{}, fmt.Errorf("read host memory: %w", err)
	}
	sizes := parseSizes(string(content))
	if sizes["MemTotal"] == 0 {
		return Host{}, errors.New("read host memory: /proc/meminfo has no MemTotal")
	}
	host := Host{
		CPUs:            runtime.NumCPU(),
		MemoryTotal:     sizes["MemTotal"],
		MemoryAvailable: sizes["MemAvailable"],
		SwapTotal:       new(sizes["SwapTotal"]),
		SwapUsed:        new(sizes["SwapTotal"] - sizes["SwapFree"]),
		Pressure:        readPressure(),
	}
	if now, err := readHostCPU(); err == nil {
		if before := r.hostCPU; before.total != 0 && now.total > before.total {
			host.CPUPercent = new(100 * float64(now.busy-before.busy) / float64(now.total-before.total))
		}
		r.hostCPU = now
	}
	return host, nil
}

func readHostCPU() (cpuReading, error) {
	content, err := os.ReadFile("/proc/stat")
	if err != nil {
		return cpuReading{}, err
	}
	line, _, _ := strings.Cut(string(content), "\n")
	fields := strings.Fields(line)
	if len(fields) < 9 || fields[0] != "cpu" {
		return cpuReading{}, errors.New("unexpected format of /proc/stat")
	}
	var reading cpuReading
	// user, nice, system, idle, iowait, irq, softirq, steal. Guest time is already part of user.
	for i, field := range fields[1:9] {
		n, err := strconv.ParseUint(field, 10, 64)
		if err != nil {
			return cpuReading{}, fmt.Errorf("unexpected format of /proc/stat: %w", err)
		}
		reading.total += n
		if i != 3 && i != 4 {
			reading.busy += n
		}
	}
	return reading, nil
}

func bootTime() (time.Time, error) {
	content, err := os.ReadFile("/proc/stat")
	if err != nil {
		return time.Time{}, fmt.Errorf("read the boot time: %w", err)
	}
	for line := range strings.Lines(string(content)) {
		if value, ok := strings.CutPrefix(line, "btime "); ok {
			seconds, err := strconv.ParseInt(strings.TrimSpace(value), 10, 64)
			if err != nil {
				return time.Time{}, fmt.Errorf("read the boot time: %w", err)
			}
			return time.Unix(seconds, 0).UTC(), nil
		}
	}
	return time.Time{}, errors.New("read the boot time: /proc/stat has no btime")
}

// readPressure returns nil if the kernel has no PSI, or has it switched off.
func readPressure() *Pressure {
	var p Pressure
	for file, targets := range map[string]map[string]*float64{
		"cpu":    {"some": &p.CPUSome},
		"memory": {"some": &p.MemorySome, "full": &p.MemoryFull},
		"io":     {"some": &p.IOSome, "full": &p.IOFull},
	} {
		content, err := os.ReadFile("/proc/pressure/" + file)
		if err != nil {
			return nil
		}
		for line := range strings.Lines(string(content)) {
			// some avg10=0.00 avg60=0.00 avg300=0.00 total=0
			fields := strings.Fields(line)
			if len(fields) < 2 || targets[fields[0]] == nil {
				continue
			}
			value, ok := strings.CutPrefix(fields[1], "avg10=")
			percent, err := strconv.ParseFloat(value, 64)
			if !ok || err != nil {
				return nil
			}
			*targets[fields[0]] = percent
		}
	}
	return &p
}

// ReadEnvironment says where MOSAIC runs and what that limits.
func ReadEnvironment() Environment {
	release, _ := os.ReadFile("/proc/sys/kernel/osrelease")
	env := Environment{
		OS:       runtime.GOOS,
		Arch:     runtime.GOARCH,
		Kind:     kernelKind(string(release)),
		Version:  strings.TrimSpace(string(release)),
		Elevated: os.Geteuid() == 0,
		Notes:    []string{},
	}
	switch env.Kind {
	case "wsl2":
		env.Notes = append(env.Notes,
			"memory, CPU and pressure describe the WSL2 virtual machine, not Windows",
			"agents started on the Windows side are not visible here. Run MOSAIC for Windows to see them")
	case "wsl1":
		env.Notes = append(env.Notes, "WSL1 is not a Linux kernel: there are no cgroups and no pressure information")
	}
	return env
}

// kernelKind recognises the kernels that Microsoft builds for WSL. WSL1 reports "4.4.0-…-Microsoft".
func kernelKind(release string) string {
	switch lower := strings.ToLower(release); {
	case strings.Contains(lower, "wsl2"), strings.Contains(lower, "microsoft-standard"):
		return "wsl2"
	case strings.Contains(lower, "microsoft"):
		return "wsl1"
	default:
		return "native"
	}
}

// FreeSpace returns what the current user can still write to the disk that holds a path.
func FreeSpace(path string) (uint64, error) {
	var info unix.Statfs_t
	if err := unix.Statfs(path, &info); err != nil {
		return 0, fmt.Errorf("read free disk space: %w", err)
	}
	return info.Bavail * uint64(info.Bsize), nil
}
