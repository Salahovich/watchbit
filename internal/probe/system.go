package probe

import (
	"runtime"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	kernel         = windows.NewLazySystemDLL("kernel32.dll")
	getSystemTimes = kernel.NewProc("GetSystemTimes")
	memoryStatus   = kernel.NewProc("GlobalMemoryStatusEx")
	getIfTable2    = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("GetIfTable2")
	freeMibTable   = windows.NewLazySystemDLL("iphlpapi.dll").NewProc("FreeMibTable")
)

func processors() (busy, whole time.Duration) {
	var idle, kernel, user int64
	if ok, _, _ := getSystemTimes.Call(uintptr(unsafe.Pointer(&idle)), uintptr(unsafe.Pointer(&kernel)), uintptr(unsafe.Pointer(&user))); ok == 0 {
		return 0, 0
	}
	// Doing nothing counts as work of the kernel there.
	return time.Duration(kernel+user-idle) * tick, time.Duration(kernel+user) * tick
}

const aboutProcessor = `HARDWARE\DESCRIPTION\System\CentralProcessor\0`

// clockSpeed is the usual speed in MHz. Cycles are counted at this speed, also when the
// processor runs faster or slower.
func clockSpeed() uint64 {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, aboutProcessor, registry.QUERY_VALUE)
	if err != nil {
		return 0
	}
	defer key.Close()
	speed, _, _ := key.GetIntegerValue("~MHz")
	return speed
}

func memory() (used, all uint64) {
	status := struct {
		length, load                                                    uint32
		all, free, allPage, freePage, allVirtual, freeVirtual, extended uint64
	}{}
	status.length = uint32(unsafe.Sizeof(status))
	if ok, _, _ := memoryStatus.Call(uintptr(unsafe.Pointer(&status))); ok == 0 {
		return 0, 0
	}
	return status.all - status.free, status.all
}

// findCards returns the real network cards that are connected. A tunnel or a virtual
// switch sends its traffic through one of these again, so it would count twice.
func findCards() []uint32 {
	var table *struct {
		count uint32
		_     uint32
		first windows.MibIfRow2
	}
	if code, _, _ := getIfTable2.Call(uintptr(unsafe.Pointer(&table))); code != 0 || table == nil {
		return nil
	}
	defer freeMibTable.Call(uintptr(unsafe.Pointer(table)))
	const hardware, filter = 1, 2
	var cards []uint32
	for _, row := range unsafe.Slice(&table.first, table.count) {
		flags := row.InterfaceAndOperStatusFlags
		if flags&hardware != 0 && flags&filter == 0 && row.OperStatus == windows.IfOperStatusUp {
			cards = append(cards, row.InterfaceIndex)
		}
	}
	return cards
}

func traffic(cards []uint32) (down, up, link uint64) {
	for _, index := range cards {
		row := windows.MibIfRow2{InterfaceIndex: index}
		if windows.GetIfEntry2Ex(windows.MibIfEntryNormal, &row) == nil {
			down += row.InOctets
			up += row.OutOctets
			link = max(link, row.ReceiveLinkSpeed/8)
		}
	}
	return down, up, link
}

const aboutCards = `SYSTEM\CurrentControlSet\Control\Class\{4d36e968-e325-11ce-bfc1-08002be10318}\`

var cardNumbers = []string{"0000", "0001", "0002", "0003"}

// Machine is what does not change while the computer runs.
type Machine struct {
	Processor      string `json:"processor"`
	Cores          int    `json:"cores"`
	Graphics       string `json:"graphics"`
	GraphicsMemory uint64 `json:"graphicsMemory"`
}

// Here describes this computer.
func Here() Machine {
	m := Machine{Cores: runtime.NumCPU()}
	if key, err := registry.OpenKey(registry.LOCAL_MACHINE, aboutProcessor, registry.QUERY_VALUE); err == nil {
		name, _, _ := key.GetStringValue("ProcessorNameString")
		key.Close()
		for _, noise := range []string{"(R)", "(TM)", "12th Gen ", "13th Gen ", "14th Gen ", " CPU", " Processor"} {
			name = strings.ReplaceAll(name, noise, "")
		}
		m.Processor = strings.Join(strings.Fields(name), " ")
	}
	for _, number := range cardNumbers {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, aboutCards+number, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		name, _, _ := key.GetStringValue("DriverDesc")
		size, _, _ := key.GetIntegerValue("HardwareInformation.qwMemorySize")
		key.Close()
		// The one with the most memory is the one that games and films use.
		if name != "" && (m.Graphics == "" || size > m.GraphicsMemory) {
			m.Graphics, m.GraphicsMemory = name, size
		}
	}
	return m
}
