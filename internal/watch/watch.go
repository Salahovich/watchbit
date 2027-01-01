// Package watch looks at the computer all the time, and knows what every app does. It has no window.
package watch

import (
	"context"
	"errors"
	"log"
	"os"
	"sync"
	"time"

	"github.com/Salahovich/watchbit/internal/act"
	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/timeline"
)

const (
	// quick is the pace while somebody looks, and calm the one when nobody does.
	quick = time.Second
	calm  = 5 * time.Second
	// trail is how many points the charts begin with.
	trail = 90
)

// Watcher looks.
type Watcher struct {
	probe *probe.Probe
	names *apps.Names
	times *timeline.Store
	tell  func(Live)
	self  uint32
	// pace wakes the loop when the window opens or closes.
	pace chan struct{}

	mu      sync.Mutex
	open    bool
	last    probe.Sample
	live    Live
	list    []process
	points  []Point
	slot    filling
	windows map[uint32][]uintptr
	paths   map[string]string
	icons   map[string]string
	// flows are what the apps send and receive, which somebody else has to find out.
	flows map[string]Flow
	// outside is what else somebody finds out, and heat is that of the processor.
	outside Outside
	heat    float64
	// calm are the apps in efficiency mode, and calmed the processes that are in it already.
	calm   map[string]bool
	calmed map[act.Target]bool
}

// New calls tell after every look while the window is open.
func New(times *timeline.Store, quiet []string, tell func(Live)) *Watcher {
	w := &Watcher{
		probe: probe.New(), names: apps.NewNames(), times: times, tell: tell, self: uint32(os.Getpid()),
		pace: make(chan struct{}, 1), paths: map[string]string{}, icons: map[string]string{},
		calm: map[string]bool{}, calmed: map[act.Target]bool{},
	}
	for _, id := range quiet {
		w.calm[id] = true
	}
	return w
}

// Run looks until the end.
func (w *Watcher) Run(ctx context.Context) {
	defer w.probe.Close()
	clock := time.NewTimer(0)
	defer clock.Stop()
	for {
		select {
		case <-ctx.Done():
			w.write()
			return
		case <-w.pace:
		case <-clock.C:
		}
		began := time.Now()
		if live, ok := w.look(); ok {
			w.tell(live)
		}
		w.mu.Lock()
		wait := calm
		if w.open {
			wait = quick
		}
		w.mu.Unlock()
		clock.Reset(max(wait/4, wait-time.Since(began)))
	}
}

// Open tells whether somebody looks at the window.
func (w *Watcher) Open(open bool) {
	w.mu.Lock()
	changed := w.open != open
	w.open = open
	w.mu.Unlock()
	if changed {
		w.soon()
	}
}

// look returns what is new, and whether the window wants to know.
func (w *Watcher) look() (Live, bool) {
	sample, err := w.probe.Read()
	if err != nil {
		log.Println("cannot look at the processes:", err)
		return Live{}, false
	}
	found := apps.Windows()

	w.mu.Lock()
	defer w.mu.Unlock()
	before := w.last
	passed := sample.At.Sub(before.At)
	// Two looks right after each other would only show noise.
	if !before.At.IsZero() && passed < quick/5 {
		return w.live, w.open
	}
	w.last, w.windows = sample, found
	if before.At.IsZero() || passed > slow {
		return Live{}, false
	}
	w.live, w.list = compare(sample, before)
	w.live.Apps = w.gather(w.list)
	w.live.Outside, w.live.Heats.CPU = w.outside, w.heat
	w.soothe()
	if w.points = append(w.points, w.live.Now); len(w.points) > trail {
		w.points = append(w.points[:0:0], w.points[len(w.points)-trail:]...)
	}
	w.keep(sample.At.Unix(), passed.Seconds())
	return w.live, w.open
}

// keep writes a slot down when the next one begins.
func (w *Watcher) keep(now int64, seconds float64) {
	at := now - now%timeline.Span
	if w.slot.weight > 0 && at != w.slot.at {
		w.save()
	}
	w.slot.at = at
	w.slot.add(w.live, seconds)
}

func (w *Watcher) save() {
	if w.slot.weight > 0 {
		if err := w.times.Add(w.slot.slot()); err != nil {
			log.Println("cannot write the timeline:", err)
		}
	}
	w.slot = filling{}
}

func (w *Watcher) write() {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.save()
}

// soothe puts new processes of an app into efficiency mode, too.
func (w *Watcher) soothe() {
	if len(w.calm) == 0 && len(w.calmed) == 0 {
		return
	}
	alive := map[act.Target]bool{}
	for _, p := range w.list {
		if target := targetOf(p); w.calm[p.app] {
			// One that refuses is not asked again.
			if !w.calmed[target] {
				_ = act.Calm(target, true)
			}
			alive[target] = true
		}
	}
	w.calmed = alive
}

func targetOf(p process) act.Target { return act.Target{PID: p.PID, Born: p.Born, Name: p.Name} }

var errNotThere = errors.New("It has already ended.")
