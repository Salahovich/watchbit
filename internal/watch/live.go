package watch

import (
	"cmp"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/watchbit/internal/act"
	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/probe"
)

// Point is the whole computer at one moment. Rates are bytes a second, the others are percent or bytes.
type Point struct {
	At     int64   `json:"at"`
	CPU    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
	GPU    float64 `json:"gpu"`
	Disk   float64 `json:"disk"`
	Read   float64 `json:"read"`
	Wrote  float64 `json:"wrote"`
	Down   float64 `json:"down"`
	Up     float64 `json:"up"`
}

// Disk is one physical disk.
type Disk struct {
	Name    string  `json:"name"`
	Letters string  `json:"letters"`
	Busy    float64 `json:"busy"`
	Read    float64 `json:"read"`
	Wrote   float64 `json:"wrote"`
}

// Heats are in degrees Celsius, or 0 when they are not known.
type Heats struct {
	CPU  float64 `json:"cpu"`
	GPU  float64 `json:"gpu"`
	Disk float64 `json:"disk"`
}

// App is everything that belongs to one app right now.
type App struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	// Kind is app with a window, background without one, or windows for a part of the system.
	Kind      string  `json:"kind"`
	Processes int     `json:"processes"`
	CPU       float64 `json:"cpu"`
	Memory    float64 `json:"memory"`
	GPU       float64 `json:"gpu"`
	GPUMemory float64 `json:"gpuMemory"`
	// Disk is Read and Wrote together, and Network is Down and Up.
	Disk    float64 `json:"disk"`
	Read    float64 `json:"read"`
	Wrote   float64 `json:"wrote"`
	Network float64 `json:"network"`
	Down    float64 `json:"down"`
	Up      float64 `json:"up"`
	Calm    bool    `json:"calm"`
	// Stays is true when Watchbit does not end it.
	Stays bool `json:"stays"`
}

// Live is what the window shows, once a second.
type Live struct {
	Now       Point   `json:"now"`
	MemoryAll float64 `json:"memoryAll"`
	GPUMemory float64 `json:"gpuMemory"`
	// Link is how many bytes a second the network card can receive.
	Link      float64 `json:"link"`
	Disks     []Disk  `json:"disks"`
	Apps      []App   `json:"apps"`
	Processes int     `json:"processes"`
	Heats     Heats   `json:"heats"`
	// Free is the room that is left on the drive with Windows, and System its letter.
	Free   float64 `json:"free"`
	System string  `json:"system"`
	Outside
}

// process is one process, with what it did since the last look.
type process struct {
	probe.Process
	app                    string
	cpu, gpu, memory       float64
	gpuMemory, read, wrote float64
}

// most is how much more a processor can do than at its usual speed. More is a mistake in measuring.
const most = 3

// slow is a pause after which the computer has slept, so what happened in it says nothing.
const slow = 60 * time.Second

// rate returns how much a counter has gone up in a second. A new disk or card may start again at 0.
func rate(now, before uint64, seconds float64) float64 {
	if now < before || seconds <= 0 {
		return 0
	}
	return float64(now-before) / seconds
}

func share(part, whole float64) float64 {
	if whole <= 0 {
		return 0
	}
	return min(100, max(0, 100*part/whole))
}

