package probe

import (
	"encoding/binary"
	"net/netip"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	helper    = windows.NewLazySystemDLL("iphlpapi.dll")
	echoOpen  = helper.NewProc("IcmpCreateFile")
	echoSend  = helper.NewProc("IcmpSendEcho")
	echoClose = helper.NewProc("IcmpCloseHandle")
	bestRoute = helper.NewProc("GetBestRoute")
)

// Echo asks another computer to answer, and returns how long that took. The question has no content.
func Echo(to netip.Addr, patience time.Duration) (time.Duration, bool) {
	if !to.Is4() {
		return 0, false
	}
	handle, _, _ := echoOpen.Call()
	if handle == 0 || handle == uintptr(windows.InvalidHandle) {
		return 0, false
	}
	defer echoClose.Call(handle)
	const statusAt, size = 4, 128
	address := to.As4()
	out := make([]byte, size)
	// Its own time only counts whole milliseconds.
	began := time.Now()
	count, _, _ := echoSend.Call(handle, uintptr(binary.LittleEndian.Uint32(address[:])), 0, 0, 0, uintptr(unsafe.Pointer(&out[0])), size, uintptr(patience.Milliseconds()))
	passed := time.Since(began)
	return passed, count > 0 && binary.LittleEndian.Uint32(out[statusAt:]) == 0
}

// Router is the next computer on the way to another one, or not valid without a connection.
func Router(to netip.Addr) netip.Addr {
	const size, nextAt = 56, 12
	address := to.As4()
	row := make([]byte, size)
	if code, _, _ := bestRoute.Call(uintptr(binary.LittleEndian.Uint32(address[:])), 0, uintptr(unsafe.Pointer(&row[0]))); code != 0 {
		return netip.Addr{}
	}
	next := netip.AddrFrom4([4]byte(row[nextAt : nextAt+4]))
	if next.IsUnspecified() {
		return netip.Addr{}
	}
	return next
}
