// Package elevate starts Watchbit a second time as an administrator, for one job. Windows asks the
// person before that. What the second one may do is in the package duty, and nothing else.
package elevate

import (
	"errors"
	"os"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Flag is the first argument of a Watchbit that only does one job.
const Flag = "--as-administrator"

// Verb is how Windows asks the person. Only a copy for tests has another one.
var Verb = "runas"

// ErrRefused means that the person said no, or closed the question.
var ErrRefused = errors.New("You did not give the permission that Windows asked for.")

var (
	shellExecute = windows.NewLazySystemDLL("shell32.dll").NewProc("ShellExecuteExW")
	processID    = windows.NewLazySystemDLL("kernel32.dll").NewProc("GetProcessId")
)

// execution is SHELLEXECUTEINFOW.
type execution struct {
	size                              uint32
	mask                              uint32
	window                            windows.HWND
	verb, file, parameters, directory *uint16
	show                              int32
	instance                          windows.Handle
	list                              uintptr
	class                             *uint16
	key                               windows.Handle
	hotkey                            uint32
	icon                              windows.Handle
	process                           windows.Handle
}

// Helper is the other Watchbit.
type Helper struct{ handle windows.Handle }

// Start returns as soon as the person has answered.
func Start(arguments ...string) (*Helper, error) {
	path, err := os.Executable()
	if err != nil {
		return nil, err
	}
	for _, one := range arguments {
		// None of ours needs a space or a quote, so nothing can slip in as another argument.
		if one == "" || strings.ContainsAny(one, " \t\"\r\n") {
			return nil, errors.New("This cannot be done as an administrator.")
		}
	}
	const keepProcess, noWindows, hidden = 0x40, 0x400, 0
	text := func(s string) *uint16 {
		pointer, _ := windows.UTF16PtrFromString(s)
		return pointer
	}
	e := &execution{mask: keepProcess | noWindows, verb: text(Verb), file: text(path), parameters: text(Flag + " " + strings.Join(arguments, " ")), show: hidden}
	e.size = uint32(unsafe.Sizeof(*e))
	if ok, _, err := shellExecute.Call(uintptr(unsafe.Pointer(e))); ok == 0 {
		if errors.Is(err, windows.ERROR_CANCELLED) {
			return nil, ErrRefused
		}
		return nil, errors.New("Windows did not start the part of Watchbit that needs an administrator.")
	}
	return &Helper{e.process}, nil
}

// PID is the number of its process.
func (h *Helper) PID() uint32 {
	id, _, _ := processID.Call(uintptr(h.handle))
	return uint32(id)
}

// Ended tells whether it does not run any more.
func (h *Helper) Ended() bool {
	event, err := windows.WaitForSingleObject(h.handle, 0)
	return err != nil || event == windows.WAIT_OBJECT_0
}

// Wait returns the code it has ended with.
func (h *Helper) Wait() (uint32, error) {
	if _, err := windows.WaitForSingleObject(h.handle, windows.INFINITE); err != nil {
		return 0, err
	}
	var code uint32
	err := windows.GetExitCodeProcess(h.handle, &code)
	return code, err
}

// Close forgets it, and does not end it.
func (h *Helper) Close() { windows.CloseHandle(h.handle) }