// compare works out what happened between two looks.
func compare(now, before probe.Sample) (Live, []process) {
	seconds := now.At.Sub(before.At).Seconds()
	whole := float64(now.Whole - before.Whole)
	live := Live{
		MemoryAll: float64(now.MemoryAll), GPUMemory: float64(now.Graphics.Memory),
		Link: float64(now.Link), Disks: []Disk{}, Processes: len(now.Processes),
		Heats: Heats{GPU: now.Graphics.Heat, Disk: now.DiskHeat}, Free: float64(now.Free), System: now.System,
		Now: Point{
			At: now.At.UnixMilli(), CPU: share(float64(now.Busy-before.Busy), whole),
			Memory: float64(now.Memory), GPU: now.Graphics.Busy,
			Down: rate(now.Down, before.Down, seconds), Up: rate(now.Up, before.Up, seconds),
		},
	}
	for _, disk := range now.Disks {
		for _, old := range before.Disks {
			if old.Number != disk.Number || old.Name != disk.Name {
				continue
			}
			one := Disk{
				Name: disk.Name, Letters: disk.Letters,
				Busy: 100 - share(float64(disk.Idle-old.Idle), float64(disk.Asked-old.Asked)),
				Read: rate(disk.Read, old.Read, seconds), Wrote: rate(disk.Wrote, old.Wrote, seconds),
			}
			if disk.Asked == old.Asked {
				one.Busy = 0
			}
			live.Disks = append(live.Disks, one)
			live.Now.Read += one.Read
			live.Now.Wrote += one.Wrote
			live.Now.Disk = max(live.Now.Disk, one.Busy)
		}
	}

	type identity struct {
		pid  uint32
		born int64
	}
	old := make(map[identity]*probe.Process, len(before.Processes))
	for i := range before.Processes {
		one := &before.Processes[i]
		old[identity{one.PID, one.Born}] = one
	}
	owners := apps.Group(now.Processes)
	list, sum := make([]process, 0, len(now.Processes)), 0.0
	for _, one := range now.Processes {
		p := process{Process: one, app: owners[one.PID], memory: float64(one.Memory), gpu: now.Graphics.Processes[one.PID], gpuMemory: float64(now.Graphics.Memories[one.PID])}
		// What a new one did before the first look is not known, and at most a moment.
		if last := old[identity{one.PID, one.Born}]; last != nil {
			p.cpu = share(float64(one.Busy-last.Busy), whole)
			p.read, p.wrote = rate(one.Read, last.Read, seconds), rate(one.Wrote, last.Wrote, seconds)
			sum += p.cpu
		}
		list = append(list, p)
	}
	// The work of all is known better than that of each, so they share it.
	if spent := max(live.Now.CPU, sum); now.Work > 0 && spent > 0 {
		faster := min(most, now.Work/spent)
		for i := range list {
			list[i].cpu = min(100, list[i].cpu*faster)
		}
		live.Now.CPU = min(100, now.Work)
	}
	return live, list
}

// gather adds the processes up to apps.
func (w *Watcher) gather(list []process) []App {
	byID := map[string]*App{}
	paths := map[string]string{}
	order := make([]string, 0, 128)
	for i := range list {
		p := &list[i]
		one := byID[p.app]
		if one == nil {
			one = &App{ID: p.app, Kind: "background", Calm: w.calm[p.app]}
			if apps.IsWindows(p.app) {
				one.Kind = "windows"
			}
			byID[p.app] = one
			order = append(order, p.app)
		}
		if apps.ID(p.Path) == p.app {
			paths[p.app] = p.Path
		}
		one.Processes++
		one.CPU = min(100, one.CPU+p.cpu)
		one.GPU = min(100, one.GPU+p.gpu)
		one.Memory += p.memory
		one.GPUMemory += p.gpuMemory
		one.Read += p.read
		one.Wrote += p.wrote
		one.Disk = one.Read + one.Wrote
		one.Stays = one.Stays || act.Guarded(p.Name) || p.PID == w.self
		if len(w.windows[p.PID]) > 0 && (one.Kind == "background" || !act.Guarded(p.Name) && one.Kind == "windows") {
			one.Kind = "app"
		}
	}
	all := make([]App, 0, len(order))
	for _, id := range order {
		one := byID[id]
		flow := w.flows[id]
		one.Down, one.Up, one.Network = flow.Down, flow.Up, flow.Down+flow.Up
		if paths[id] != "" {
			w.paths[id] = paths[id]
		}
		one.Name = w.names.Of(id, paths[id]).Name
		all = append(all, *one)
	}
	slices.SortFunc(all, func(a, b App) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return all
}
