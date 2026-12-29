package platform

import (
	"os"
	"slices"
	"strconv"
	"testing"
)

func TestMemoryFollowsAllocation(t *testing.T) {
	r := newReader(t)
	const mib = 64
	small := find(t, r, startChild(t, "hold", "1").Process.Pid)
	large := find(t, r, startChild(t, "hold", strconv.Itoa(mib+1)).Process.Pid)
	a, err := r.Memory(small.Identity)
	if err != nil {
		t.Fatal(err)
	}
	b, err := r.Memory(large.Identity)
	if err != nil {
		t.Fatal(err)
	}
	for name, pair := range map[string][2]*uint64{
		"resident":     {a.Resident, b.Resident},
		"proportional": {a.Proportional, b.Proportional},
		"private":      {a.Private, b.Private},
		"commit":       {a.Commit, b.Commit},
	} {
		if pair[0] == nil {
			t.Logf("%s: not measured on this system", name)
			continue
		}
		// Both children run the same program, so the difference is the block. Allow 10 MiB for the runtime.
		most := int64(mib + 10)
		if raceEnabled {
			most += 3 * mib // the race detector keeps shadow memory for every byte
		}
		if diff := int64(*pair[1]-*pair[0]) >> 20; diff < mib-10 || diff > most {
			t.Errorf("%s grew by %d MiB for a block of %d MiB", name, diff, mib)
		}
	}
	if a.Resident == nil {
		t.Error("resident memory must be measured on every system")
	}
	if measure, bytes := b.Primary(); bytes == nil || *bytes == 0 {
		t.Errorf("the primary measure %q is empty", measure)
	}
}

func BenchmarkMemory(b *testing.B) {
	r, err := NewReader()
	if err != nil {
		b.Fatal(err)
	}
	list, err := r.Processes(func(string) bool { return false })
	if err != nil {
		b.Fatal(err)
	}
	self := list[slices.IndexFunc(list, func(p Process) bool { return p.PID == os.Getpid() })]
	for b.Loop() {
		if _, err := r.Memory(self.Identity); err != nil {
			b.Fatal(err)
		}
	}
}

// raceEnabled is set by race_test.go.
var raceEnabled bool
