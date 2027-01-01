package watch

import (
	"time"

	"github.com/Salahovich/watchbit/internal/apps"
)

// Flow is what an app receives and sends, in bytes a second.
type Flow struct{ Down, Up float64 }

// Flows takes what each app has received and sent in the last seconds. Windows counts a part of it
// late, but the network card counts all, so the apps share what the card says.
func (w *Watcher) Flows(byApp map[string]Flow, lately time.Duration) {
	w.mu.Lock()
	defer w.mu.Unlock()
	w.flows = map[string]Flow{}
	var all, card Flow
	count := 0.0
	for _, flow := range byApp {
		all.Down += flow.Down
		all.Up += flow.Up
	}
	for i := len(w.points) - 1; i >= 0 && w.live.Now.At-w.points[i].At <= lately.Milliseconds(); i-- {
		card.Down += w.points[i].Down
		card.Up += w.points[i].Up
		count++
	}
	down, up := missing(card.Down/max(1, count), all.Down), missing(card.Up/max(1, count), all.Up)
	owners := w.owners()
	for id, flow := range byApp {
		if owner := owners[id]; owner != "" {
			id = owner
		}
		sum := w.flows[id]
		w.flows[id] = Flow{sum.Down + flow.Down*down, sum.Up + flow.Up*up}
	}
}

// missing is by how much the apps have to grow to be as much as the card.
func missing(card, all float64) float64 {
	const atMost = 1.5
	if all <= 0 {
		return 1
	}
	return min(atMost, max(1, card/all))
}

// owners finds the app that a helper works for, when there is only one. Windows names the helper.
func (w *Watcher) owners() map[string]string {
	owners := map[string]string{}
	for _, p := range w.list {
		id := apps.ID(p.Path)
		if before, seen := owners[id]; seen && before != p.app {
			owners[id] = ""
			continue
		}
		owners[id] = p.app
	}
	return owners
}
