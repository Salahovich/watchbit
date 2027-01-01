package usage

import (
	"errors"
	"testing"
	"time"

	"golang.org/x/sys/windows"
)

// It asks the real Windows, because the places in the tables can only be checked there.
func TestWindowsAnswers(t *testing.T) {
	today := Midnight(time.Now())
	from := today.AddDate(0, 0, -2)
	list, err := hours(from, today)
	// Windows Server, which GitHub uses for its checks, does not count this.
	if errors.Is(err, ErrOffline) || errors.Is(err, windows.Errno(windows.E_NOTIMPL)) {
		t.Skip(err)
	}
	if err != nil {
		t.Fatal(err)
	}
	apps, err := Apps(from, today)
	if err != nil {
		t.Fatal(err)
	}
	var byHour, byApp uint64
	for _, one := range list {
		byHour += one.Down
	}
	for _, one := range apps {
		byApp += one.Down
	}
	// Networks from before may have a little that Windows gives to no app.
	if len(list) < 47 || byApp > byHour || float64(byApp) < 0.98*float64(byHour) {
		t.Errorf("%d hours with %d, apps with %d", len(list), byHour, byApp)
	}
}

func TestHistoryOnlyAsksForWhatIsNew(t *testing.T) {
	now := at("2026-06-10 15:30")
	var asked []string
	h := History{now: func() time.Time { return now }}
	h.ask = func(from, to time.Time) (list []Amount, err error) {
		asked = append(asked, from.Format("01-02 15")+" to "+to.Format("01-02 15"))
		for ; from.Before(to); from = from.Add(time.Hour) {
			list = append(list, Amount{At: from, Down: 2, Up: 1})
		}
		return list, nil
	}
	days := func() []Amount {
		t.Helper()
		list, err := h.Days(at("2026-06-09 00:00"), at("2026-06-11 00:00"))
		if err != nil {
			t.Fatal(err)
		}
		return list
	}
	if list := days(); len(list) != 2 || list[0].Down != 48 || list[1].Down != 32 || list[1].Up != 16 {
		t.Errorf("%v", list)
	}
	days()
	now = now.Add(time.Hour)
	if list := days(); list[0].Down != 48 || list[1].Down != 34 {
		t.Errorf("%v", list)
	}
	if want := []string{"05-01 00 to 06-10 16", "06-10 14 to 06-10 17"}; len(asked) != 2 || asked[0] != want[0] || asked[1] != want[1] {
		t.Errorf("%q", asked)
	}
	if _, err := h.Days(at("2026-01-01 00:00"), now); !errors.Is(err, errTooFar) {
		t.Error(err)
	}
	// Windows can fail, and then what was known is still there.
	works := h.ask
	h.ask = func(time.Time, time.Time) ([]Amount, error) { return nil, ErrOffline }
	now = now.Add(time.Hour)
	if _, err := h.Days(at("2026-06-09 00:00"), now); !errors.Is(err, ErrOffline) {
		t.Error(err)
	}
	h.ask = works
	if list := days(); list[0].Down != 48 || list[1].Down != 36 {
		t.Errorf("%v", list)
	}
}
