package agent

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Probe reads facts about single processes. *platform.Reader is the real one.
type Probe interface {
	BootID() string
	Memory(platform.Identity) (platform.Memory, error)
	Describe(platform.Identity) (platform.Details, error)
	GroupMemory(group string) *uint64
}

// Changes is what happened between two scans.
type Changes struct {
	Started []Agent
	Exited  []Agent
	// Cleared are agents that exited earlier and whose last leftover process is gone now.
	Cleared []Agent
}

// Registry knows the agents that run and the processes they left behind. One goroutine owns it.
type Registry struct {
	probe   Probe
	matcher matcher
	self    int
	agents  map[string]*tracked
	// owners remembers to which agent a process belonged, for when its parent has died.
	owners map[platform.Identity]string
	cpu    cpuMeter
}

type tracked struct {
	Agent
	members []Member
	cpu     time.Duration
	fresh   bool
}

// NewRegistry prepares an empty registry. The process with the PID self is MOSAIC, and it is never
// part of an agent, even if an agent started it.
func NewRegistry(integrations []Integration, probe Probe, self int) *Registry {
	return &Registry{
		probe:   probe,
		matcher: newMatcher(integrations),
		self:    self,
		agents:  map[string]*tracked{},
	}
}

// Candidate reports whether a program name could belong to an agent. The platform reads slow
// details only for those.
func (r *Registry) Candidate(name string) bool {
	return r.matcher[name] != "" || IsInterpreter(name)
}

// Update compares a new process table with what is known.
func (r *Registry) Update(now time.Time, processes []platform.Process) Changes {
	t := newTable(processes)
	owners, started := r.assign(t, now)
	groups := r.claimGroups(t, owners)
	var exited, cleared []string
	for id, a := range r.agents {
		if a.Phase != PhaseRunning {
			continue
		}
		if t.alive(a.Process) {
			a.LastSeenAt = now
		} else if a.Exit(now) == nil {
			exited = append(exited, id)
		}
	}
	r.measure(now, t, owners, groups)

	for id, a := range r.agents {
		if a.Phase == PhaseExited && len(a.members) == 0 && !slices.Contains(exited, id) {
			cleared = append(cleared, id)
		}
	}
	result := Changes{Started: r.copies(started), Exited: r.copies(exited), Cleared: r.copies(cleared)}
	maps.DeleteFunc(r.agents, func(_ string, a *tracked) bool {
		return a.Phase == PhaseExited && len(a.members) == 0
	})
	r.owners = owners
	return result
}

func (r *Registry) begin(id, integration string, p *platform.Process, parent string, now time.Time) *tracked {
	details, _ := r.probe.Describe(p.Identity) // what cannot be read stays nil
	a := &tracked{fresh: true, Agent: Agent{
		ID:          id,
		Integration: integration,
		Level:       LevelObservable,
		Process:     p.Identity,
		ParentID:    optional(parent),
		Executable:  optional(details.Executable),
		Project:     optional(details.Directory),
		StartedAt:   p.StartedAt,
		LastSeenAt:  now,
	}}
	_ = a.enter(PhaseRunning) // always allowed for a new agent
	return a
}

// idOf names a run. It stays the same when the daemon restarts.
func (r *Registry) idOf(p platform.Identity) string {
	sum := sha256.Sum256(fmt.Appendf(nil, "%s/%d/%d", r.probe.BootID(), p.PID, p.Start))
	return hex.EncodeToString(sum[:6])
}

// measure reads memory and CPU for every process that belongs to an agent.
func (r *Registry) measure(now time.Time, t table, owners map[platform.Identity]string, groups map[string]string) {
	spent, elapsed := r.cpu.advance(now, t)
	used := map[string]time.Duration{}
	usage := map[string]*Usage{}
	for id, a := range r.agents {
		a.members = nil
		usage[id] = &Usage{MeasuredAt: now}
	}
	for _, p := range t {
		id := owners[p.Identity]
		a := r.agents[id]
		if a == nil {
			continue
		}
		// First, because the process can be gone when its memory is read. Its time still counts.
		used[id] += spent[p.Identity]
		if a.fresh {
			a.cpu += p.CPU + p.ReapedCPU
		}
		member := Member{
			Identity: p.Identity, Parent: p.Parent, Name: p.Name,
			StartedAt: p.StartedAt, Zombie: p.Zombie, CPUSeconds: p.CPU.Seconds(),
		}
		u := usage[id]
		if p.Zombie {
			u.Zombies++
		} else {
			memory, err := r.probe.Memory(p.Identity)
			if errors.Is(err, platform.ErrGone) {
				continue // it ended after the table was read
			}
			if err != nil {
				u.Unmeasured++
			}
			u.Processes++
			u.Memory.Add(memory)
			member.Memory = memory
		}
		a.members = append(a.members, member)
	}
	for id, a := range r.agents {
		u := usage[id]
		if !a.fresh {
			a.cpu += used[id]
		}
		a.fresh = false
		u.CPUSeconds = a.cpu.Seconds()
		if elapsed > 0 {
			u.CPUPercent = new(100 * used[id].Seconds() / elapsed.Seconds())
		}
		if group := groups[id]; group != "" {
			u.Memory.Cgroup = r.probe.GroupMemory(group)
		}
		slices.SortFunc(a.members, func(x, y Member) int {
			return cmp.Or(cmp.Compare(x.Start, y.Start), cmp.Compare(x.PID, y.PID))
		})
		if len(a.members) > 0 || a.Phase == PhaseRunning {
			a.Usage = u
		}
	}
}

// Agents returns running agents and agents with leftover processes, oldest first.
func (r *Registry) Agents() []Agent {
	return r.copies(slices.Collect(maps.Keys(r.agents)))
}

// Members returns the processes of one agent, oldest first.
func (r *Registry) Members(id string) []Member {
	if a := r.agents[id]; a != nil {
		return slices.Clone(a.members)
	}
	return nil
}

func (r *Registry) copies(ids []string) []Agent {
	list := make([]Agent, 0, len(ids))
	for _, id := range ids {
		list = append(list, r.agents[id].Agent)
	}
	slices.SortFunc(list, func(x, y Agent) int {
		return cmp.Or(x.StartedAt.Compare(y.StartedAt), cmp.Compare(x.ID, y.ID))
	})
	return list
}

func optional(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
