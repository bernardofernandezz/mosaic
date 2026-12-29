package platform

import "testing"

func TestKernelKind(t *testing.T) {
	for release, want := range map[string]string{
		"6.18.58.1-microsoft-standard-WSL2": "wsl2",
		"5.10.16.3-microsoft-standard":      "wsl2",
		"4.4.0-19041-Microsoft":             "wsl1",
		"6.14.0-29-generic":                 "native",
	} {
		if got := kernelKind(release); got != want {
			t.Errorf("%s: %s, want %s", release, got, want)
		}
	}
}
