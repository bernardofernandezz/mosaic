package cli

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"github.com/spf13/cobra"

	"github.com/bernardofernandezz/mosaic/internal/api"
	"github.com/bernardofernandezz/mosaic/internal/config"
	"github.com/bernardofernandezz/mosaic/internal/ipc"
	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// storageView is what "storage status --json" prints.
type storageView struct {
	// Database is nil if the daemon is not running, because only the daemon opens it.
	Database *api.Storage `json:"database"`
	// FreeBytes is the free space on the disk of the database.
	FreeBytes    *uint64        `json:"free_bytes"`
	ProviderData []providerData `json:"provider_data"`
}

// providerData is a directory that belongs to an agent. MOSAIC measures it and nothing else.
type providerData struct {
	Agent string `json:"agent"`
	Path  string `json:"path"`
	// SizeBytes and Files are nil if the directory could not be measured.
	SizeBytes *int64 `json:"size_bytes"`
	Files     *int   `json:"files"`
	// Problem says why the numbers are missing or too low. Empty if they are complete.
	Problem string `json:"problem"`
}

func (a *app) storageStatus() *cobra.Command {
	return &cobra.Command{
		Use:   "status",
		Short: "Show what MOSAIC and the agents keep on disk",
		Args:  exactly(),
		RunE: func(cmd *cobra.Command, _ []string) error {
			paths, settings, err := loadSettings()
			if err != nil {
				return err
			}
			view := storageView{ProviderData: []providerData{}}
			database, err := fromDaemon(cmd.Context(), (*api.Client).Storage)
			switch {
			case err == nil:
				view.Database = &database
			case errors.Is(err, ipc.ErrNotRunning):
				fmt.Fprintln(a.err, "mosaic: the daemon is not running, so its database is not shown")
			default:
				return err
			}
			if free, err := platform.FreeSpace(paths.State); err == nil {
				view.FreeBytes = &free
			}
			for _, integration := range settings.Integrations {
				for _, dir := range integration.DataDirs {
					view.ProviderData = append(view.ProviderData, measureDirectory(integration.Name, config.ExpandHome(dir)))
				}
			}
			if a.json {
				return a.printJSON(view)
			}
			return a.printStorage(view)
		},
	}
}

func (a *app) printStorage(view storageView) error {
	if d := view.Database; d != nil {
		oldest := "nothing recorded yet"
		if d.OldestSampleAt != nil {
			oldest = formatTime(*d.OldestSampleAt)
		}
		err := printFields(a.out, [][2]string{
			{"database", formatPath(d.Path)},
			{"size", fmt.Sprintf("%s, limited to %s", formatSize(d.SizeBytes), formatSize(d.LimitBytes))},
			{"content", fmt.Sprintf("%s, %s, %s", plural(d.Runs, "run", "runs"), plural(d.Samples, "sample", "samples"), plural(d.Events, "event", "events"))},
			{"oldest", fmt.Sprintf("%s, removed after %s", oldest, plural(d.RetentionDays, "day", "days"))},
			{"disk", formatOptional(view.FreeBytes, formatSize) + " free"},
		})
		if err != nil {
			return err
		}
		fmt.Fprintln(a.out)
	}
	t := &table{header: []string{"AGENT", ">DATA", ">FILES", "DIRECTORY"}}
	for _, p := range view.ProviderData {
		bytes, files, where := notMeasured, notMeasured, formatPath(p.Path)
		if p.SizeBytes != nil {
			bytes, files = formatSize(*p.SizeBytes), strconv.Itoa(*p.Files)
		}
		if p.Problem != "" {
			where += " (" + p.Problem + ")"
		}
		t.add(sanitize(p.Agent), bytes, files, where)
	}
	return t.print(a.out)
}

// measureDirectory adds up the files below a directory. Links inside it are not followed, so nothing
// outside is counted and nothing is counted twice.
func measureDirectory(name, dir string) providerData {
	data := providerData{Agent: name, Path: dir}
	root, err := filepath.EvalSymlinks(dir) // the directory itself is often a link
	if errors.Is(err, os.ErrNotExist) {
		data.Problem = "does not exist"
		return data
	} else if err != nil {
		data.Problem = "cannot be read"
		return data
	}
	var bytes int64
	var files, unreadable int
	_ = filepath.WalkDir(root, func(_ string, entry os.DirEntry, err error) error {
		if err != nil {
			unreadable++
			return nil // the rest is still worth counting
		}
		if !entry.Type().IsRegular() {
			return nil
		}
		if info, err := entry.Info(); err == nil { // an error means that the file was just deleted
			bytes += info.Size()
			files++
		}
		return nil
	})
	data.SizeBytes, data.Files = &bytes, &files
	if unreadable > 0 {
		data.Problem = plural(unreadable, "directory", "directories") + " could not be read"
	}
	return data
}
