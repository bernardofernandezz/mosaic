package platform

// Support is what a system offers for one capability.
type Support string

// The three possible answers.
const (
	Supported   Support = "supported"
	Partial     Support = "partial"
	Unsupported Support = "unsupported"
)

// Capability is one operation, with what it really does on this machine. See docs/adr/0004.
type Capability struct {
	Name string `json:"name"`
	// Platform says what this machine offers. It is probed, not derived from the system's name.
	Platform Support `json:"platform"`
	// InUse says whether this version of MOSAIC uses it.
	InUse bool `json:"in_use"`
	// Detail states the exact effect, or why it is missing.
	Detail string `json:"detail"`
}

// capabilityNames is the order in which every system reports, so that no system can omit one.
var capabilityNames = []string{
	"process.discovery", "process.scripts", "process.project",
	"memory.resident", "memory.proportional", "memory.private", "memory.commit", "memory.swap", "memory.group",
	"cpu.usage", "pressure", "storage.usage",
	"limit.memory.soft", "limit.memory.hard", "limit.cpu", "limit.processes",
	"freeze", "reclaim", "terminate.group",
}

// inOrder puts the answers of one system into the common order. A missing answer is reported as
// unsupported instead of being left out.
func inOrder(answers map[string]Capability) []Capability {
	list := make([]Capability, 0, len(capabilityNames))
	for _, name := range capabilityNames {
		c, ok := answers[name]
		if !ok {
			c = Capability{Platform: Unsupported, Detail: "MOSAIC has no answer for this system"}
		}
		c.Name = name
		list = append(list, c)
	}
	return list
}

func used(detail string) Capability {
	return Capability{Platform: Supported, InUse: true, Detail: detail}
}

func available(detail string) Capability {
	return Capability{Platform: Supported, Detail: detail}
}

func unsupported(reason string) Capability {
	return Capability{Platform: Unsupported, Detail: reason}
}
