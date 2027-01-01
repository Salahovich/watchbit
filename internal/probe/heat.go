package probe

import (
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	gdi          = windows.NewLazySystemDLL("gdi32.dll")
	findAdapters = gdi.NewProc("D3DKMTEnumAdapters")
	askAdapter   = gdi.NewProc("D3DKMTQueryAdapterInfo")
	shutAdapter  = gdi.NewProc("D3DKMTCloseAdapter")
)

// adapter is a graphics card that is open.
type adapter struct {
	handle  uint32
	luid    windows.LUID
	sources uint32
	_       uint32
}

func findHeat() []uint32 {
	if findAdapters.Find() != nil || askAdapter.Find() != nil {
		return nil
	}
	var all struct {
		count uint32
		list  [16]adapter
	}
	if code, _, _ := findAdapters.Call(uintptr(unsafe.Pointer(&all))); code != 0 {
		return nil
	}
	var open []uint32
	for _, one := range all.list[:min(all.count, 16)] {
		if heat := adapterHeat(one.handle); heat > 0 {
			open = append(open, one.handle)
		} else {
			closeAdapters([]uint32{one.handle})
		}
	}
	return open
}

func closeAdapters(list []uint32) {
	for _, handle := range list {
		shutAdapter.Call(uintptr(unsafe.Pointer(&handle)))
	}
}

// adapterHeat is in degrees Celsius, or 0 when the driver does not tell. The Task Manager asks the same.
func adapterHeat(handle uint32) float64 {
	const performance = 62
	type answer struct {
		index                                                 uint32
		clock, mostClock, mostOverclock, bandwidth, slotWidth uint64
		fan, power, tenths                                    uint32
		changed                                               uint8
	}
	type question struct {
		handle, kind uint32
		into         *answer
		size         uint32
	}
	got := &answer{}
	q := question{handle, performance, got, uint32(unsafe.Sizeof(*got))}
	if code, _, _ := askAdapter.Call(uintptr(unsafe.Pointer(&q))); code != 0 {
		return 0
	}
	return sane(float64(got.tenths) / 10)
}

// sane drops what a sensor says that is not there or is broken.
func sane(degrees float64) float64 {
	if degrees < 1 || degrees > 150 {
		return 0
	}
	return degrees
}

func hottest(handles []uint32) float64 {
	heat := 0.0
	for _, handle := range handles {
		heat = max(heat, adapterHeat(handle))
	}
	return heat
}
