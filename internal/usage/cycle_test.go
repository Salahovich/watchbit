package usage

import (
	"testing"
	"time"
)

func at(text string) time.Time {
	t, err := time.ParseInLocation("2006-01-02 15:04", text, time.Local)
	if err != nil {
		panic(err)
	}
	return t
}

func TestCycle(t *testing.T) {
	for _, one := range []struct {
		now      string
		day      int
		from, to string
	}{
		{"2026-03-15 10:00", 1, "2026-03-01 00:00", "2026-04-01 00:00"},
		{"2026-03-15 10:00", 20, "2026-02-20 00:00", "2026-03-20 00:00"},
		{"2026-01-05 10:00", 20, "2025-12-20 00:00", "2026-01-20 00:00"},
		{"2026-03-01 10:00", 31, "2026-02-28 00:00", "2026-03-31 00:00"},
		{"2026-12-31 10:00", 31, "2026-12-31 00:00", "2027-01-31 00:00"},
	} {
		from, to := Cycle(at(one.now), one.day)
		if !from.Equal(at(one.from)) || !to.Equal(at(one.to)) {
			t.Errorf("%s with day %d: %v to %v", one.now, one.day, from, to)
		}
	}
}

func TestForesee(t *testing.T) {
	now := at("2026-06-11 00:00")
	from, to := Cycle(now, 1)
	var days []Amount
	for day := at("2026-05-20 00:00"); day.Before(now); day = day.AddDate(0, 0, 1) {
		days = append(days, Amount{At: day, Down: 9, Up: 1})
	}
	f := Foresee(days, from, to, now, 200)
	if f.Used != 100 || f.End < 299 || f.End > 301 || f.Empty.Format("2006-01-02") != "2026-06-21" && f.Empty.Format("2006-01-02") != "2026-06-20" {
		t.Errorf("%+v", f)
	}
	if f := Foresee(days, from, to, now, 1000); !f.Empty.IsZero() {
		t.Errorf("%+v", f)
	}
	if f := Foresee(days, from, to, now, 0); !f.Empty.IsZero() {
		t.Errorf("%+v", f)
	}
}
