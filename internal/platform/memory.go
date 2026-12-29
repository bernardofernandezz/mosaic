package platform

// Memory holds one value per way of counting. A nil field was not measured, which is not zero.
// Values of different fields must never be added together. See docs/adr/0005.
type Memory struct {
	Resident     *uint64 `json:"resident_bytes"`
	Proportional *uint64 `json:"proportional_bytes"`
	Private      *uint64 `json:"private_bytes"`
	Commit       *uint64 `json:"commit_bytes"`
	Swap         *uint64 `json:"swap_bytes"`
	Cgroup       *uint64 `json:"cgroup_bytes"`
}

// Add sums each field separately. Cgroup is left alone, because it already covers a whole group.
func (m *Memory) Add(other Memory) {
	add := func(total **uint64, value *uint64) {
		if value == nil {
			return
		}
		if *total == nil {
			*total = new(uint64)
		}
		**total += *value
	}
	add(&m.Resident, other.Resident)
	add(&m.Proportional, other.Proportional)
	add(&m.Private, other.Private)
	add(&m.Commit, other.Commit)
	add(&m.Swap, other.Swap)
}

// Primary returns the best measure for "how much would ending this return", and its name. It is the
// one that tables show.
func (m Memory) Primary() (measure string, bytes *uint64) {
	switch {
	case m.Proportional != nil:
		return "proportional", m.Proportional
	case m.Private != nil:
		return "private", m.Private
	default:
		return "resident", m.Resident
	}
}
