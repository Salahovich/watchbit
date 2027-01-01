package probe

import (
	"encoding/binary"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

var (
	user            = windows.NewLazySystemDLL("user32.dll")
	displayDevices  = user.NewProc("EnumDisplayDevicesW")
	displaySettings = user.NewProc("EnumDisplaySettingsW")
	firmwareTable   = kernel.NewProc("GetSystemFirmwareTable")
	tickCount       = kernel.NewProc("GetTickCount64")
)

// Sticks is the memory that is put into the computer. The speeds are as makers write them.
type Sticks struct {
	Kind  string `json:"kind"`
	Count int    `json:"count"`
	Slots int    `json:"slots"`
	Speed int    `json:"speed"`
	Rated int    `json:"rated"`
}

// Memories reads what the mainboard says about the memory.
func Memories() Sticks {
	const provider = uintptr('R')<<24 | 'S'<<16 | 'M'<<8 | 'B'
	size, _, _ := firmwareTable.Call(provider, 0, 0, 0)
	if size < 8 || size > 1<<20 {
		return Sticks{}
	}
	table := make([]byte, size)
	if got, _, _ := firmwareTable.Call(provider, 0, uintptr(unsafe.Pointer(&table[0])), size); got != size {
		return Sticks{}
	}
	return sticks(table[8:])
}

var memoryKinds = map[byte]string{0x18: "DDR3", 0x1a: "DDR4", 0x1b: "LPDDR", 0x1c: "LPDDR2", 0x1d: "LPDDR3", 0x1e: "LPDDR4", 0x22: "DDR5", 0x23: "LPDDR5"}

// sticks goes through the table, which the SMBIOS standard describes.
func sticks(table []byte) Sticks {
	const memoryDevice, end = 17, 127
	var s Sticks
	for len(table) >= 4 && int(table[1]) >= 4 && len(table) >= int(table[1]) {
		kind, body := table[0], table[:table[1]]
		if kind == end {
			break
		}
		word := func(at int) int {
			if at+2 > len(body) {
				return 0
			}
			return int(binary.LittleEndian.Uint16(body[at:]))
		}
		// A place that is empty has the size 0.
		if kind == memoryDevice {
			if s.Slots++; word(0x0c) != 0 {
				s.Count++
				// They all run like the slowest one.
				s.Rated, s.Speed = slower(s.Rated, word(0x15)), slower(s.Speed, word(0x20))
				if len(body) > 0x12 {
					s.Kind = memoryKinds[body[0x12]]
				}
			}
		}
		// Its texts follow, and two zeros end them.
		rest := table[len(body):]
		i := 0
		for i+1 < len(rest) && (rest[i] != 0 || rest[i+1] != 0) {
			i++
		}
		table = rest[min(len(rest), i+2):]
	}
	return s
}

func slower(a, b int) int {
	if a == 0 || b != 0 && b < a {
		return b
	}
	return a
}

// Screen is a monitor that is on. Best is how often a second it can show a new picture.
type Screen struct {
	Width  int `json:"width"`
	Height int `json:"height"`
	Rate   int `json:"rate"`
	Best   int `json:"best"`
}

// Screens lists the monitors.
func Screens() []Screen {
	const attached, current = 1, 0xffffffff
	list := []Screen{}
	for i := uintptr(0); i < 16; i++ {
		device := struct {
			size         uint32
			name         [32]uint16
			text         [128]uint16
			state        uint32
			id, registry [128]uint16
		}{}
		device.size = uint32(unsafe.Sizeof(device))
		if ok, _, _ := displayDevices.Call(0, i, uintptr(unsafe.Pointer(&device)), 0); ok == 0 {
			break
		}
		if device.state&attached == 0 {
			continue
		}
		now, ok := mode(&device.name[0], current)
		if !ok {
			continue
		}
		now.Best = now.Rate
		for n := uintptr(0); n < 4096; n++ {
			other, ok := mode(&device.name[0], n)
			if !ok {
				break
			}
			if other.Width == now.Width && other.Height == now.Height {
				now.Best = max(now.Best, other.Rate)
			}
		}
		list = append(list, now)
	}
	return list
}

func mode(name *uint16, number uintptr) (Screen, bool) {
	// DEVMODEW has 220 bytes. Only its size and these three are of interest.
	const size, sizeAt, widthAt, heightAt, rateAt = 220, 68, 172, 176, 184
	out := make([]byte, size)
	binary.LittleEndian.PutUint16(out[sizeAt:], size)
	if ok, _, _ := displaySettings.Call(uintptr(unsafe.Pointer(name)), number, uintptr(unsafe.Pointer(&out[0]))); ok == 0 {
		return Screen{}, false
	}
	at := func(i int) int { return int(binary.LittleEndian.Uint32(out[i:])) }
	return Screen{Width: at(widthAt), Height: at(heightAt), Rate: at(rateAt)}, true
}

// Driver is the software for the graphics card.
type Driver struct {
	Version string `json:"version"`
	// Date is in milliseconds, or 0.
	Date int64 `json:"date"`
}

// DriverOf finds the driver of a graphics card by its name.
func DriverOf(card string) Driver {
	for _, number := range cardNumbers {
		key, err := registry.OpenKey(registry.LOCAL_MACHINE, aboutCards+number, registry.QUERY_VALUE)
		if err != nil {
			continue
		}
		name, _, _ := key.GetStringValue("DriverDesc")
		version, _, _ := key.GetStringValue("DriverVersion")
		date, _, _ := key.GetStringValue("DriverDate")
		key.Close()
		if name != card || card == "" {
			continue
		}
		d := Driver{Version: version}
		if at, err := time.ParseInLocation("1-2-2006", strings.TrimSpace(date), time.Local); err == nil {
			d.Date = at.UnixMilli()
		}
		return d
	}
	return Driver{}
}

// Started is when Windows has started, in milliseconds.
func Started(now time.Time) int64 {
	passed, _, _ := tickCount.Call()
	return now.Add(-time.Duration(passed) * time.Millisecond).UnixMilli()
}
