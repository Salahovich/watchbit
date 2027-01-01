package watch

import (
	"cmp"
	"math"
	"slices"

	"github.com/Salahovich/watchbit/internal/timeline"
)

// leaders is how many apps are written down for each kind of use. The others did not matter.
const leaders = 5

// filling collects what happened in the slot of the timeline that is not over yet.
type filling struct {
	at     int64
	weight float64
	sum    Point
	all    float64
	// warm are the sums of the heats, and how long each one was known.
	warm [3][2]float64
	game string
	fps  [2]float64
	apps map[string]*App
}

// add counts a look for as many seconds as it stands for.
func (f *filling) add(live Live, seconds float64) {
	if f.apps == nil {
		f.apps = map[string]*App{}
	}
	f.weight += seconds
	f.all = live.MemoryAll
	n := live.Now
	for _, pair := range [][2]*float64{
		{&f.sum.CPU, &n.CPU}, {&f.sum.Memory, &n.Memory}, {&f.sum.GPU, &n.GPU}, {&f.sum.Disk, &n.Disk},
		{&f.sum.Read, &n.Read}, {&f.sum.Wrote, &n.Wrote}, {&f.sum.Down, &n.Down}, {&f.sum.Up, &n.Up},
	} {
		*pair[0] += *pair[1] * seconds
	}
	for i, heat := range [3]float64{live.Heats.CPU, live.Heats.GPU, live.Heats.Disk} {
		if heat > 0 {
			f.warm[i][0] += heat * seconds
			f.warm[i][1] += seconds
		}
	}
	if live.Game != "" && live.FPS > 0 {
		if f.game != live.Game {
			f.game, f.fps = live.Game, [2]float64{}
		}
		f.fps[0] += live.FPS * seconds
		f.fps[1] += seconds
	}
	for _, app := range live.Apps {
		one := f.apps[app.ID]
		if one == nil {
			one = &App{ID: app.ID, Name: app.Name}
			f.apps[app.ID] = one
		}
		one.CPU += app.CPU * seconds
		one.Memory += app.Memory * seconds
		one.GPU += app.GPU * seconds
		one.Disk += app.Disk * seconds
	}
}

func (f *filling) slot() timeline.Slot {
	tenths := func(v float64) uint32 { return uint32(math.Round(v / f.weight * 10)) }
	kilos := func(v float64) uint32 { return uint32(min(math.MaxUint32, math.Round(v/f.weight/1024))) }
	megas := func(v float64) uint32 { return uint32(math.Round(v / f.weight / (1 << 20))) }
	slot := timeline.Slot{
		At: f.at, CPU: tenths(f.sum.CPU), GPU: tenths(f.sum.GPU), Disk: tenths(f.sum.Disk),
		Memory: megas(f.sum.Memory), MemoryAll: uint32(f.all / (1 << 20)),
		Read: kilos(f.sum.Read), Wrote: kilos(f.sum.Wrote), Down: kilos(f.sum.Down), Up: kilos(f.sum.Up),
	}
	known := func(sum [2]float64) uint32 { return uint32(math.Round(sum[0] / max(1, sum[1]))) }
	slot.CPUHeat, slot.GPUHeat, slot.DiskHeat = known(f.warm[0]), known(f.warm[1]), known(f.warm[2])
	list := make([]*App, 0, len(f.apps))
	for _, app := range f.apps {
		list = append(list, app)
	}
	chosen := map[string]bool{}
	for _, by := range []func(*App) float64{
		func(a *App) float64 { return a.CPU }, func(a *App) float64 { return a.Memory },
		func(a *App) float64 { return a.GPU }, func(a *App) float64 { return a.Disk },
	} {
		slices.SortFunc(list, func(a, b *App) int { return cmp.Or(cmp.Compare(by(b), by(a)), cmp.Compare(a.ID, b.ID)) })
		for _, app := range list[:min(leaders, len(list))] {
			if by(app) <= 0 || chosen[app.ID] {
				continue
			}
			chosen[app.ID] = true
			slot.Apps = append(slot.Apps, timeline.Share{
				ID: app.ID, Name: app.Name, CPU: tenths(app.CPU), GPU: tenths(app.GPU), Memory: megas(app.Memory), Work: kilos(app.Disk),
			})
		}
	}
	for i, app := range slot.Apps {
		if app.ID == f.game {
			slot.Game, slot.FPS = uint32(i+1), known(f.fps)
		}
	}
	return slot
}
