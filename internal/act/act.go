// Package act is the only place that changes how programs of the person run.
package act

import (
	"cmp"
	"errors"
	"fmt"
	"path/filepath"
	"slices"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Target is a process. A number alone is not enough, because Windows gives it to another one later.
type Target struct {
	PID  uint32
	Born int64
	Name string
}

var (
	kernel     = windows.NewLazySystemDLL("kernel32.dll")
	user       = windows.NewLazySystemDLL("user32.dll")
	isCritical = kernel.NewProc("IsProcessCritical")
	setInfo    = kernel.NewProc("SetProcessInformation")
	post       = user.NewProc("PostMessageW")
)

// never are programs that Windows or the desktop needs, wherever their file is.
var never = append(strings.Fields(`system registry memcompression vmmem smss.exe csrss.exe wininit.exe winlogon.exe
	services.exe lsass.exe lsaiso.exe svchost.exe dwm.exe fontdrvhost.exe explorer.exe sihost.exe ctfmon.exe
	audiodg.exe msmpeng.exe nissrv.exe securityhealthservice.exe`), "secure system")

// Guarded tells whether a program stays, whatever the person wants.
func Guarded(name string) bool { return slices.Contains(never, strings.ToLower(name)) }

// Why something was not done.
var (
	ErrGone    = errors.New("It has already ended.")
	ErrGuarded = errors.New("Windows needs this, so Watchbit does not touch it.")
	ErrDenied  = errors.New("Windows does not allow it. This app runs with the rights of an administrator.")
)

// Known finds the name of a process by itself, so that nobody can hide what it is. Without a file,
// it is a part of Windows.
func Known(pid uint32, born int64) (Target, error) {
	handle, err := windows.OpenProcess(windows.PROCESS_QUERY_LIMITED_INFORMATION, false, pid)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return Target{}, ErrGone
	}
	if err != nil {
		return Target{}, err
	}
	defer windows.CloseHandle(handle)
	path := make([]uint16, windows.MAX_LONG_PATH)
	size := uint32(len(path))
	if windows.QueryFullProcessImageName(handle, 0, &path[0], &size) != nil || size == 0 {
		return Target{}, ErrGuarded
	}
	return Target{PID: pid, Born: born, Name: filepath.Base(windows.UTF16ToString(path[:size]))}, nil
}

// Same tells whether a process is still the one that was meant, and none that Windows needs.
func Same(t Target) error {
	handle, err := open(t, 0)
	if err == nil {
		windows.CloseHandle(handle)
	}
	return err
}

// open makes sure that it is still the same process, and none that Windows needs.
func open(t Target, access uint32) (windows.Handle, error) {
	if Guarded(t.Name) || t.PID <= 4 || t.PID == windows.GetCurrentProcessId() {
		return 0, ErrGuarded
	}
	handle, err := windows.OpenProcess(access|windows.PROCESS_QUERY_LIMITED_INFORMATION, false, t.PID)
	if errors.Is(err, windows.ERROR_INVALID_PARAMETER) {
		return 0, ErrGone
	}
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return 0, ErrDenied
	}
	if err != nil {
		return 0, err
	}
	var born, a, b, c windows.Filetime
	if err := windows.GetProcessTimes(handle, &born, &a, &b, &c); err != nil {
		windows.CloseHandle(handle)
		return 0, err
	}
	if int64(born.HighDateTime)<<32|int64(born.LowDateTime) != t.Born {
		windows.CloseHandle(handle)
		return 0, ErrGone
	}
	// One that has ended stays in the list for as long as somebody else looks at it.
	const stillRuns = 259
	var code uint32
	if windows.GetExitCodeProcess(handle, &code) == nil && code != stillRuns {
		windows.CloseHandle(handle)
		return 0, ErrGone
	}
	var critical int32
	if ok, _, _ := isCritical.Call(uintptr(handle), uintptr(unsafe.Pointer(&critical))); ok != 0 && critical != 0 {
		windows.CloseHandle(handle)
		return 0, ErrGuarded
	}
	return handle, nil
}

// End ends processes at once. What is not saved in them is lost. The parents come first, so
// that they do not start the others again.
func End(targets []Target) error {
	return each(targets, func(t Target) error {
		handle, err := open(t, windows.PROCESS_TERMINATE)
		if err != nil {
			return err
		}
		defer windows.CloseHandle(handle)
		return windows.TerminateProcess(handle, 1)
	})
}

// Ask does what a click on the X of each window does, so an app can still ask about unsaved work.
func Ask(list []uintptr) error {
	const closeWindow = 0x10
	if len(list) == 0 {
		return errors.New("It has no window that could be closed.")
	}
	for _, window := range list {
		if ok, _, err := post.Call(window, closeWindow, 0, 0); ok == 0 {
			if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
				return ErrDenied
			}
			return ErrGone
		}
	}
	return nil
}

// Calm lets a process only have what nobody else needs, or gives it its usual place again.
// It is the efficiency mode of the Task Manager.
func Calm(t Target, on bool) error {
	handle, err := open(t, windows.PROCESS_SET_INFORMATION)
	if err != nil {
		return err
	}
	defer windows.CloseHandle(handle)
	const throttling, speed = 4, 1
	state := struct{ version, control, state uint32 }{version: 1}
	class := uint32(windows.NORMAL_PRIORITY_CLASS)
	if on {
		state.control, state.state = speed, speed
		class = windows.IDLE_PRIORITY_CLASS
	}
	if err := windows.SetPriorityClass(handle, class); err != nil {
		return err
	}
	if ok, _, err := setInfo.Call(uintptr(handle), throttling, uintptr(unsafe.Pointer(&state)), unsafe.Sizeof(state)); ok == 0 {
		return err
	}
	return nil
}

// CalmAll does it with all of them. It returns how many did it, and why the first other one did not.
func CalmAll(targets []Target, on bool) (good int, refused error) {
	for _, t := range targets {
		if err := Calm(t, on); err != nil {
			refused = cmp.Or(refused, err)
		} else {
			good++
		}
	}
	return good, refused
}

// each goes on after a failure. What has already ended is what the person wanted.
func each(targets []Target, do func(Target) error) error {
	var first error
	failed := 0
	for _, t := range targets {
		if err := do(t); err != nil && !errors.Is(err, ErrGone) {
			failed++
			if first == nil {
				first = err
			}
		}
	}
	if failed > 0 && failed < len(targets) {
		return fmt.Errorf("%d of %d parts are still there. %w", failed, len(targets), first)
	}
	return first
}
