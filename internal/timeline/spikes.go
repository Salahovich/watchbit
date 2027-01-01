package timeline

import (
	"cmp"
	"slices"
)

const (
	// Below these, a computer still answers quickly.
	highCPU    = 80
	highDisk   = 90
	highMemory = 92
	// shortest is how long something has to last before a person notices.
	shortest = 3 * Span
	// pause is how long it may be better in between and still be the same spike.
	pause = 3 * Span
	// mostSpikes are shown, the worst ones.
	mostSpikes = 30
)

// finder goes through the slots in order and finds the spikes.
type finder struct {
	open  [3]*run
	found []Spike
}

type run struct {
	from, to int64
	level    float64
	slots    int
	apps     map[string]*Usage
}

// squeezed is where Windows keeps memory of others, so it is never the one to blame.
const squeezed = "memcompression"

var kinds = [3]string{"cpu", "disk", "memory"}

func (f *finder) add(slot Slot) {
	full := 0.0
	if slot.MemoryAll > 0 {
		full = 100 * float64(slot.Memory) / float64(slot.MemoryAll)
	}
	levels := [3]float64{tenth(slot.CPU), tenth(slot.Disk), full}
	for i, limit := range [3]float64{highCPU, highDisk, highMemory} {
		r := f.open[i]
		if r != nil && slot.At-r.to > pause {
			f.close(i)
			r = nil
		}
		if levels[i] < limit {
			continue
		}
		if r == nil {
			r = &run{from: slot.At, apps: map[string]*Usage{}}
			f.open[i] = r
		}
		r.to = slot.At + Span
		r.level += levels[i]
		r.slots++
		collect(r.apps, slot)
	}
}

func (f *finder) close(i int) {
	r := f.open[i]
	f.open[i] = nil
	if r == nil || int64(r.slots)*Span < shortest {
		return
	}
	apps := slices.DeleteFunc(means(r.apps, r.slots), func(u Usage) bool { return u.ID == squeezed })
	if len(apps) == 0 {
		return
	}
	by := [3]func(Usage) float64{
		func(u Usage) float64 { return u.CPU }, func(u Usage) float64 { return u.Disk }, func(u Usage) float64 { return u.Memory },
	}[i]
	f.found = append(f.found, Spike{
		From: r.from, To: r.to, Kind: kinds[i], Level: r.level / float64(r.slots),
		App: slices.MaxFunc(apps, func(a, b Usage) int { return cmp.Compare(by(a), by(b)) }),
	})
}

// end returns the spikes, the newest first.
func (f *finder) end() []Spike {
	for i := range f.open {
		f.close(i)
	}
	list := f.found
	if len(list) > mostSpikes {
		slices.SortStableFunc(list, func(a, b Spike) int { return cmp.Compare(b.To-b.From, a.To-a.From) })
		list = list[:mostSpikes]
	}
	slices.SortStableFunc(list, func(a, b Spike) int { return cmp.Compare(b.From, a.From) })
	return append([]Spike{}, list...)
}

// Leak is an app whose memory only grows.
type Leak struct {
	ID, Name     string
	Before, Now  float64
	Since, Until int64
}

const (
	// watched is how long memory has to grow. Shorter than that, it is just work.
	watched = 3 * 3600
	parts   = 4
	// Less than this does not hurt anybody.
	leakSize = 600 << 20
	leakRate = 1.6
)

// Leaks looks at the last hours. An app has to be there all the time, and use more in each part of them.
func (s *Store) Leaks(now int64) ([]Leak, error) {
	from := now - watched
	type series struct {
		name  string
		sum   [parts]float64
		count [parts]int
	}
	apps, slots := map[string]*series{}, [parts]int{}
	err := s.Read(from, now, func(slot Slot) {
		part := int((slot.At - from) * parts / watched)
		slots[part]++
		for _, app := range slot.Apps {
			one := apps[app.ID]
			if one == nil {
				one = &series{name: app.Name}
				apps[app.ID] = one
			}
			one.sum[part] += mega(app.Memory)
			one.count[part]++
		}
	})
	if err != nil {
		return nil, err
	}
	var leaks []Leak
next:
	for id, one := range apps {
		var mean [parts]float64
		for i := range parts {
			// Half of the time is enough, because only the biggest apps are written down.
			if slots[i] < watched/parts/Span/2 || one.count[i]*2 < slots[i] {
				continue next
			}
			mean[i] = one.sum[i] / float64(one.count[i])
			if i > 0 && mean[i] < mean[i-1]*1.05 {
				continue next
			}
		}
		if last := mean[parts-1]; last-mean[0] >= leakSize && last >= mean[0]*leakRate {
			leaks = append(leaks, Leak{id, one.name, mean[0], last, from, now})
		}
	}
	slices.SortFunc(leaks, func(a, b Leak) int { return cmp.Compare(b.Now-b.Before, a.Now-a.Before) })
	return leaks, nil
}
