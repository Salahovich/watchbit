package usage

import (
	"cmp"
	"errors"
	"runtime"
	"sync"
	"syscall"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Windows keeps how much each app has sent and received for about two months. It gives that to
// every program through the Windows Runtime, which Go reaches over its tables of functions.

var (
	combase      = windows.NewLazySystemDLL("combase.dll")
	roInitialize = combase.NewProc("RoInitialize")
	roFactory    = combase.NewProc("RoGetActivationFactory")
	newString    = combase.NewProc("WindowsCreateString")
	dropString   = combase.NewProc("WindowsDeleteString")
	readString   = combase.NewProc("WindowsGetStringRawBuffer")
)

var (
	information = windows.GUID{Data1: 0x5074f851, Data2: 0x950d, Data3: 0x4165, Data4: [8]byte{0x9c, 0x15, 0x36, 0x56, 0x19, 0x48, 0x1e, 0xea}}
	profile2    = windows.GUID{Data1: 0xe2045145, Data2: 0x4c9f, Data3: 0x400c, Data4: [8]byte{0x91, 0x50, 0x7e, 0xc7, 0xd6, 0xe2, 0x88, 0x8a}}
	profile3    = windows.GUID{Data1: 0x578c2528, Data2: 0x4cd9, Data3: 0x4161, Data4: [8]byte{0x80, 0x45, 0x20, 0x1c, 0xfd, 0x5b, 0x11, 0x5c}}
	asyncInfo   = windows.GUID{Data1: 0x00000036, Data4: [8]byte{0xc0, 0, 0, 0, 0, 0, 0, 0x46}}
)

// The places of the functions in their tables. The first six are the same for all objects.
const (
	slotQuery          = 0
	slotRelease        = 2
	slotName           = 6
	slotProfiles       = 6
	slotCurrentProfile = 7
	slotMobile         = 6
	slotWiFi           = 7
	slotUsage          = 13
	slotAppUsage       = 6
	slotStatus         = 7
	slotError          = 8
	slotResults        = 8
	slotAt             = 6
	slotSize           = 7
	slotSent           = 6
	slotReceived       = 7
	slotAppID          = 8
)

// object is a pointer to something of the Windows Runtime.
type object struct{ table *[32]uintptr }

// call runs one of its functions. The stack of Go can move at any time, so what the values point
// to must not be on it. The line below sees to that.
//
//go:uintptrescapes
func (o *object) call(slot int, values ...uintptr) error {
	code, _, _ := syscall.SyscallN(o.table[slot], append([]uintptr{uintptr(unsafe.Pointer(o))}, values...)...)
	if int32(code) < 0 {
		return windows.Errno(code)
	}
	return nil
}

func (o *object) release() {
	if o != nil {
		syscall.SyscallN(o.table[slotRelease], uintptr(unsafe.Pointer(o)))
	}
}

func (o *object) as(kind *windows.GUID) (other *object, err error) {
	err = o.call(slotQuery, uintptr(unsafe.Pointer(kind)), uintptr(unsafe.Pointer(&other)))
	return other, err
}

func (o *object) number(slot int) (value uint64) {
	_ = o.call(slot, uintptr(unsafe.Pointer(&value)))
	return value
}

// ErrOffline is what a computer without a network says.
var ErrOffline = errors.New("this computer has no connection to the internet")

// turn lets only one question through. Windows answers one after the other anyway, and leaves
// something out when there are several at once.
var turn sync.Mutex

// idle are the names of networks that were not used for a long time. Each answer takes
// Windows half a second or more, so these are not asked again.
var idle = map[string]bool{}

// ask puts a question to the network that leads to the internet, and to all others over Wi-Fi or
// a mobile network, also those of last week. Tunnels are left out: what goes through them goes
// through one of these, too, and would count twice. The function that answer returns gets the
// items of one network, and says whether there was anything in them.
func ask(kind *windows.GUID, question func(profile *object) (*object, error), answer func() func(item *object) bool, long bool) error {
	turn.Lock()
	defer turn.Unlock()
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	const manyThreads = 1
	roInitialize.Call(manyThreads)

	const name = "Windows.Networking.Connectivity.NetworkInformation"
	var class uintptr
	newString.Call(uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))), uintptr(len(name)), uintptr(unsafe.Pointer(&class)))
	defer dropString.Call(class)
	var factory *object
	if code, _, _ := roFactory.Call(class, uintptr(unsafe.Pointer(&information)), uintptr(unsafe.Pointer(&factory))); int32(code) < 0 {
		return windows.Errno(code)
	}
	defer factory.release()

	asked := 0
	var failed error
	use := func(plain *object, wireless bool, current string) {
		defer plain.release()
		about, err := plain.as(&profile2)
		if err != nil {
			failed = cmp.Or(failed, err)
			return
		}
		defer about.release()
		called := plain.text(slotName)
		if (about.number(slotMobile)&0xff != 0 || about.number(slotWiFi)&0xff != 0) != wireless || idle[called] && called != current {
			return
		}
		profile, err := plain.as(kind)
		if err != nil {
			failed = cmp.Or(failed, err)
			return
		}
		defer profile.release()
		asked++
		waiting, err := question(profile)
		if err == nil {
			seen, take := false, answer()
			err = results(waiting, func(item *object) { seen = take(item) || seen })
			if err == nil && long {
				idle[called] = !seen
			}
		}
		failed = cmp.Or(failed, err)
	}
	var first, all *object
	if err := factory.call(slotCurrentProfile, uintptr(unsafe.Pointer(&first))); err != nil {
		return err
	}
	current := ""
	if first != nil {
		current = first.text(slotName)
		// One over Wi-Fi is in the list as well.
		use(first, false, current)
	}
	if err := factory.call(slotProfiles, uintptr(unsafe.Pointer(&all))); err != nil {
		return err
	}
	defer all.release()
	for i := range uint32(all.number(slotSize)) {
		var one *object
		if err := all.call(slotAt, uintptr(i), uintptr(unsafe.Pointer(&one))); err == nil && one != nil {
			use(one, true, current)
		}
	}
	if asked == 0 && failed == nil {
		return ErrOffline
	}
	return failed
}

