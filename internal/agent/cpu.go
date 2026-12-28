package agent

import (
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// cpuMeter turns the counters of two scans into the CPU time used in between.
//
// Coding agents spend most of their CPU in compilers and test runners that live shorter than a scan
// interval. Linux adds the time of a finished child to the parent that waited for it. The meter
// counts that time, minus what it had already counted while the child was running.
type cpuMeter struct {
	at     time.Time
	before map[platform.Identity]cpuRecord
}

type cpuRecord struct {
	own, reaped time.Duration
	parent      *platform.Identity
}

// advance returns the time used by each living process since the previous call. Both results are
// zero at the first call, because a total since the start of a process is not a rate. If the clock
// was set back, elapsed is not positive.
func (m *cpuMeter) advance(now time.Time, t table) (spent map[platform.Identity]time.Duration, elapsed time.Duration) {
	records := make(map[platform.Identity]cpuRecord, len(t))
	for _, p := range t {
		record := cpuRecord{own: p.CPU, reaped: p.ReapedCPU}
		if parent := t.parent(p); parent != nil {
			record.parent = &parent.Identity
		}
		records[p.Identity] = record
	}
	before, at := m.before, m.at
	m.before, m.at = records, now
	if before == nil {
		return nil, 0
	}

	// A process that is gone was collected by its nearest ancestor that still lives. That ancestor
	// now reports time that was already counted for the process itself.
	counted := map[platform.Identity]time.Duration{}
	for id, record := range before {
		if _, lives := records[id]; lives {
			continue
		}
		parent := record.parent
		for range before { // a bound, should the table ever contain a loop
			if parent == nil {
				break
			}
			if _, lives := records[*parent]; lives {
				counted[*parent] += record.own + record.reaped
				break
			}
			parent = before[*parent].parent
		}
	}

	spent = make(map[platform.Identity]time.Duration, len(records))
	for id, record := range records {
		old, known := before[id]
		if !known && at.Sub(t[id.PID].StartedAt) > 2*time.Second {
			continue // it was running before but not visible, so its total says nothing about now
		}
		// Not every parent collects its children, so the difference can be negative.
		spent[id] = record.own - old.own + max(0, record.reaped-old.reaped-counted[id])
	}
	return spent, now.Sub(at)
}
