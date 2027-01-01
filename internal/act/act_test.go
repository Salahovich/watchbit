package act

import (
	"errors"
	"os"
	"os/exec"
	"testing"

	"golang.org/x/sys/windows"
)

// child starts a program that only waits.
func child(t *testing.T) (*exec.Cmd, Target) {
	t.Helper()
	command := exec.Command("ping.exe", "-n", "60", "127.0.0.1")
	if err := command.Start(); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = command.Process.Kill(); _ = command.Wait() })
	return command, Target{PID: uint32(command.Process.Pid), Born: born(t, uint32(command.Process.Pid)), Name: "ping.exe"}
}

func born(t *testing.T, pid uint32) int64 {
	t.Helper()
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if err != nil {
		t.Fatal(err)
	}
	defer windows.CloseHandle(handle)
	var at, a, b, c windows.Filetime
	if err := windows.GetProcessTimes(handle, &at, &a, &b, &c); err != nil {
		t.Fatal(err)
	}
	return int64(at.HighDateTime)<<32 | int64(at.LowDateTime)
}

func TestEndOnlyTakesTheSameProcess(t *testing.T) {
	command, target := child(t)
	other := target
	other.Born++
	if _, err := open(other, windows.PROCESS_TERMINATE); !errors.Is(err, ErrGone) {
		t.Fatal(err)
	}
	if err := End([]Target{target}); err != nil {
		t.Fatal(err)
	}
	if err := command.Wait(); err == nil {
		t.Error("it has ended by itself")
	}
	if err := End([]Target{target}); err != nil {
		t.Errorf("ending it twice: %v", err)
	}
}

func TestCalmAndBack(t *testing.T) {
	_, target := child(t)
	class := func() uint32 {
		handle, _ := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, target.PID)
		defer windows.CloseHandle(handle)
		value, _ := windows.GetPriorityClass(handle)
		return value
	}
	for _, on := range []bool{true, false} {
		if err := Calm(target, on); err != nil {
			t.Fatal(err)
		}
		if (class() == windows.IDLE_PRIORITY_CLASS) != on {
			t.Errorf("calm %v has class %x", on, class())
		}
	}
}

func TestWindowsAndWatchbitStay(t *testing.T) {
	me := uint32(os.Getpid())
	for _, target := range []Target{{PID: me, Born: born(t, me), Name: "watchbit.exe"}, {PID: 4, Name: "x"}, {PID: 99999, Name: "LSASS.exe"}} {
		if err := End([]Target{target}); !errors.Is(err, ErrGuarded) {
			t.Errorf("%s: %v", target.Name, err)
		}
	}
}
