package platform

import "testing"

func TestGroupMemoryStaysInsideTheCgroupTree(t *testing.T) {
	r := newReader(t)
	for _, group := range []string{"", "/", "/..", "/../../etc", "/a/../../../etc"} {
		if v := r.GroupMemory(group); v != nil {
			t.Errorf("group %q returned %d", group, *v)
		}
	}
}
