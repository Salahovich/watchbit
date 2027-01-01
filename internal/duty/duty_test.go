package duty

import (
	"errors"
	"os"
	"os/exec"
	"testing"
	"time"

	"github.com/Salahovich/watchbit/internal/act"
	"github.com/Salahovich/watchbit/internal/elevate"
	"github.com/Salahovich/watchbit/internal/sensors"
	"golang.org/x/sys/windows"
)

// This program is also the other Watchbit, only without the question of Windows.
func TestMain(m *testing.M) {
	if len(os.Args) > 1 && os.Args[1] == elevate.Flag {
		os.Exit(Do(os.Args[2:]))
	}
	elevate.Verb = "open"
	os.Exit(m.Run())
}

func sleeper(t *testing.T) (*exec.Cmd, act.Target) {
	t.Helper()
	command := exec.Command("ping.exe", "-n", "60", "127.0.0.1")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { command.Process.Kill(); command.Wait() })
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, uint32(command.Process.Pid))
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	var born, a, b, c windows.Filetime
	if err := windows.GetProcessTimes(handle, &born, &a, &b, &c); err != nil {
		t.Fatal(err)
	}
	return command, act.Target{PID: uint32(command.Process.Pid), Born: int64(born.HighDateTime)<<32 | int64(born.LowDateTime)}
}

func TestEndingAndCalming(t *testing.T) {
	command, target := sleeper(t)
	other := target
	other.Born++
	if err := End([]act.Target{other}); err != nil && !errors.Is(err, act.ErrGone) {
		t.Errorf("another process with the same number: %v", err)
	}
	if err := Calm([]act.Target{target}, true); err != nil {
		t.Errorf("calming: %v", err)
	}
	if class, _ := windows.GetPriorityClass(windows.Handle(processOf(t, target))); class != windows.IDLE_PRIORITY_CLASS {
		t.Errorf("its priority is %x", class)
	}
	if err := End([]act.Target{target}); err != nil {
		t.Fatalf("ending: %v", err)
	}
	ended := make(chan struct{})
	go func() { command.Wait(); close(ended) }()
	select {
	case <-ended:
	case <-time.After(5 * time.Second):
		t.Error("it still runs")
	}
}

func processOf(t *testing.T, target act.Target) windows.Handle {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, target.PID)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { windows.CloseHandle(handle) })
	return handle
}

// Who starts it can claim anything, so these have to fail in the other one.
func TestItDoesNothingElse(t *testing.T) {
	own := uint32(os.Getpid())
	for _, job := range [][]string{
		{}, {"end"}, {"format", "c:"}, {"end", "1"}, {"end", "x:y"}, {"calm", "maybe", "1:1"}, {"startup", "on"}, {"startup", "on", "all.%"},
		{"sensors", `C:\Windows\win.ini`, "heat"}, {"sensors", `\\.\pipe\other`, "heat"}, {"sensors", `\\.\pipe\watchbit-\..\x`, "heat"}, {"sensors", `\\.\pipe\watchbit-nobody`, "heat"},
		// Process 4 is Windows itself.
		{"end", "4:0"}, {"end", write([]act.Target{{PID: own, Born: 1}})[0]},
	} {
		if Do(job) == done {
			t.Errorf("it did %q", job)
		}
	}
	if _, err := elevate.Start("end", `1:1" --other`); err == nil {
		t.Error("an argument with a quote got through")
	}
}

func TestTheSensorsArriveAndStop(t *testing.T) {
	ready, got := false, 0
	err := sensors.Listen(sensors.Want{Heat: true, Frames: true}, func() { ready = true }, func(r sensors.Reading) bool {
		got++
		t.Logf("%.0f °C, %v, %v pictures a second, %s", r.Heat, r.Counts, r.Rates, r.Problem)
		if r.Heat == 0 && r.Problem == "" {
			t.Error("there is no heat, and it does not say why")
		}
		return got < 3
	})
	if err != nil || !ready || got != 3 {
		t.Errorf("ready %v, %d readings, %v", ready, got, err)
	}
}
