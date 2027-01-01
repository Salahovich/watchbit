package watch

import (
	"os/exec"
	"strings"
	"testing"
	"time"

	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/timeline"
)

func TestCompare(t *testing.T) {
	start := time.Now()
	one := probe.Process{PID: 5, Born: 1, Name: "a.exe", Path: `C:\a\b\a.exe`}
	before := probe.Sample{At: start, Whole: 0, Processes: []probe.Process{one}, Down: 1000,
		Disks: []probe.Disk{{Number: 0, Name: "x", Idle: 0, Asked: 0}}}
	one.Busy, one.Read, one.Memory = 4*time.Second, 2000, 77
	again := probe.Process{PID: 6, Born: 9, Name: "a.exe", Path: `C:\a\b\a.exe`, Busy: time.Hour}
	now := probe.Sample{At: start.Add(2 * time.Second), Busy: 6 * time.Second, Whole: 8 * time.Second, Down: 5000,
		Processes: []probe.Process{one, again}, Disks: []probe.Disk{{Number: 0, Name: "x", Read: 4096, Idle: 25, Asked: 100}}}
	live, list := compare(now, before)
	if live.Now.CPU != 75 || live.Now.Down != 2000 || live.Now.Disk != 75 || live.Now.Read != 2048 {
		t.Errorf("%+v", live.Now)
	}
	// What a new process has done before it was seen does not count.
	if len(list) != 2 || list[0].cpu != 50 || list[0].read != 1000 || list[1].cpu != 0 {
		t.Errorf("%+v", list)
	}
	// A faster clock does more work in the same time, and all of it is shared.
	now.Work = 90
	if live, list := compare(now, before); live.Now.CPU != 90 || list[0].cpu != 60 {
		t.Errorf("%v %v", live.Now.CPU, list[0].cpu)
	}
	// A card that was plugged in again counts from 0.
	now.Down = 3
	if live, _ := compare(now, before); live.Now.Down != 0 {
		t.Error(live.Now.Down)
	}
}

func TestSlotKeepsWhoMatters(t *testing.T) {
	var f filling
	live := Live{MemoryAll: 16 << 30, Now: Point{CPU: 40, Memory: 8 << 30, Down: 2048}}
	for i := range 30 {
		live.Apps = append(live.Apps, App{ID: string(rune('a' + i)), Memory: float64(i) * (1 << 20)})
	}
	live.Apps[3].CPU = 33
	f.add(live, 1)
	live.Now.CPU, live.Apps[3].CPU = 80, 0
	f.add(live, 3)
	slot := f.slot()
	if slot.CPU != 700 || slot.Memory != 8192 || slot.Down != 2 || len(slot.Apps) != leaders+1 {
		t.Errorf("%+v", slot)
	}
	if slot.Apps[0].ID != "d" || slot.Apps[0].CPU != 83 {
		t.Errorf("%+v", slot.Apps[0])
	}
}

// It looks at this computer, with a program that it starts and ends itself.
func TestTheRealComputer(t *testing.T) {
	times, err := timeline.Open(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	defer times.Close()
	command := exec.Command("ping.exe", "-n", "60", "127.0.0.1")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	ended := make(chan error, 1)
	go func() { ended <- command.Wait() }()
	defer command.Process.Kill()

	w := New(times, nil, func(Live) {})
	defer w.probe.Close()
	w.Open(true)
	w.look()
	time.Sleep(400 * time.Millisecond)
	live, ok := w.look()
	if !ok || live.Now.Memory == 0 || live.Processes < 20 || len(live.Disks) == 0 {
		t.Fatalf("%v %+v, %d disks", ok, live.Now, len(live.Disks))
	}
	pid := uint32(command.Process.Pid)
	id := ""
	for _, p := range w.list {
		if p.PID == pid {
			id = p.app
		}
	}
	if !strings.HasSuffix(id, `\ping.exe`) || w.Name(id) == "" {
		t.Fatalf("ping is %q", id)
	}
	if d := w.Details(id); len(d.Processes) == 0 || time.Since(time.UnixMilli(d.Processes[0].Since)) > time.Hour {
		t.Errorf("%+v", d)
	}
	if list, err := w.Calm(id, true); err != nil || len(list) != 1 {
		t.Errorf("%v %v", list, err)
	}
	if err := w.EndProcess(id, 4); err == nil {
		t.Error("it has ended a process of another app")
	}
	if err := w.EndProcess(id, pid); err != nil {
		t.Fatal(err)
	}
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("it is still there")
	}
	w.write()
	if bytes, _ := times.Size(); bytes == 0 {
		t.Error("nothing was written down")
	}
}
