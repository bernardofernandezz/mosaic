package cli

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/agent"
	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// The results of a check. A warning names a limit, and everything still works.
const (
	checkOK      = "ok"
	checkWarning = "warning"
	checkFailed  = "failed"
)

type check struct {
	Name    string `json:"name"`
	Result  string `json:"result"`
	Message string `json:"message"`
}

// diagnosis is what "doctor --json" prints.
type diagnosis struct {
	Build  build   `json:"build"`
	Checks []check `json:"checks"`
	api.Capabilities
}

func (a *app) doctor() *cobra.Command {
	return &cobra.Command{
		Use:   "doctor",
		Short: "Check the installation and show what this machine supports",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			d := diagnose(cmd.Context())
			var err error
			if a.json {
				err = a.printJSON(d)
			} else {
				err = a.printDiagnosis(d)
			}
			for _, c := range d.Checks {
				if err == nil && c.Result == checkFailed {
					err = errChecks
				}
			}
			return err
		},
	}
}

func diagnose(ctx context.Context) diagnosis {
	d := diagnosis{Build: readBuild()}
	d.Environment = platform.ReadEnvironment()
	d.Capabilities.Capabilities = platform.Capabilities()
	d.Integrations = agent.BuiltIn(os.Getenv)
	add := func(name, result, message string) { d.Checks = append(d.Checks, check{name, result, message}) }

	add("platform", checkOK, fmt.Sprintf("%s, %s, %s", d.Environment.Version, d.Environment.Arch, d.Environment.Kind))
	for _, note := range d.Environment.Notes {
		add("platform", checkWarning, note)
	}
	if d.Environment.Elevated {
		add("privileges", checkWarning, "running with administrator rights. MOSAIC does not need them. Run it as your normal user")
	} else {
		add("privileges", checkOK, "running as a normal user, which is all MOSAIC needs")
	}

	paths, err := config.Locate()
	if err != nil {
		add("configuration", checkFailed, err.Error())
		return d // without the paths there is nothing else to check
	}
	if settings, err := config.Load(paths.File); err != nil {
		add("configuration", checkFailed, err.Error())
	} else {
		d.Integrations = settings.Integrations
		if _, err := os.Stat(paths.File); err != nil {
			add("configuration", checkOK, path(paths.File)+" does not exist, so the defaults apply")
		} else {
			add("configuration", checkOK, path(paths.File))
		}
		begin := time.Now()
		if agents, err := scanOnce(); err != nil {
			add("discovery", checkFailed, err.Error())
		} else {
			add("discovery", checkOK, fmt.Sprintf("found %s in %d ms", plural(len(agents), "agent", "agents"), time.Since(begin).Milliseconds()))
		}
	}

	if _, err := os.Stat(paths.State); errors.Is(err, fs.ErrNotExist) {
		add("state", checkOK, path(paths.State)+" does not exist yet. The daemon creates it")
	} else if err := ipc.PrepareDir(paths.State); err != nil {
		add("state", checkFailed, err.Error())
	} else {
		add("state", checkOK, path(paths.State))
	}

	status, err := ask(ctx, (*api.Client).Status)
	switch {
	case errors.Is(err, ipc.ErrNotRunning):
		add("daemon", checkWarning, "not running, so nothing is recorded. Start it with: mosaic daemon start")
	case err != nil:
		add("daemon", checkFailed, err.Error())
	case status.Version != d.Build.Version:
		add("daemon", checkWarning, fmt.Sprintf("version %s runs, and this is %s. Restart it with: mosaic daemon stop, then mosaic daemon start", status.Version, d.Build.Version))
	default:
		add("daemon", checkOK, fmt.Sprintf("running as process %d, %s, %d failed", status.PID, plural(status.Scans.Count, "scan", "scans"), status.Scans.Failed))
	}
	for _, warning := range status.Warnings {
		add("daemon", checkWarning, warning)
	}
	return d
}

func (a *app) printDiagnosis(d diagnosis) error {
	checks := &table{header: []string{"CHECK", "RESULT", "DETAIL"}}
	for _, c := range d.Checks {
		checks.add(c.Name, c.Result, clean(c.Message))
	}
	capabilities := &table{header: []string{"CAPABILITY", "MACHINE", "USED", "DETAIL"}}
	for _, c := range d.Capabilities.Capabilities {
		inUse := "no"
		if c.InUse {
			inUse = "yes"
		}
		capabilities.add(c.Name, string(c.Platform), inUse, clean(c.Detail))
	}
	integrations := &table{header: []string{"AGENT", "LEVEL", "FEATURES", "PROGRAM"}}
	for _, i := range d.Integrations {
		integrations.add(clean(i.Name), string(i.Level), i.Features.String(), clean(findProgram(i.Programs)))
	}
	fmt.Fprintf(a.out, "mosaic %s\n", d.Build.Version)
	for _, t := range []*table{checks, capabilities, integrations} {
		if _, err := fmt.Fprintln(a.out); err != nil {
			return err
		}
		if err := t.print(a.out); err != nil {
			return err
		}
	}
	return nil
}

// findProgram says where the program of an agent is installed. Agents are found by the name of
// their process, so this only helps to explain why there are none.
func findProgram(names []string) string {
	for _, name := range names {
		if found, err := exec.LookPath(name); err == nil {
			return path(found)
		}
	}
	return cmp.Or(strings.Join(names, ", "), none) + " (not in PATH)"
}
