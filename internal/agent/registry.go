package agent

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	"github.com/bernardofernandezz/mosaic/internal/platform"
)

// Agent is one run of a coding agent: its first process and everything that process started.
type Agent struct {
	ID          string `json:"id"`
	Integration string `json:"integration"`
	Level       Level  `json:"level"`
	Phase       Phase  `json:"phase"`
	// Outcome is nil while the agent runs.
	Outcome *Outcome `json:"outcome"`
	// Process is the first process of the run.
	Process platform.Identity `json:"process"`
	// ParentID is the agent that started this one, if there is one.
	ParentID   *string `json:"parent_id"`
	Executable *string `json:"executable"`
	// Project is the working directory at the time of discovery. Nil where the system does not tell.
	Project    *string    `json:"project"`
	StartedAt  time.Time  `json:"started_at"`
	LastSeenAt time.Time  `json:"last_seen_at"`
	ExitedAt   *time.Time `json:"exited_at"`
	// Usage is the latest measurement. Nil for a recorded run that is not being measured.
	Usage *Usage `json:"usage"`
}

// Usage is what an agent used at one moment, nested agents excluded.
type Usage struct {
	MeasuredAt time.Time       `json:"measured_at"`
	Memory     platform.Memory `json:"memory"`
	// CPUPercent is the average since the previous measurement. 100 is one full CPU. Nil if there
	// is no previous measurement.
	CPUPercent *float64 `json:"cpu_percent"`
	// CPUSeconds is the total for the run, as far as the system still knew it at discovery.
	CPUSeconds float64 `json:"cpu_seconds"`
	Processes  int     `json:"processes"`
	// Zombies are processes that ended and were never collected by their parent.
	Zombies int `json:"zombies"`
	// Unmeasured counts processes whose memory could not be read. Above zero, totals are too low.
	Unmeasured int `json:"unmeasured_processes"`
}

// Member is one process of an agent.
type Member struct {
	platform.Identity
	Parent     int             `json:"parent_pid"`
	Name       string          `json:"name"`
	StartedAt  time.Time       `json:"started_at"`
	Zombie     bool            `json:"zombie"`
	Memory     platform.Memory `json:"memory"`
	CPUSeconds float64         `json:"cpu_seconds"`
}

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

// Interesting reports whether a program name could belong to an agent. The platform reads slow
// details only for those.
func (r *Registry) Interesting(name string) bool {
	return r.matcher[name] != "" || IsInterpreter(name)
}

// Update compares a new process table with what is known.
func (r *Registry) Update(now time.Time, processes []platform.Process) Changes {
	t := newTable(processes)
	var started, exited, cleared []string

	owners := r.assign(t, now, &started)
	groups := r.claimGroups(t, owners)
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

// assign gives every process at most one owner and starts new agents.
func (r *Registry) assign(t table, now time.Time, started *[]string) map[platform.Identity]string {
	owners := make(map[platform.Identity]string, len(t))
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
				*started = append(*started, id)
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
	return owners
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
