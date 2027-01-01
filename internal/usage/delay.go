package usage

import (
	"slices"
	"time"
)

// Delay keeps the last answers of a computer. A single slow one says nothing.
type Delay struct{ last []time.Duration }

// NoAnswer is what Usual returns when a computer does not answer at all.
const NoAnswer = -1

// lost stands for a question without an answer.
const lost = time.Duration(-1)

// Add takes one more answer, and whether there was one.
func (d *Delay) Add(took time.Duration, ok bool) {
	const most = 5
	if !ok {
		took = lost
	}
	d.last = append(d.last, took)
	d.last = d.last[max(0, len(d.last)-most):]
}

// Usual is the middle one of the answers in milliseconds, 0 before the first question, or NoAnswer
// when the last three questions had none.
func (d *Delay) Usual() float64 {
	const enough = 3
	if len(d.last) == 0 {
		return 0
	}
	good := slices.DeleteFunc(slices.Clone(d.last), func(one time.Duration) bool { return one == lost })
	recent := d.last[max(0, len(d.last)-enough):]
	if len(good) == 0 || len(recent) == enough && !slices.ContainsFunc(recent, func(one time.Duration) bool { return one != lost }) {
		return NoAnswer
	}
	slices.Sort(good)
	return float64(good[len(good)/2].Microseconds()) / 1000
}
