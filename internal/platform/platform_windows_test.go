package platform

import (
	"os"
	"path/filepath"
	"testing"
)

// Desktop apps and command line tools can have the same name. The file header tells them apart.
func TestIsGUI(t *testing.T) {
	root := os.Getenv("SystemRoot")
	for file, want := range map[string]bool{
		`explorer.exe`:      true,
		`System32\cmd.exe`:  false,
		`System32\none.exe`: false,
	} {
		if got := isGUI(filepath.Join(root, file)); got != want {
			t.Errorf("%s: GUI = %v, want %v", file, got, want)
		}
	}
}
