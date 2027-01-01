package probe

import (
	"strconv"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	pdh          = windows.NewLazySystemDLL("pdh.dll")
	pdhOpen      = pdh.NewProc("PdhOpenQueryW")
	pdhAdd       = pdh.NewProc("PdhAddEnglishCounterW")
	pdhCollect   = pdh.NewProc("PdhCollectQueryData")
	pdhArray     = pdh.NewProc("PdhGetFormattedCounterArrayW")
	pdhValue     = pdh.NewProc("PdhGetFormattedCounterValue")
	pdhCloseAll  = pdh.NewProc("PdhCloseQuery")
	pdhMoreData  = uintptr(0x800007d2)
	pdhAsNumber  = uintptr(0x200)
	pdhAsInteger = uintptr(0x400)
)

// graphics asks the counters of Windows, which every maker of graphics cards fills.
type graphics struct {
	query                   uintptr
	engines, memory, shares uintptr
	// work is how busy the processors are. It is here because one question to Windows answers it all.
	work   uintptr
	buffer []uint64
}

func openGraphics() *graphics {
	g := &graphics{}
	if code, _, _ := pdhOpen.Call(0, 0, uintptr(unsafe.Pointer(&g.query))); code != 0 {
		return g
	}
	add := func(name string, into *uintptr) {
		pdhAdd.Call(g.query, uintptr(unsafe.Pointer(windows.StringToUTF16Ptr(name))), 0, uintptr(unsafe.Pointer(into)))
	}
	add(`\GPU Engine(*)\Utilization Percentage`, &g.engines)
	add(`\GPU Adapter Memory(*)\Dedicated Usage`, &g.memory)
	add(`\GPU Process Memory(*)\Dedicated Usage`, &g.shares)
	add(`\Processor Information(_Total)\% Processor Utility`, &g.work)
	pdhCollect.Call(g.query)
	return g
}

func (g *graphics) close() {
	if g.query != 0 {
		pdhCloseAll.Call(g.query)
		g.query = 0
	}
}

func (g *graphics) read() Graphics {
	all := Graphics{Processes: map[uint32]float64{}, Memories: map[uint32]uint64{}}
	if g.query == 0 {
		return all
	}
	if code, _, _ := pdhCollect.Call(g.query); code != 0 {
		return all
	}
	// A card has several engines, such as one for films. How busy it is, is how busy its busiest one is.
	engines := map[string]float64{}
	mine := map[uint32]map[string]float64{}
	g.each(g.engines, pdhAsNumber, func(name string, bits uint64) {
		value := *(*float64)(unsafe.Pointer(&bits))
		pid, engine := split(name)
		if value <= 0 || pid == 0 {
			return
		}
		engines[engine] += value
		if mine[pid] == nil {
			mine[pid] = map[string]float64{}
		}
		mine[pid][engine] += value
	})
	for _, value := range engines {
		all.Busy = min(100, max(all.Busy, value))
	}
	for pid, used := range mine {
		for _, value := range used {
			all.Processes[pid] = min(100, max(all.Processes[pid], value))
		}
	}
	g.each(g.memory, pdhAsInteger, func(_ string, size uint64) { all.Memory += size })
	g.each(g.shares, pdhAsInteger, func(name string, size uint64) {
		if pid, _ := split(name); pid != 0 && size > 0 {
			all.Memories[pid] += size
		}
	})
	return all
}

// number reads a counter that has only one value, or 0.
func (g *graphics) number(counter uintptr) float64 {
	const noCap = 0x8000
	var result struct {
		status uint32
		_      uint32
		value  float64
	}
	if counter == 0 || g.query == 0 {
		return 0
	}
	if code, _, _ := pdhValue.Call(counter, pdhAsNumber|noCap, 0, uintptr(unsafe.Pointer(&result))); code != 0 || result.status > 1 {
		return 0
	}
	return result.value
}

// split takes pid_12_luid_0x0_0xAB_phys_0_eng_3_engtype_3D apart into the process and the engine.
func split(name string) (pid uint32, engine string) {
	rest, ok := strings.CutPrefix(name, "pid_")
	if !ok {
		return 0, ""
	}
	number, engine, _ := strings.Cut(rest, "_")
	value, _ := strconv.ParseUint(number, 10, 32)
	return uint32(value), engine
}

// each calls do with every instance of a counter that has a value.
func (g *graphics) each(counter, format uintptr, do func(name string, bits uint64)) {
	if counter == 0 {
		return
	}
	type item struct {
		name   *uint16
		status uint32
		_      uint32
		bits   uint64
	}
	for range 3 {
		size, count := uint32(len(g.buffer)*8), uint32(0)
		var first uintptr
		if len(g.buffer) > 0 {
			first = uintptr(unsafe.Pointer(&g.buffer[0]))
		}
		code, _, _ := pdhArray.Call(counter, format, uintptr(unsafe.Pointer(&size)), uintptr(unsafe.Pointer(&count)), first)
		if code == pdhMoreData {
			g.buffer = make([]uint64, size/8+1024)
			continue
		}
		if code != 0 || count == 0 {
			return
		}
		for _, one := range unsafe.Slice((*item)(unsafe.Pointer(&g.buffer[0])), count) {
			// 0 is valid, and 1 is valid and new.
			if one.status <= 1 {
				do(windows.UTF16PtrToString(one.name), one.bits)
			}
		}
		return
	}
}
