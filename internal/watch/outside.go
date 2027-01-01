package watch

import "github.com/Salahovich/watchbit/internal/timeline"

// Outside is what the watcher cannot see by itself, because it costs more or needs a permission.
type Outside struct {
	// Game is the app that plays now, and FPS how many pictures a second it shows. Both may be empty.
	// The interface only shows the average of a whole game, which comes from the timeline.
	Game string  `json:"game"`
	FPS  float64 `json:"-"`
	// Ping is how long the internet takes to answer, and Router the next computer on the way, in
	// milliseconds. It is 0 when nobody has asked, and below 0 without an answer.
	Ping   float64 `json:"ping"`
	Router float64 `json:"router"`
}

// Tell changes what came from outside. It is there from the next look on.
func (w *Watcher) Tell(change func(*Outside)) {
	w.mu.Lock()
	defer w.mu.Unlock()
	change(&w.outside)
}

// Warm takes the heat of the processor, or 0 when it is not known any more.
func (w *Watcher) Warm(degrees float64) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.heat = degrees
}

// Playing finds the app that keeps the graphics card busy, and its processes. What skip is true for
// does not count.
func (w *Watcher) Playing(skip func(id string) bool) (id string, processes map[uint32]bool) {
	w.mu.Lock()
	defer w.mu.Unlock()
	most := float64(timeline.Playing)
	for _, app := range w.live.Apps {
		if app.GPU >= most && !skip(app.ID) {
			id, most = app.ID, app.GPU
		}
	}
	processes = map[uint32]bool{}
	for _, p := range w.list {
		if id != "" && p.app == id {
			processes[p.PID] = true
		}
	}
	return id, processes
}
