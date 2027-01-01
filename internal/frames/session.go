// Package frames counts how many pictures a second each program shows. Windows reports every one
// of them, whatever the program draws with. Watchbit only counts, and nothing is added to the game.
package frames

import (
	"errors"
	"sync"
	"syscall"
	"unsafe"

	"golang.org/x/sys/windows"
)

// ErrDenied means that Windows wants an administrator for this, or a member of its group
// Performance Log Users.
var ErrDenied = errors.New("Windows only lets an administrator count pictures.")

var (
	advapi  = windows.NewLazySystemDLL("advapi32.dll")
	start   = advapi.NewProc("StartTraceW")
	control = advapi.NewProc("ControlTraceW")
	enable  = advapi.NewProc("EnableTraceEx2")
	open    = advapi.NewProc("OpenTraceW")
	process = advapi.NewProc("ProcessTrace")
	shut    = advapi.NewProc("CloseTrace")
)

// The part of Windows that gives pictures to the screen, and its event for each one.
var kernelGraphics = windows.GUID{Data1: 0x802ec45a, Data2: 0x1e99, Data3: 0x4b83, Data4: [8]byte{0x99, 0x20, 0x87, 0xc9, 0x82, 0x77, 0xba, 0x9d}}

const (
	presented = 184
	// keywords are the groups that the event is in.
	keywords = 0x8000001
	nameSize = 128
)

// properties is EVENT_TRACE_PROPERTIES, with room for the name behind it.
type properties struct {
	size, provider                                      uint32
	history                                             uint64
	stamp                                               int64
	guid                                                windows.GUID
	clock, flags                                        uint32
	bufferSize, minimum, maximum, mostFile, mode, flush uint32
	groups                                              uint32
	age                                                 int32
	buffers, free, lost, written, logLost, realTimeLost uint32
	thread                                              uintptr
	fileAt, nameAt                                      uint32
	name                                                [nameSize]uint16
}

func fresh() *properties {
	const isTrace, realTime, cpuClock = 0x20000, 0x100, 1
	p := &properties{flags: isTrace, clock: cpuClock, mode: realTime, bufferSize: 16, minimum: 4, maximum: 16, flush: 1}
	p.size, p.nameAt = uint32(unsafe.Sizeof(*p)), uint32(unsafe.Offsetof(p.name))
	return p
}

// header is the beginning of EVENT_RECORD.
type header struct {
	size, kind, flags, property uint16
	thread, process             uint32
	time                        int64
	provider                    windows.GUID
	id                          uint16
}

// file is EVENT_TRACE_LOGFILEW.
type file struct {
	path, name *uint16
	_          int64
	_, mode    uint32
	_          [47]uint64
	_          [3]uint32
	_          uint32
	each       uintptr
	_, _       uint64
}

// Counter counts while it runs. Only one can run at a time.
type Counter struct {
	session, reader uint64
	name            []uint16
	done            chan struct{}
}

// show is what one process has shown between two times. Windows hands the events over about once a
// second, so only the time in them is right.
type show struct {
	from, to int64
	count    int
}

func (s *show) take() float64 {
	const second = 1e7
	if s.count == 0 || s.to <= s.from {
		return 0
	}
	rate := float64(s.count) * second / float64(s.to-s.from)
	s.from, s.count = s.to, 0
	return rate
}

// Windows keeps calling a function that it was given, so there is only one for all counters.
var (
	mu     sync.Mutex
	shows  = map[uint32]*show{}
	onShow = sync.OnceValue(func() uintptr {
		return syscall.NewCallback(func(event *header) uintptr {
			if event.id == presented {
				mu.Lock()
				if one := shows[event.process]; one == nil {
					shows[event.process] = &show{event.time, event.time, 0}
				} else {
					one.to = event.time
					one.count++
				}
				mu.Unlock()
			}
			return 0
		})
	})
)

// Start begins to count. The name is for Windows, and one that was left behind is ended first.
func Start(name string) (*Counter, error) {
	wide, err := windows.UTF16FromString(name)
	if err != nil || len(wide) > nameSize {
		return nil, errors.New("The name of the counter does not work.")
	}
	c := &Counter{name: wide, done: make(chan struct{})}
	c.end()
	p := fresh()
	code, _, _ := start.Call(uintptr(unsafe.Pointer(&c.session)), uintptr(unsafe.Pointer(&wide[0])), uintptr(unsafe.Pointer(p)))
	if code == uintptr(windows.ERROR_ACCESS_DENIED) {
		return nil, ErrDenied
	}
	if code != 0 {
		return nil, syscall.Errno(code)
	}
	if code := c.listen(); code != 0 {
		c.end()
		if code == uintptr(windows.ERROR_ACCESS_DENIED) {
			return nil, ErrDenied
		}
		return nil, syscall.Errno(code)
	}
	mu.Lock()
	clear(shows)
	mu.Unlock()
	return c, nil
}

// listen asks for that one event, so Windows does not even collect the others.
func (c *Counter) listen() uintptr {
	type filter struct {
		in, _ uint8
		count uint16
		id    uint16
	}
	type description struct {
		filter     *filter
		size, kind uint32
	}
	type parameters struct {
		version, property, flags uint32
		source                   windows.GUID
		filters                  *description
		count                    uint32
	}
	const byID, parametersVersion, on, verbose = 0x80000200, 2, 1, 5
	which := &filter{in: 1, count: 1, id: presented}
	about := &description{which, uint32(unsafe.Sizeof(*which)), byID}
	p := &parameters{version: parametersVersion, filters: about, count: 1}
	if code, _, _ := enable.Call(uintptr(c.session), uintptr(unsafe.Pointer(&kernelGraphics)), on, verbose, keywords, 0, 0, uintptr(unsafe.Pointer(p))); code != 0 {
		return code
	}
	const realTime, records = 0x100, 0x10000000
	f := &file{name: &c.name[0], mode: realTime | records, each: onShow()}
	reader, _, err := open.Call(uintptr(unsafe.Pointer(f)))
	if reader == ^uintptr(0) {
		code, _ := err.(syscall.Errno)
		return uintptr(max(1, code))
	}
	c.reader = uint64(reader)
	go func() {
		defer close(c.done)
		process.Call(uintptr(unsafe.Pointer(&c.reader)), 1, 0, 0)
	}()
	return 0
}

// Take returns how many pictures a second each process has shown since the last time.
func (c *Counter) Take() map[uint32]float64 {
	mu.Lock()
	defer mu.Unlock()
	rates := map[uint32]float64{}
	for process, one := range shows {
		if rate := one.take(); rate > 0 {
			rates[process] = rate
		} else {
			delete(shows, process)
		}
	}
	return rates
}

// Stop ends it. Windows would go on without Watchbit otherwise.
func (c *Counter) Stop() {
	c.end()
	shut.Call(uintptr(c.reader))
	<-c.done
}

func (c *Counter) end() {
	const stop = 1
	control.Call(0, uintptr(unsafe.Pointer(&c.name[0])), uintptr(unsafe.Pointer(fresh())), stop)
}

// Allowed tells whether this Watchbit may count, without asking anybody.
func Allowed(name string) bool {
	c, err := Start(name)
	if err != nil {
		return false
	}
	c.Stop()
	return true
}
