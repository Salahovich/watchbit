package usage

import "time"

// Cycle returns the days of the plan that now is in, from the first one to before the next one.
func Cycle(now time.Time, day int) (from, to time.Time) {
	from = renewal(now.Year(), now.Month(), day, now.Location())
	if from.After(now) {
		from = renewal(now.Year(), now.Month()-1, day, now.Location())
	}
	return from, renewal(from.Year(), from.Month()+1, day, now.Location())
}

// renewal is the last day of a month that does not have so many.
func renewal(year int, month time.Month, day int, where *time.Location) time.Time {
	last := time.Date(year, month+1, 0, 0, 0, 0, 0, where)
	return time.Date(last.Year(), last.Month(), min(day, last.Day()), 0, 0, 0, 0, where)
}

// Forecast is how the plan goes on when the person goes on like this.
type Forecast struct {
	Used uint64
	// End is what will be used when the plan starts again.
	End uint64
	// Empty is when nothing is left, or the zero time when it is enough.
	Empty time.Time
}

// Foresee uses the days of the plan so far, and those before it when the plan is young.
func Foresee(days []Amount, from, to, now time.Time, limit uint64) Forecast {
	var f Forecast
	var recent uint64
	const week = 7
	begin := now.AddDate(0, 0, -week)
	// That day is only a part of the week, so the next one is the first.
	first := time.Date(begin.Year(), begin.Month(), begin.Day()+1, 0, 0, 0, 0, now.Location())
	for _, day := range days {
		both := day.Down + day.Up
		if !day.At.Before(from) && day.At.Before(to) {
			f.Used += both
		}
		if !day.At.Before(first) {
			recent += both
		}
	}
	speed := float64(recent) / now.Sub(first).Hours()
	f.End = f.Used + uint64(speed*max(0, to.Sub(now).Hours()))
	switch {
	case limit == 0:
	case f.Used >= limit:
		f.Empty = now
	case f.End > limit:
		f.Empty = now.Add(time.Duration(float64(limit-f.Used) / speed * float64(time.Hour)))
	}
	return f
}
