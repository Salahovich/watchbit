package timeline

import (
	"os"
	"reflect"
	"testing"
)

func played(i int, gpu, fps uint32) Slot {
	s := slot(i, 100, Share{ID: "desk", Name: "Desk", CPU: 1}, Share{ID: "game", Name: "Game", GPU: gpu, Memory: 2000 + uint32(i)})
	s.GPU, s.GPUHeat, s.CPUHeat, s.FPS = gpu+20, 60+uint32(i%10), 70, fps
	if fps > 0 {
		s.Game = 2
	}
	return s
}

func nothing(string) bool { return false }

func TestAGameIsFoundWithItsNumbers(t *testing.T) {
	s := open(t)
	for i := range 60 {
		// A menu in the middle is a part of it.
		if i < 25 || i >= 40 {
			add(t, s, played(i, 800, 100))
		}
	}
	// This one was much too short.
	for i := 200; i < 210; i++ {
		add(t, s, played(i, 900, 50))
	}
	games, err := s.Games(start, start+86400, nothing)
	if err != nil || len(games) != 1 {
		t.Fatalf("%d games, %v", len(games), err)
	}
	want := Game{ID: "game", Name: "Game", From: start, To: start + 60*Span, GPU: 82, Peak: 82, Memory: 2059 << 20, GPUHeat: 69, CPUHeat: 70, FPS: 100}
	if games[0] != want {
		t.Errorf("got  %+v\nwant %+v", games[0], want)
	}
	if games, _ := s.Games(start, start+86400, func(id string) bool { return id == "game" }); len(games) != 0 {
		t.Errorf("one that should be skipped is there: %v", games)
	}
}

// An older Watchbit has written files without the last numbers.
func TestOldFilesAreStillGood(t *testing.T) {
	s := open(t)
	old := slot(0, 7, Share{ID: "a", Name: "A", CPU: 7})
	var known names
	content := encode(old, &known)
	// The last record ends with these five zeros, and its length is in one byte before it.
	head := len(content) - int(content[lastRecord(content)]) - 1
	content = content[:len(content)-len(old.later())]
	content[head] -= byte(len(old.later()))
	if err := os.WriteFile(s.path("2026-03-04"), content, 0o600); err != nil {
		t.Fatal(err)
	}
	next := slot(1, 8)
	next.GPUHeat, next.DiskHeat = 53, 40
	add(t, s, next)
	var got []Slot
	if err := s.Read(start, start+100, func(slot Slot) { got = append(got, slot) }); err != nil {
		t.Fatal(err)
	}
	next.Apps = []Share{}
	if !reflect.DeepEqual(got, []Slot{old, next}) {
		t.Errorf("got %+v", got)
	}
}

func lastRecord(content []byte) int {
	at := 0
	for at+1+int(content[at]) < len(content) {
		at += 1 + int(content[at])
	}
	return at
}

func TestHeatsHaveToBeKnownForLong(t *testing.T) {
	s := open(t)
	for i := range 30 {
		one := slot(i, 1)
		if one.GPUHeat = 80; i < 10 {
			one.CPUHeat = 99
		}
		add(t, s, one)
	}
	cpu, gpu, disk, err := s.Heats(start, start+300)
	if cpu != 0 || gpu != 80 || disk != 0 || err != nil {
		t.Errorf("%v %v %v %v", cpu, gpu, disk, err)
	}
	v, err := s.See(start, start+300, 10)
	if err != nil || v.Points[0].GPUHeat != 80 || v.Points[0].CPUHeat != 99 || v.Points[9].CPUHeat != 0 {
		t.Errorf("the chart has %+v, %v", v.Points, err)
	}
}
