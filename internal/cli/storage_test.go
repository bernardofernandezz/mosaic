package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"
)

func TestStorageStatus(t *testing.T) {
	t.Parallel()
	h := newHome(t)
	data := t.TempDir()
	if err := os.WriteFile(filepath.Join(data, "session"), make([]byte, 3000), 0o600); err != nil {
		t.Fatal(err)
	}
	h.configure(t, fmt.Sprintf("[[agents]]\nname = \"example\"\nprograms = [\"example\"]\ndata_dirs = ['%s', '%s']\n",
		data, filepath.Join(data, "missing")))

	view := read[storageView](t, h, "storage", "status")
	if view.Database != nil {
		t.Errorf("the daemon is down, and this is known about its database: %+v", view.Database)
	}
	h.must(t, "daemon", "start")
	view = read[storageView](t, h, "storage", "status")
	if view.Database == nil || view.Database.SizeBytes == 0 || view.FreeBytes == nil || *view.FreeBytes == 0 {
		t.Errorf("storage: %+v", view)
	}
	var found []providerData
	for _, p := range view.ProviderData {
		if p.Agent == "example" {
			found = append(found, p)
		}
	}
	if len(found) != 2 || found[0].SizeBytes == nil || *found[0].SizeBytes != 3000 || *found[0].Files != 1 {
		t.Fatalf("provider data: %+v", found)
	}
	if found[1].SizeBytes != nil || found[1].Problem != "does not exist" {
		t.Errorf("a missing directory: %+v", found[1])
	}
}

// The data directory of an agent is often a link to another place. Links inside it are not followed.
func TestMeasureLinks(t *testing.T) {
	outside, data := t.TempDir(), t.TempDir()
	for name, bytes := range map[string]int{filepath.Join(outside, "big"): 5000, filepath.Join(data, "small"): 10} {
		if err := os.WriteFile(name, make([]byte, bytes), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	link := filepath.Join(t.TempDir(), "link")
	if err := os.Symlink(data, link); err != nil {
		t.Skipf("this user cannot create links: %v", err)
	}
	if err := os.Symlink(outside, filepath.Join(data, "elsewhere")); err != nil {
		t.Fatal(err)
	}
	if got := measureDirectory("x", link); got.SizeBytes == nil || *got.SizeBytes != 10 || *got.Files != 1 || got.Problem != "" {
		t.Errorf("measured %+v", got)
	}
}