// patience is how long an answer may take. It is usually there in a tenth of a second.
const patience = 15 * time.Second

// results waits for a list, and calls do with each item in it.
func results(waiting *object, do func(item *object)) error {
	defer waiting.release()
	info, err := waiting.as(&asyncInfo)
	if err != nil {
		return err
	}
	defer info.release()
	const running, completed = 0, 1
	for end := time.Now().Add(patience); ; time.Sleep(4 * time.Millisecond) {
		status := uint32(info.number(slotStatus))
		if status == completed {
			break
		}
		if status != running {
			var code uint32
			_ = info.call(slotError, uintptr(unsafe.Pointer(&code)))
			return windows.Errno(code)
		}
		if time.Now().After(end) {
			return errors.New("Windows did not say in time how much was used")
		}
	}
	var list *object
	if err := waiting.call(slotResults, uintptr(unsafe.Pointer(&list))); err != nil {
		return err
	}
	// It can say that all went well, and still give nothing.
	if list == nil {
		return errors.New("Windows has no answer for this time")
	}
	defer list.release()
	for i := range uint32(list.number(slotSize)) {
		var item *object
		if list.call(slotAt, uintptr(i), uintptr(unsafe.Pointer(&item))) == nil && item != nil {
			do(item)
			item.release()
		}
	}
	return nil
}

// moment is a time as the Windows Runtime counts it.
func moment(t time.Time) uintptr {
	const between = 11644473600
	return uintptr((t.Unix()+between)*1e7 + int64(t.Nanosecond())/100)
}

// text reads a string of the runtime and lets go of it.
func (o *object) text(slot int) string {
	var handle uintptr
	if o.call(slot, uintptr(unsafe.Pointer(&handle))) != nil || handle == 0 {
		return ""
	}
	defer dropString.Call(handle)
	var length uint32
	first, _, _ := syscall.SyscallN(readString.Addr(), handle, uintptr(unsafe.Pointer(&length)))
	if first == 0 || length == 0 {
		return ""
	}
	return windows.UTF16ToString(unsafe.Slice(*(**uint16)(unsafe.Pointer(&first)), length))
}
