package timeline

import (
	"cmp"
	"slices"
)

// Game is a time when one app kept the graphics card busy.
type Game struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	From int64  `json:"from"`
	To   int64  `json:"to"`
	// GPU is the average of the whole card in percent, and Peak the highest.
	GPU  float64 `json:"gpu"`
	Peak float64 `json:"peak"`
	// Memory is the most that the app has used.
	Memory float64 `json:"memory"`
	// The hottest moments, and the average pictures a second. What is not known is 0.
	GPUHeat float64 `json:"gpuHeat"`
	CPUHeat float64 `json:"cpuHeat"`
	FPS     float64 `json:"fps"`
}

const (
	// Playing keeps a graphics card at least this busy.
	Playing = 25
	// rest is how long it may be quiet in between, such as in a menu.
	rest        = 5 * 60
	shortestRun = 5 * 60
	mostGames   = 12
)

type playing struct {
	game          Game
	slots, framed int
}

// Games finds them, the newest first. What skip is true for is not a game.
func (s *Store) Games(from, to int64, skip func(id string) bool) ([]Game, error) {
	open := map[string]*playing{}
	found := []Game{}
	end := func(id string) {
		p := open[id]
		delete(open, id)
		if p == nil || int64(p.slots)*Span < shortestRun {
			return
		}
		p.game.GPU /= float64(p.slots)
		if p.framed > 0 {
			p.game.FPS /= float64(p.framed)
		}
		found = append(found, p.game)
	}
	err := s.Read(from, to, func(slot Slot) {
		for id, p := range open {
			if slot.At-p.game.To > rest {
				end(id)
			}
		}
		i := leader(slot, skip)
		if i < 0 {
			return
		}
		app := slot.Apps[i]
		p := open[app.ID]
		if p == nil {
			p = &playing{game: Game{ID: app.ID, Name: app.Name, From: slot.At}}
			open[app.ID] = p
		}
		p.slots++
		g := &p.game
		g.To = slot.At + Span
		g.GPU += tenth(slot.GPU)
		g.Peak = max(g.Peak, tenth(slot.GPU))
		g.Memory = max(g.Memory, mega(app.Memory))
		g.GPUHeat = max(g.GPUHeat, float64(slot.GPUHeat))
		g.CPUHeat = max(g.CPUHeat, float64(slot.CPUHeat))
		if slot.FPS > 0 && int(slot.Game) == i+1 {
			g.FPS += float64(slot.FPS)
			p.framed++
		}
	})
	for id := range open {
		end(id)
	}
	slices.SortFunc(found, func(a, b Game) int { return cmp.Or(cmp.Compare(b.To, a.To), cmp.Compare(a.ID, b.ID)) })
	return found[:min(len(found), mostGames)], err
}

// leader is the place of the app that plays, or -1.
func leader(slot Slot, skip func(id string) bool) int {
	best := -1
	for i, app := range slot.Apps {
		if tenth(app.GPU) >= Playing && !skip(app.ID) && (best < 0 || app.GPU > slot.Apps[best].GPU) {
			best = i
		}
	}
	return best
}

// Heats are the averages of some time in degrees, or 0 when they are not known for most of it.
func (s *Store) Heats(from, to int64) (cpu, gpu, disk float64, err error) {
	sums, counts, all := [3]float64{}, [3]int{}, int(to-from)/Span
	err = s.Read(from, to, func(slot Slot) {
		for i, heat := range [3]uint32{slot.CPUHeat, slot.GPUHeat, slot.DiskHeat} {
			if heat > 0 {
				sums[i] += float64(heat)
				counts[i]++
			}
		}
	})
	for i := range sums {
		if sums[i] /= float64(max(1, counts[i])); counts[i]*3 < all*2 {
			sums[i] = 0
		}
	}
	return sums[0], sums[1], sums[2], err
}
