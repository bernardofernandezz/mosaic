package platform

import (
	"os"
	"strings"
	"testing"
)

// ARCHITECTURE.md explains what each capability means on each system.
func TestEveryCapabilityIsDocumented(t *testing.T) {
	document, err := os.ReadFile("../../ARCHITECTURE.md")
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range Capabilities() {
		if !strings.Contains(string(document), "\n| `"+c.Name+"` |") {
			t.Errorf("ARCHITECTURE.md does not list %q", c.Name)
		}
	}
}

// What the capabilities say must be what the readers do.
func TestCapabilitiesMatchReality(t *testing.T) {
	r := newReader(t)
	self := find(t, r, os.Getpid())
	m, err := r.Memory(self.Identity)
	if err != nil {
		t.Fatal(err)
	}
	details, err := r.Describe(self.Identity)
	if err != nil {
		t.Fatal(err)
	}
	host, err := r.Host()
	if err != nil {
		t.Fatal(err)
	}
	works := map[string]bool{
		"memory.resident":     m.Resident != nil,
		"memory.proportional": m.Proportional != nil,
		"memory.private":      m.Private != nil,
		"memory.commit":       m.Commit != nil,
		"memory.swap":         m.Swap != nil,
		"process.project":     details.Directory != "",
		"pressure":            host.Pressure != nil || host.MemoryLow != nil,
	}
	list := Capabilities()
	if len(list) != len(capabilityNames) {
		t.Fatalf("%d capabilities, want %d", len(list), len(capabilityNames))
	}
	for i, c := range list {
		if c.Name != capabilityNames[i] || c.Detail == "" || c.Detail == "MOSAIC has no answer for this system" {
			t.Errorf("capability %d is incomplete: %+v", i, c)
		}
		if c.InUse && c.Platform == Unsupported {
			t.Errorf("%s is in use and unsupported at the same time", c.Name)
		}
		if got, tested := works[c.Name]; tested && got != (c.Platform != Unsupported) {
			t.Errorf("%s is reported as %q, but reading it returned a value: %v", c.Name, c.Platform, got)
		}
		t.Logf("%-20s %-12s in use: %-5v %s", c.Name, c.Platform, c.InUse, c.Detail)
	}
}
