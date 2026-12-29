package config

import (
	"path/filepath"
	"testing"
)

func TestLocate(t *testing.T) {
	home := t.TempDir()
	t.Setenv("MOSAIC_HOME", home)
	paths, err := Locate()
	if err != nil || paths.State != home || paths.File != filepath.Join(home, "config.toml") {
		t.Errorf("paths = %+v, %v", paths, err)
	}
	t.Setenv("MOSAIC_HOME", "")
	paths, err = Locate()
	if err != nil || filepath.Base(paths.State) != "mosaic" || !filepath.IsAbs(paths.State) || !filepath.IsAbs(paths.File) {
		t.Errorf("paths = %+v, %v", paths, err)
	}
}
