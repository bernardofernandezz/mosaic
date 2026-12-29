package agent

import (
	"maps"
	"strings"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// assign gives every process at most one owner, and begins a run for each agent that is new.
func (r *Registry) assign(t table, now time.Time) (owners map[platform.Identity]string, started []string) {
	owners = make(map[platform.Identity]string, len(t))
	var ownerOf func(p *platform.Process) string
	ownerOf = func(p *platform.Process) string {
		if owner, done := owners[p.Identity]; done {
			return owner
		}
		owners[p.Identity] = "" // ends a loop, should the table contain one
		if p.PID == r.self {
			return ""
		}
		parent, owner := t.parent(p), ""
		if parent != nil {
			owner = ownerOf(parent)
		}
		if owner == "" {
			owner = r.owners[p.Identity] // an orphan still belongs to its agent
		}
		id := r.idOf(p.Identity)
		if r.agents[id] != nil {
			owner = id
		} else if name := r.matcher.match(p); name != "" && !p.Zombie {
			// A launcher starts its program directly, and both are one agent. An agent that runs
			// another one of its own kind does so through a shell.
			if owner == "" || parent == nil || r.matcher.match(parent) != name {
				r.agents[id] = r.begin(id, name, p, owner, now)
				started = append(started, id)
				owner = id
			}
		}
		owners[p.Identity] = owner
		return owner
	}
	for _, p := range t {
		ownerOf(p)
	}
	maps.DeleteFunc(owners, func(_ platform.Identity, owner string) bool { return owner == "" })
	return owners, started
}

// claimGroups finds agents with a cgroup of their own and gives them every process in it. That
// catches orphans from before MOSAIC was started. The result maps agent IDs to cgroups.
func (r *Registry) claimGroups(t table, owners map[platform.Identity]string) map[string]string {
	groups := map[string]string{}
	for id, a := range r.agents {
		root := t[a.Process.PID]
		if !t.alive(a.Process) || !r.ownsGroup(t, root) {
			continue
		}
		groups[id] = root.Group
		for _, p := range t {
			if owners[p.Identity] == "" && p.PID != r.self && within(p.Group, root.Group) {
				owners[p.Identity] = id
			}
		}
	}
	return groups
}

// ownsGroup reports whether a cgroup was made for this process: nothing in it is older, its parent
// is outside, and no other agent is inside.
func (r *Registry) ownsGroup(t table, root *platform.Process) bool {
	if root.Group == "" || root.Group == "/" {
		return false
	}
	if parent := t.parent(root); parent != nil && within(parent.Group, root.Group) {
		return false
	}
	for _, p := range t {
		if p.PID == root.PID || !within(p.Group, root.Group) {
			continue
		}
		if p.Start < root.Start || r.agents[r.idOf(p.Identity)] != nil {
			return false
		}
	}
	return true
}

func within(group, outer string) bool {
	return group == outer || strings.HasPrefix(group, outer+"/")
}

// table is a process table by PID.
type table map[int]*platform.Process

func newTable(processes []platform.Process) table {
	t := make(table, len(processes))
	for i := range processes {
		t[processes[i].PID] = &processes[i]
	}
	return t
}

// alive reports whether exactly this process runs, not a later one with the same PID.
func (t table) alive(id platform.Identity) bool {
	p := t[id.PID]
	return p != nil && p.Start == id.Start && !p.Zombie
}

// parent returns the real parent, or nil. The reported PID can belong to a later process, because
// Windows never updates it after the parent has died.
func (t table) parent(p *platform.Process) *platform.Process {
	parent := t[p.Parent]
	if parent == nil || parent.PID == p.PID || parent.Start > p.Start {
		return nil
	}
	return parent
}
