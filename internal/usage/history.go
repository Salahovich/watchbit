package usage

import (
	"errors"
	"sync"
	"time"
)

const (
	// Reach is how many days back Windows can be asked.
	Reach = 59
	// usual is how far back the first question goes. The page never needs more than that.
	usual = 40
	// settled is how long after an hour its numbers can still change.
	settled = 2 * time.Hour
	// fresh is how long an answer is good for. Windows itself is a minute behind.
	fresh = 20 * time.Second
)

var errTooFar = errors.New("Windows does not know any more what was used so long ago")

// History remembers all hours that are over, so that Windows is only asked for the last ones.
type History struct {
	mu    sync.Mutex
	hours []Amount
	asked time.Time
	// ask is hours, except in tests.
	ask func(from, to time.Time) ([]Amount, error)
	now func() time.Time
}

// Midnight is the beginning of a day.
func Midnight(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), t.Day(), 0, 0, 0, 0, t.Location())
}

// refresh makes sure that all hours from some time up to now are there.
func (h *History) refresh(from time.Time) error {
	if h.ask == nil {
		h.ask, h.now = hours, time.Now
	}
	now := h.now()
	if from.Before(Midnight(now).AddDate(0, 0, -Reach)) {
		return errTooFar
	}
	if len(h.hours) > 0 && !from.Before(h.hours[0].At) && now.Sub(h.asked) < fresh {
		return nil
	}
	begin, kept := from, 0
	if first := Midnight(now).AddDate(0, 0, -usual); first.Before(begin) {
		begin = first
	}
	if len(h.hours) > 0 && !begin.Before(h.hours[0].At) {
		for kept < len(h.hours) && now.Sub(h.hours[kept].At.Add(time.Hour)) > settled {
			kept++
		}
		begin = h.hours[0].At.Add(time.Duration(kept) * time.Hour)
	}
	list, err := h.ask(begin, now.Truncate(time.Hour).Add(time.Hour))
	if err != nil {
		return err
	}
	h.hours, h.asked = append(h.hours[:kept:kept], list...), now
	return nil
}

// Hours returns the hours from one time to before another, also those that are still to come.
func (h *History) Hours(from, to time.Time) ([]Amount, error) {
	h.mu.Lock()
	defer h.mu.Unlock()
	if err := h.refresh(from); err != nil {
		return nil, err
	}
	var list []Amount
	for at := from; at.Before(to); at = at.Add(time.Hour) {
		one := Amount{At: at}
		if i := int(at.Sub(h.hours[0].At) / time.Hour); i < len(h.hours) {
			one = h.hours[i]
		}
		list = append(list, one)
	}
	return list, nil
}

// Days adds the hours up. A day has 23 or 25 of them when the clocks change.
func (h *History) Days(from, to time.Time) ([]Amount, error) {
	hours, err := h.Hours(from, to)
	if err != nil {
		return nil, err
	}
	var list []Amount
	for _, one := range hours {
		day := Midnight(one.At)
		if n := len(list); n == 0 || !list[n-1].At.Equal(day) {
			list = append(list, Amount{At: day})
		}
		list[len(list)-1].Down += one.Down
		list[len(list)-1].Up += one.Up
	}
	return list, nil
}
