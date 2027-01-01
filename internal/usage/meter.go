package usage

import "time"

// Meter finds out what each app has used since the last time. Windows only knows whole minutes, but
// it adds to the minute that is not over yet every second.
type Meter struct {
	minute, at time.Time
	before     map[string]App
	// ask is Apps, except in tests.
	ask func(from, to time.Time) ([]App, error)
	now func() time.Time
}

// Read returns nothing the first time, when there is nothing to compare with.
func (m *Meter) Read() (since []App, passed time.Duration, err error) {
	if m.ask == nil {
		m.ask, m.now = Apps, time.Now
	}
	now := m.now()
	minute, sums, first := now.Truncate(time.Minute), map[string]App{}, m.at.IsZero()
	// The end of the minute before still counts.
	if !first && minute.After(m.minute) {
		list, err := m.ask(m.minute, minute)
		if err != nil {
			return nil, 0, err
		}
		m.add(sums, list)
		m.before = nil
	}
	list, err := m.ask(minute, minute.Add(time.Minute))
	if err != nil {
		// What is counted already must not count again.
		*m = Meter{ask: m.ask, now: m.now}
		return nil, 0, err
	}
	m.add(sums, list)
	passed = now.Sub(m.at)
	m.minute, m.at = minute, now
	m.before = make(map[string]App, len(list))
	for _, one := range list {
		m.before[one.Name] = one
	}
	if first {
		return nil, 0, nil
	}
	for _, one := range sums {
		since = append(since, one)
	}
	return since, passed, nil
}

func (m *Meter) add(sums map[string]App, list []App) {
	more := func(now, before uint64) uint64 {
		if now < before {
			return 0
		}
		return now - before
	}
	for _, one := range list {
		old, sum := m.before[one.Name], sums[one.Name]
		sums[one.Name] = App{one.Name, sum.Down + more(one.Down, old.Down), sum.Up + more(one.Up, old.Up)}
	}
}
