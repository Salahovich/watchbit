package watch

import (
	"cmp"
	"os"
	"slices"
	"strings"
	"time"

	"github.com/Salahovich/watchbit/internal/act"
	"github.com/Salahovich/watchbit/internal/apps"
)

// Now returns the last look, and the points before it.
func (w *Watcher) Now() (Live, []Point) {
	w.mu.Lock()
	defer w.mu.Unlock()
	live := w.live
	// The interface expects lists, also before the first look.
	live.Apps = append([]App{}, live.Apps...)
	live.Disks = append([]Disk{}, live.Disks...)
	return live, append([]Point{}, w.points...)
}

// Process is one process of an app.
type Process struct {
	PID    uint32  `json:"pid"`
	Name   string  `json:"name"`
	CPU    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
	GPU    float64 `json:"gpu"`
	// GPUMemory is on the graphics card.
	GPUMemory float64 `json:"gpuMemory"`
	Read      float64 `json:"read"`
	Wrote     float64 `json:"wrote"`
	Since     int64   `json:"since"`
}

// Details is what one wants to know about an app before doing something with it.
type Details struct {
	Path  string `json:"path"`
	Maker string `json:"maker"`
	// Known is a sentence about what it is, or empty.
	Known     string    `json:"known"`
	Windows   int       `json:"windows"`
	Processes []Process `json:"processes"`
}

// Details of an app, with the biggest process first.
func (w *Watcher) Details(id string) Details {
	w.mu.Lock()
	defer w.mu.Unlock()
	about := w.names.Of(id, w.paths[id])
	d := Details{Path: w.paths[id], Maker: about.Maker, Known: about.Known, Processes: []Process{}}
	for _, p := range w.list {
		if p.app != id {
			continue
		}
		d.Windows += len(w.windows[p.PID])
		d.Processes = append(d.Processes, Process{
			PID: p.PID, Name: p.Name, CPU: p.cpu, Memory: p.memory, GPU: p.gpu, GPUMemory: p.gpuMemory, Read: p.read, Wrote: p.wrote, Since: born(p.Born),
		})
	}
	slices.SortFunc(d.Processes, func(a, b Process) int {
		return cmp.Or(cmp.Compare(b.Memory, a.Memory), cmp.Compare(a.PID, b.PID))
	})
	return d
}

// born turns a time of Windows into milliseconds since 1970.
func born(at int64) int64 {
	const between = 11644473600000
	return at/int64(time.Millisecond/100) - between
}

// Targets are the processes of an app, those that have started others first. With a number, it is
// only that one.
func (w *Watcher) Targets(id string, only uint32) []act.Target {
	w.mu.Lock()
	defer w.mu.Unlock()
	var list []process
	for _, p := range w.list {
		if p.app == id && (only == 0 || p.PID == only) {
			list = append(list, p)
		}
	}
	slices.SortFunc(list, func(a, b process) int { return cmp.Compare(a.Born, b.Born) })
	targets := make([]act.Target, len(list))
	for i, p := range list {
		targets[i] = targetOf(p)
	}
	return targets
}

// farewell is how long Windows still lists a process that has ended.
const farewell = 150 * time.Millisecond

// End ends all of an app at once.
func (w *Watcher) End(id string) error {
	return w.EndProcess(id, 0)
}

// soon takes the next look right away, because something has changed.
func (w *Watcher) soon() {
	select {
	case w.pace <- struct{}{}:
	default:
	}
}

// EndProcess ends one process that belongs to an app.
func (w *Watcher) EndProcess(id string, pid uint32) error {
	targets := w.Targets(id, pid)
	if len(targets) == 0 {
		return errNotThere
	}
	defer w.Changed()
	return act.End(targets)
}

// Changed takes a look as soon as Windows does not list what has just ended.
func (w *Watcher) Changed() { time.AfterFunc(farewell, w.soon) }

// Ask closes the windows of an app, as a person would.
func (w *Watcher) Ask(id string) error {
	targets := w.Targets(id, 0)
	w.mu.Lock()
	var list []uintptr
	for _, target := range targets {
		list = append(list, w.windows[target.PID]...)
	}
	w.mu.Unlock()
	return act.Ask(list)
}

// Calm puts an app into efficiency mode, or takes it out. It returns all apps that are in it.
func (w *Watcher) Calm(id string, on bool) ([]string, error) {
	targets := w.Targets(id, 0)
	// Some parts of an app may refuse. The others still make it calmer.
	if good, refused := act.CalmAll(targets, on); on && good == 0 {
		return nil, cmp.Or(refused, errNotThere)
	}
	return w.Calmed(id, on, targets), nil
}

// Calmed remembers that an app is in efficiency mode, or not any more.
func (w *Watcher) Calmed(id string, on bool, targets []act.Target) []string {
	w.mu.Lock()
	defer w.mu.Unlock()
	if on {
		w.calm[id] = true
		for _, target := range targets {
			w.calmed[target] = true
		}
	} else {
		delete(w.calm, id)
	}
	for i := range w.live.Apps {
		if w.live.Apps[i].ID == id {
			w.live.Apps[i].Calm = on
		}
	}
	return w.quiet()
}

func (w *Watcher) quiet() []string {
	list := make([]string, 0, len(w.calm))
	for id := range w.calm {
		list = append(list, id)
	}
	slices.Sort(list)
	return list
}

// Path is the program of an app, or empty.
func (w *Watcher) Path(id string) string {
	w.mu.Lock()
	defer w.mu.Unlock()
	return w.paths[id]
}

// Remember tells where the program of an app is that does not run now.
func (w *Watcher) Remember(id, path string) {
	w.mu.Lock()
	defer w.mu.Unlock()
	if w.paths[id] == "" {
		w.paths[id] = path
	}
}

// Name is how an app is called.
func (w *Watcher) Name(id string) string { return w.names.Of(id, w.Path(id)).Name }

// About is what is known about an app without looking at its processes.
func (w *Watcher) About(id string) apps.About { return w.names.Of(id, w.Path(id)) }

// Own is the app that Watchbit itself is, so that it can say what it costs.
func (w *Watcher) Own() string {
	path, err := os.Executable()
	if err != nil {
		return ""
	}
	return apps.ID(path)
}

// Installed finds the app of a package from the Store, once it has run.
func (w *Watcher) Installed(pack string) (id string, ok bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	for id := range w.paths {
		if strings.Contains(id, `\windowsapps\`+pack+`\`) {
			return id, true
		}
	}
	return "", false
}

// Icon is the picture of an app, or empty.
func (w *Watcher) Icon(id string) string {
	path := w.Path(id)
	w.mu.Lock()
	icon, seen := w.icons[id]
	w.mu.Unlock()
	if seen || path == "" {
		return icon
	}
	icon = apps.Icon(path)
	w.mu.Lock()
	defer w.mu.Unlock()
	w.icons[id] = icon
	return icon
}
