package platform

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// Capabilities probes what this machine offers. Nothing is concluded from the kernel version,
// because controllers, delegation and swap depend on how the machine is set up.
func Capabilities() []Capability {
	limits, swap := probeDelegation(), hasSwap()
	answers := map[string]Capability{
		"process.discovery":   used("processes of your user, from /proc"),
		"process.scripts":     used("the script name comes from the command line in /proc"),
		"process.project":     used("the working directory of the agent"),
		"memory.resident":     used("RSS. Shared pages are counted once per process"),
		"memory.proportional": used("PSS. Shared pages are divided between the processes that use them"),
		"memory.private":      used("pages that only this process uses"),
		"memory.commit":       unsupported("Linux does not count committed memory per process"),
		"memory.swap":         used("swapped-out memory, with shared pages divided"),
		"memory.group":        used("memory.current: all memory charged to the cgroup, file cache included. Only for an agent that has a cgroup of its own"),
		"cpu.usage":           used("own time plus the time of finished children"),
		"pressure":            used("PSI: share of time in which work waited for a resource"),
		"storage.usage":       used("size of directories and free disk space"),

		"limit.memory.soft": limits.needs("memory", "memory.high", "memory.high: above the limit the group is slowed down and its memory is reclaimed. Nothing is killed"),
		"limit.memory.hard": limits.needs("memory", "memory.max", "memory.max: the kernel kills a process of the group when charged memory reaches the limit"),
		"limit.cpu":         limits.needs("cpu", "cpu.max", "cpu.max: the group is held to a share of CPU time"),
		"limit.processes":   limits.needs("pids", "pids.max", "pids.max: starting a process or a thread fails at the limit. Threads count too"),
		"freeze":            limits.needs("", "cgroup.freeze", "cgroup.freeze: the group stops running. Its memory stays in use"),
		"reclaim":           limits.needs("memory", "memory.reclaim", "memory.reclaim: moves cold pages out of memory. They are slow to come back"),
		"terminate.group":   limits.needs("", "cgroup.kill", "cgroup.kill: ends every process of the group at once"),
	}
	if !exists("/proc/self/smaps_rollup") {
		for _, name := range []string{"memory.proportional", "memory.private", "memory.swap"} {
			answers[name] = unsupported("the kernel has no /proc/PID/smaps_rollup (Linux 4.14 or later)")
		}
	}
	if !slices.Contains(controllersOf(cgroupRoot), "memory") {
		answers["memory.group"] = unsupported("cgroup v2 is not mounted, or it has no memory controller")
	}
	if !exists("/proc/pressure/memory") {
		answers["pressure"] = unsupported("the kernel has no pressure information, or it is switched off (boot option psi=1)")
	}
	if !swap && answers["limit.memory.soft"].Platform == Supported {
		answers["limit.memory.soft"] = Capability{Platform: Partial, Detail: "memory.high: this machine has no swap, so a group above the limit can stall instead of shrinking"}
	}
	if !swap && answers["reclaim"].Platform == Supported {
		answers["reclaim"] = Capability{Platform: Partial, Detail: "memory.reclaim: this machine has no swap, so only file cache can be reclaimed"}
	}
	return inOrder(answers)
}

// HasUserManager reports whether systemd runs for this user. That is what allows starting services
// and creating limits without root.
func HasUserManager() bool {
	runtime := os.Getenv("XDG_RUNTIME_DIR")
	if runtime == "" {
		runtime = fmt.Sprintf("/run/user/%d", os.Geteuid())
	}
	return exists(filepath.Join(runtime, "systemd", "private"))
}

// delegation says which cgroup features this user may use through the systemd user manager.
type delegation struct {
	directory   string
	controllers []string
	missing     string // why there is no delegation at all
}

func probeDelegation() delegation {
	if !exists(filepath.Join(cgroupRoot, "cgroup.controllers")) {
		return delegation{missing: "cgroup v2 is not mounted"}
	}
	if !HasUserManager() {
		return delegation{missing: "systemd does not run for your user, and without it MOSAIC may not create groups"}
	}
	user := os.Geteuid()
	directory := filepath.Join(cgroupRoot, "user.slice", fmt.Sprintf("user-%d.slice", user), fmt.Sprintf("user@%d.service", user))
	return delegation{directory: directory, controllers: controllersOf(directory)}
}

// needs answers for an operation that depends on a controller and on a control file.
func (d delegation) needs(controller, file, detail string) Capability {
	switch {
	case d.missing != "":
		return unsupported(d.missing)
	case controller != "" && !slices.Contains(d.controllers, controller):
		return unsupported(fmt.Sprintf("the %s controller is not delegated to your user", controller))
	case !exists(filepath.Join(d.directory, file)):
		return unsupported("the kernel has no " + file)
	default:
		return available(detail)
	}
}

func controllersOf(directory string) []string {
	content, err := os.ReadFile(filepath.Join(directory, "cgroup.controllers"))
	if err != nil {
		return nil
	}
	return strings.Fields(string(content))
}

func hasSwap() bool {
	content, err := os.ReadFile("/proc/meminfo")
	return err == nil && parseSizes(string(content))["SwapTotal"] > 0
}

func exists(path string) bool {
	_, err := os.Stat(path)
	return err == nil
}
