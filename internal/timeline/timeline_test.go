package timeline

import (
	"os"
	"reflect"
	"testing"
	"time"
)

var start = time.Date(2026, 3, 4, 22, 0, 0, 0, time.Local).Unix()

func open(t *testing.T) *Store {
	t.Helper()
	s, err := Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { s.Close() })
	return s
}

func add(t *testing.T, s *Store, slots ...Slot) {
	t.Helper()
	for _, slot := range slots {
		if err := s.Add(slot); err != nil {
			t.Fatal(err)
		}
	}
}

func slot(i int, cpu uint32, apps ...Share) Slot {
	return Slot{At: start + int64(i)*Span, CPU: cpu, Memory: 4000, MemoryAll: 16000, Apps: apps}
}

func TestWhatIsWrittenComesBack(t *testing.T) {
	s := open(t)
	want := []Slot{
		{At: start, CPU: 1000, GPU: 2, Disk: 3, Memory: 4, MemoryAll: 5, Read: 6, Wrote: 7, Down: 8, Up: 1 << 31, Apps: []Share{{"a", "Ä name", 1, 2, 3, 4}}},
		// It is midnight in between, so this is another file.
		{At: start + 3*3600, Apps: []Share{{"b", "B", 1, 0, 0, 0}, {"a", "Ä name", 5, 0, 0, 0}}},
	}
	add(t, s, want...)
	var got []Slot
	if err := s.Read(start, start+4*3600, func(slot Slot) { got = append(got, slot) }); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("got %v", got)
	}
	if files, _ := os.ReadDir(s.folder); len(files) != 2 {
		t.Errorf("%d files", len(files))
	}
}

func TestAHalfWrittenEndIsCutOff(t *testing.T) {
	s := open(t)
	add(t, s, slot(0, 1, Share{ID: "a", Name: "A"}), slot(1, 2, Share{ID: "a", Name: "A"}))
	s.Close()
	path := s.path("2026-03-04")
	content, _ := os.ReadFile(path)
	for cut := range len(content) {
		if err := os.WriteFile(path, content[:cut], 0o600); err != nil {
			t.Fatal(err)
		}
		// It must go on after what is left, with the names that are left.
		add(t, s, slot(5, 9, Share{ID: "a", Name: "A"}))
		s.Close()
		var last Slot
		_ = s.Read(start, start+3600, func(slot Slot) { last = slot })
		if last.CPU != 9 || last.Apps[0].ID != "a" {
			t.Fatalf("after %d bytes: %v", cut, last)
		}
	}
}

func TestRubbishDoesNotCrash(t *testing.T) {
	for seed := range 2000 {
		content := make([]byte, seed%60)
		for i := range content {
			content[i] = byte(seed * (i + 7) * 31 >> (i % 5))
		}
		_, _ = decode(content, &names{}, func(Slot) {})
	}
}

func TestSeeKnowsGapsAndSpikes(t *testing.T) {
	s := open(t)
	busy := Share{ID: "b", Name: "Busy", CPU: 700}
	calm := Share{ID: "c", Name: "Calm", CPU: 10, Memory: 900}
	for i := range 60 {
		switch {
		case i >= 10 && i < 20:
			add(t, s, slot(i, 950, busy, calm))
		case i == 30:
			// Too short for a person to notice.
			add(t, s, slot(i, 990, busy))
		case i < 40 || i >= 50:
			add(t, s, slot(i, 50, calm))
		}
	}
	v, err := s.See(start, start+600, 30)
	if err != nil {
		t.Fatal(err)
	}
	if len(v.Points) != 26 || v.Step != 20 || v.Points[20].Known || !v.Points[19].Known || !v.Points[21].Known || v.Points[5].CPU != 95 || v.Points[15].Peak != 99 {
		t.Errorf("%+v", v)
	}
	if len(v.Spikes) != 1 || v.Spikes[0].App.ID != "b" || v.Spikes[0].From != start+100 || v.Spikes[0].To != start+200 || v.Spikes[0].Kind != "cpu" {
		t.Errorf("%+v", v.Spikes)
	}
	apps, _ := s.Moment(start+100, start+200)
	if len(apps) != 2 || apps[0].ID != "b" || apps[0].CPU != 70 || apps[1].Memory != 900<<20 {
		t.Errorf("%+v", apps)
	}
}

func TestSeeLeavesOutWhenNothingRan(t *testing.T) {
	s := open(t)
	// Ten minutes yesterday and ten minutes today are all that there is of a week.
	const day = 24 * 3600
	for i := range 60 {
		add(t, s, slot(i, 10))
	}
	for i := range 60 {
		add(t, s, slot(i+day/Span, 30))
	}
	for _, long := range []int64{2 * day, 7 * day} {
		v, err := s.See(start+2*day-long, start+2*day, 30)
		if err != nil {
			t.Fatal(err)
		}
		unknown := 0
		for i, p := range v.Points {
			if !p.Known {
				unknown++
			}
			if i > 0 && p.At <= v.Points[i-1].At {
				t.Errorf("point %d is not in order", i)
			}
		}
		if len(v.Points) != 31 || unknown != 1 || v.Points[15].Known || v.Points[0].CPU != 1 || v.Points[30].CPU != 3 || v.From != start || v.To != start+day+600 {
			t.Errorf("%+v", v)
		}
	}
	if v, _ := s.See(start+3*day, start+4*day, 30); len(v.Points) != 0 || v.Points == nil {
		t.Errorf("%+v", v.Points)
	}
}

func TestLeaks(t *testing.T) {
	s := open(t)
	const slots = watched / Span
	for i := range slots {
		add(t, s, slot(i, 1,
			Share{ID: "leaks", Memory: uint32(500 + 2000*i/slots)},
			Share{ID: "big", Memory: 3000},
			// Goes up and down again, as programs do.
			Share{ID: "works", Memory: uint32(500 + 2000*(i%400)/400)}))
	}
	leaks, err := s.Leaks(start + watched)
	if err != nil || len(leaks) != 1 || leaks[0].ID != "leaks" {
		t.Errorf("%v %v", leaks, err)
	}
	if leaks, _ := s.Leaks(start + watched/2); len(leaks) != 0 {
		t.Errorf("half of the time is not enough: %v", leaks)
	}
}

func TestForgetOnlyTakesOldDays(t *testing.T) {
	s := open(t)
	other := s.folder + "/notes.txt"
	_ = os.WriteFile(other, nil, 0o600)
	now := time.Unix(start, 0)
	for _, back := range []int{0, 1, 6, 7, 40} {
		add(t, s, Slot{At: now.AddDate(0, 0, -back).Unix()})
	}
	if err := s.Forget(7, now); err != nil {
		t.Fatal(err)
	}
	if files, _ := os.ReadDir(s.folder); len(files) != 4 {
		t.Errorf("%d files are left", len(files))
	}
	add(t, s, slot(0, 1))
	if err := s.Forget(0, now); err != nil {
		t.Fatal(err)
	}
	if files, _ := os.ReadDir(s.folder); len(files) != 1 {
		t.Errorf("%d files are left", len(files))
	}
}
