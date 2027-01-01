package usage

import (
	"testing"
	"time"
)

func TestMeterCountsOverTheEndOfAMinute(t *testing.T) {
	start := time.Date(2027, 1, 1, 10, 0, 50, 0, time.UTC)
	now := start
	// What the app has received, by minute.
	received := map[int]uint64{0: 500}
	m := Meter{now: func() time.Time { return now }, ask: func(from, to time.Time) ([]App, error) {
		one := App{Name: "a"}
		for at := from; at.Before(to); at = at.Add(time.Minute) {
			one.Down += received[at.Minute()]
		}
		return []App{one}, nil
	}}
	if list, _, err := m.Read(); err != nil || list != nil {
		t.Fatal(list, err)
	}
	step := func(seconds int, want uint64) {
		t.Helper()
		now = start.Add(time.Duration(seconds) * time.Second)
		list, _, err := m.Read()
		if err != nil || len(list) != 1 || list[0].Down != want {
			t.Errorf("after %d s: %v %v, want %d", seconds, list, err, want)
		}
	}
	received[0] = 700
	step(3, 200)
	received[0], received[1] = 750, 30
	step(13, 80)
	received[1] = 31
	step(16, 1)
	// Windows corrects itself downwards at times.
	received[1] = 5
	step(20, 0)
	// A computer that slept.
	received[1], received[4] = 10, 7
	step(200, 12)
}
