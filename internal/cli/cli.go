// Package cli implements the command line. DESIGN.md is its contract: streams, exit codes, JSON keys
// and wording.
package cli

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"os/signal"
	"runtime"
	"runtime/debug"
	"strings"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
)

// The exit codes that DESIGN.md promises.
const (
	exitOK         = 0
	exitFailed     = 1
	exitUsage      = 2
	exitNotRunning = 3
)

// errChecks makes doctor fail without another message, because its table says everything.
var errChecks = errors.New("a check failed")

// usageError marks mistakes in the command itself.
type usageError struct{ error }

// app is what the commands share.
type app struct {
	out, err io.Writer
	json     bool
}

// Main runs one command and returns its exit code.
func Main(args []string, stdout, stderr io.Writer) int {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	a := &app{out: stdout, err: stderr}
	root := a.root()
	root.SetArgs(args)
	root.SetOut(stdout)
	root.SetErr(stderr)

	cmd, err := root.ExecuteContextC(ctx)
	if err == nil {
		return exitOK
	}
	var usage usageError
	var answer *api.Error
	message := clean(strings.ReplaceAll(err.Error(), "\n", "; ")) // several errors become one line
	switch {
	case errors.Is(err, errChecks):
		return exitFailed
	case errors.Is(err, ipc.ErrNotRunning):
		fmt.Fprintln(stderr, "mosaic: the daemon is not running\nStart it with: mosaic daemon start")
		return exitNotRunning
	case errors.As(err, &usage), strings.HasPrefix(err.Error(), "unknown command"),
		errors.As(err, &answer) && answer.Status == http.StatusBadRequest:
		fmt.Fprintf(stderr, "mosaic: %s\nSee: %s --help\n", message, cmd.CommandPath())
		return exitUsage
	default:
		fmt.Fprintf(stderr, "mosaic: %s\n", message)
		if answer != nil && answer.Status == http.StatusNotFound {
			fmt.Fprintln(stderr, "See every recorded agent with: mosaic agents list --all")
		}
		return exitFailed
	}
}

func (a *app) root() *cobra.Command {
	root := &cobra.Command{
		Use:   "mosaic",
		Short: "See what your coding agents really use",
		Long: "MOSAIC finds the coding agents on this machine, groups the processes they started, and\n" +
			"shows what each one uses. This version only observes. It never changes an agent.",
		Version:       readBuild().Version,
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.SetVersionTemplate("{{.Version}}\n")
	root.CompletionOptions.HiddenDefaultCmd = true
	root.PersistentFlags().BoolVar(&a.json, "json", false, "print JSON instead of text")
	root.SetFlagErrorFunc(func(_ *cobra.Command, err error) error { return usageError{err} })
	root.AddCommand(
		a.discover(), a.doctor(),
		group("daemon", "Start, stop and check the background daemon", a.daemonStart(), a.daemonStop(), a.daemonStatus(), a.daemonRun()),
		group("agents", "List and inspect agents", a.agentsList(), a.agentsInspect(), a.agentsHistory()),
		a.monitor(), a.events(),
		group("storage", "See what is kept on disk", a.storageStatus()),
		a.version(),
	)
	return root
}

// group is a command that only holds other commands.
func group(name, short string, children ...*cobra.Command) *cobra.Command {
	cmd := &cobra.Command{
		Use:   name,
		Short: short,
		Args: func(cmd *cobra.Command, args []string) error {
			if len(args) > 0 {
				return usageError{fmt.Errorf("unknown command %q for %q", args[0], cmd.CommandPath())}
			}
			return nil
		},
		RunE: func(cmd *cobra.Command, _ []string) error { return cmd.Help() },
	}
	cmd.AddCommand(children...)
	return cmd
}

// exactly checks the number of arguments and names the missing one.
func exactly(names ...string) cobra.PositionalArgs {
	return func(_ *cobra.Command, args []string) error {
		if len(args) < len(names) {
			return usageError{fmt.Errorf("the %s is missing", names[len(args)])}
		}
		if len(args) > len(names) {
			return usageError{fmt.Errorf("unexpected argument %q", args[len(names)])}
		}
		return nil
	}
}

// client connects to the daemon of this user.
func client() (*api.Client, error) {
	paths, err := config.Locate()
	if err != nil {
		return nil, err
	}
	return api.NewClient(paths.State), nil
}

func (a *app) printJSON(value any) error {
	encoder := json.NewEncoder(a.out)
	encoder.SetIndent("", "  ")
	encoder.SetEscapeHTML(false)
	return encoder.Encode(value)
}

// build says which program this is. The Go toolchain stores it. The version comes from the Git tag.
type build struct {
	Version  string `json:"version"`
	Commit   string `json:"commit"`
	Modified bool   `json:"modified"`
	Go       string `json:"go"`
	OS       string `json:"os"`
	Arch     string `json:"arch"`
}

func readBuild() build {
	b := build{Version: "dev", OS: runtime.GOOS, Arch: runtime.GOARCH}
	info, ok := debug.ReadBuildInfo()
	if !ok {
		return b
	}
	b.Go = info.GoVersion
	if v := info.Main.Version; v != "" && v != "(devel)" {
		b.Version = v
	}
	for _, setting := range info.Settings {
		switch setting.Key {
		case "vcs.revision":
			b.Commit = setting.Value
		case "vcs.modified":
			b.Modified = setting.Value == "true"
		}
	}
	return b
}

func (a *app) version() *cobra.Command {
	return &cobra.Command{
		Use:   "version",
		Short: "Print version and build",
		Args:  exactly(),
		RunE: func(*cobra.Command, []string) error {
			b := readBuild()
			if a.json {
				return a.printJSON(b)
			}
			line := fmt.Sprintf("mosaic %s %s/%s %s", b.Version, b.OS, b.Arch, b.Go)
			if b.Commit != "" {
				line += " commit " + b.Commit[:min(12, len(b.Commit))]
			}
			_, err := fmt.Fprintln(a.out, line)
			return err
		},
	}
}
