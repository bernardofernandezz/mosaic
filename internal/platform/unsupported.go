//go:build !linux && !windows

package platform

// The build stops here on purpose. A system without its own files has no honest answers to give.
var _ = MOSAIC_supports_only_linux_and_windows
