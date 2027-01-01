package timeline

import (
	"cmp"
	"slices"
)

// Point is one place of a chart. The numbers are percent, bytes and bytes a second.
type Point struct {
	At int64 `json:"at"`
	// Known is false for a break, when Watchbit did not run.
	Known  bool    `json:"known"`
	CPU    float64 `json:"cpu"`
	Peak   float64 `json:"peak"`
	Memory float64 `json:"memory"`
	GPU    float64 `json:"gpu"`
	Disk   float64 `json:"disk"`
	Down   float64 `json:"down"`
	Up     float64 `json:"up"`
	// The heats are in degrees Celsius, or 0 when they are not known.
	CPUHeat float64 `json:"cpuHeat"`
	GPUHeat float64 `json:"gpuHeat"`
	// warm counts the slots that know them.
	warm [2]float64
}

// Usage is what one app did in some time.
type Usage struct {
	ID     string  `json:"id"`
	Name   string  `json:"name"`
	CPU    float64 `json:"cpu"`
	Memory float64 `json:"memory"`
	GPU    float64 `json:"gpu"`
	Disk   float64 `json:"disk"`
}

// Spike is a time when something was at its limit, and who has caused most of it.
type Spike struct {
	From int64 `json:"from"`
	To   int64 `json:"to"`
	// Kind is cpu, disk or memory.
	Kind  string  `json:"kind"`
	Level float64 `json:"level"`
	App   Usage   `json:"app"`
}

// View is a part of the timeline.
type View struct {
	From   int64   `json:"from"`
	To     int64   `json:"to"`
	Step   int64   `json:"step"`
	Points []Point `json:"points"`
	Spikes []Spike `json:"spikes"`
}

// See puts a part of the timeline into about so many points. The time when Watchbit did not run is
// left out, so what there is always fills the chart. One point that is not known stands for each break.
func (s *Store) See(from, to int64, points int) (View, error) {
	v := View{From: from, To: to, Step: Span, Points: []Point{}}
	var slots []Slot
	var finder finder
	err := s.Read(from, to, func(slot Slot) {
		finder.add(slot)
		slot.Apps = nil
		slots = append(slots, slot)
	})
	v.Spikes = finder.end()
	if len(slots) == 0 {
		return v, err
	}
	// As many slots as it takes go into one point.
	v.Step = int64((len(slots)+points-1)/points) * Span
	// A shorter pause is only a hiccup.
	pause := max(6*Span, 2*v.Step)
	begin, last, count := slots[0].At, slots[0].At, 0.0
	v.Points = append(v.Points, Point{At: begin})
	for _, slot := range slots {
		if slot.At-last > pause {
			v.Points[len(v.Points)-1].mean(count)
			v.Points = append(v.Points, Point{At: last + Span}, Point{At: slot.At})
			begin, count = slot.At, 0
		}
		last = slot.At
		for next := begin + v.Step; slot.At >= next; next += v.Step {
			v.Points[len(v.Points)-1].mean(count)
			v.Points = append(v.Points, Point{At: next})
			begin, count = next, 0
		}
		v.Points[len(v.Points)-1].add(slot)
		count++
	}
	v.Points[len(v.Points)-1].mean(count)
	v.From, v.To = slots[0].At, last+Span
	return v, err
}

func (p *Point) add(slot Slot) {
	p.CPU += tenth(slot.CPU)
	p.Peak = max(p.Peak, tenth(slot.CPU))
	p.Memory += mega(slot.Memory)
	p.GPU += tenth(slot.GPU)
	p.Disk += tenth(slot.Disk)
	p.Down += kilo(slot.Down)
	p.Up += kilo(slot.Up)
	for i, heat := range [2]uint32{slot.CPUHeat, slot.GPUHeat} {
		if heat > 0 {
			p.warm[i]++
		}
	}
	p.CPUHeat += float64(slot.CPUHeat)
	p.GPUHeat += float64(slot.GPUHeat)
}

// mean makes an average out of a sum.
func (p *Point) mean(count float64) {
	if count == 0 {
		return
	}
	p.Known = true
	for _, value := range []*float64{&p.CPU, &p.Memory, &p.GPU, &p.Disk, &p.Down, &p.Up} {
		*value /= count
	}
	p.CPUHeat /= max(1, p.warm[0])
	p.GPUHeat /= max(1, p.warm[1])
}

// Moment tells what the apps did on average in some time, the busiest first.
func (s *Store) Moment(from, to int64) ([]Usage, error) {
	sums, count := map[string]*Usage{}, 0
	err := s.Read(from, to, func(slot Slot) {
		count++
		collect(sums, slot)
	})
	return means(sums, count), err
}

func collect(sums map[string]*Usage, slot Slot) {
	for _, app := range slot.Apps {
		sum := sums[app.ID]
		if sum == nil {
			sum = &Usage{ID: app.ID, Name: app.Name}
			sums[app.ID] = sum
		}
		sum.CPU += tenth(app.CPU)
		sum.GPU += tenth(app.GPU)
		sum.Memory += mega(app.Memory)
		sum.Disk += kilo(app.Work)
	}
}

func means(sums map[string]*Usage, count int) []Usage {
	list := make([]Usage, 0, len(sums))
	for _, sum := range sums {
		n := float64(count)
		list = append(list, Usage{sum.ID, sum.Name, sum.CPU / n, sum.Memory / n, sum.GPU / n, sum.Disk / n})
	}
	slices.SortFunc(list, func(a, b Usage) int {
		return cmp.Or(cmp.Compare(b.CPU, a.CPU), cmp.Compare(b.Memory, a.Memory), cmp.Compare(a.ID, b.ID))
	})
	return list
}

func tenth(value uint32) float64 { return float64(value) / 10 }
func mega(value uint32) float64  { return float64(value) * (1 << 20) }
func kilo(value uint32) float64  { return float64(value) * (1 << 10) }
