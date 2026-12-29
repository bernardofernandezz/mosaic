package cli

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/daemon"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
)

func (a *app) daemonRun() *cobra.Command {
	var logFile string
	cmd := &cobra.Command{
		Use:   "run",
		Short: "Run the daemon in the foreground, until Ctrl+C",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := config.Locate()
			if err != nil {
				return err
			}
			settings, err := config.Load(paths.File)
			if err != nil {
				return err
			}
			options := &slog.HandlerOptions{Level: settings.LogLevel}
			var handler slog.Handler = slog.NewTextHandler(a.err, options)
			if a.json {
				handler = slog.NewJSONHandler(a.err, options)
			}
			if logFile != "" {
				file, err := daemon.OpenLog(logFile)
				if err != nil {
					return err
				}
				defer file.Close()
				handler = slog.NewJSONHandler(file, options)
			}
			return daemon.Run(cmd.Context(), daemon.Options{
				Paths: paths, Config: settings, Version: readBuild().Version, Log: slog.New(handler),
			})
		},
	}
	cmd.Flags().StringVar(&logFile, "log-file", "", "write the log as JSON to this file instead of stderr")
	return cmd
}

func (a *app) daemonStart() *cobra.Command {
	return &cobra.Command{
		Use:   "start",
		Short: "Start the daemon in the background",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := config.Locate()
			if err != nil {
				return err
			}
			result, err := daemon.Start(cmd.Context(), paths)
			if err != nil {
				return err
			}
			if result.Hint != "" {
				fmt.Fprintln(a.err, "mosaic: "+clean(result.Hint))
			}
			if a.json {
				return a.printJSON(result.Status)
			}
			verb := "started"
			if result.Already {
				verb = "already running"
			}
			_, err = fmt.Fprintf(a.out, "daemon %s, process %d, watching %s\n",
				verb, result.Status.PID, plural(result.Status.Agents, "agent", "agents"))
			return err
		},
	}
}

func (a *app) daemonStop() *cobra.Command {
	return &cobra.Command{
		Use:   "stop",
		Short: "Stop the daemon. Agents are not affected",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, err := config.Locate()
			if err != nil {
				return err
			}
			err = daemon.Stop(cmd.Context(), paths)
			was := !errors.Is(err, ipc.ErrNotRunning)
			if err != nil && was {
				return err
			}
			if a.json {
				return a.printJSON(map[string]bool{"was_running": was})
			}
			text := "daemon stopped"
			if !was {
				text = "the daemon was not running"
			}
			_, err = fmt.Fprintln(a.out, text)
			return err
		},
	}
}

func (a *app) daemonStatus() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show how the daemon is and what it uses itself",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			status, err := ask(cmd.Context(), (*api.Client).Status)
			if err != nil {
				return err
			}
			if a.json {
				return a.printJSON(status)
			}
			measure, bytes := status.Usage.Memory.Primary()
			scans := status.Scans
			list := [][2]string{
				{"daemon", fmt.Sprintf("running for %s, process %d, version %s", span(time.Since(status.StartedAt)), status.PID, status.Version)},
				{"mode", status.Mode + ", nothing is ever modified"},
				{"agents", fmt.Sprintf("%d running", status.Agents)},
				{"scans", fmt.Sprintf("%d, one every %gs, %d failed, %.1f ms on average", scans.Count, scans.IntervalSeconds, scans.Failed, scans.AverageMS)},
				{"uses", fmt.Sprintf("%s %s memory, %.2f%% of one CPU", optionalSize(bytes), measure, status.Usage.CPUPercent)},
				{"state", path(status.StateDir)},
				{"config", path(status.ConfigFile)},
			}
			for _, warning := range status.Warnings {
				list = append(list, [2]string{"warning", clean(warning)})
			}
			return pairs(a.out, list)
		},
	}
}

// ask connects to the daemon and asks one question. A daemon that hangs must not hang the command.
func ask[T any](ctx context.Context, question func(*api.Client, context.Context) (T, error)) (T, error) {
	c, err := client()
	if err != nil {
		var nothing T
		return nothing, err
	}
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return question(c, ctx)
}
