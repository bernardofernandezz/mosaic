package platform

import (
	"testing"
	"time"
)

func TestHost(t *testing.T) {
	r := newReader(t)
	first, err := r.Host()
	if err != nil {
		t.Fatal(err)
	}
	if first.MemoryTotal == 0 || first.MemoryAvailable == 0 || first.MemoryAvailable > first.MemoryTotal || first.CPUs < 1 {
		t.Errorf("implausible host: %+v", first)
	}
	if first.CPUPercent != nil {
		t.Error("the first reading has nothing to compare with, so CPU must be nil")
	}
	for deadline := time.Now().Add(10 * time.Second); ; time.Sleep(50 * time.Millisecond) {
		next, err := r.Host()
		if err != nil {
			t.Fatal(err)
		}
		if next.CPUPercent != nil {
			if *next.CPUPercent < 0 || *next.CPUPercent > 100 {
				t.Errorf("CPU = %v%%", *next.CPUPercent)
			}
			return
		}
		if time.Now().After(deadline) {
			t.Fatal("CPU was never measured")
		}
	}
}
