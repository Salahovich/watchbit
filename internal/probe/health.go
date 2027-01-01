package probe

import (
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	askFailure = 0x2d1100
	// What one can ask about a disk with askProperty.
	aboutSeeking  = 7
	aboutProtocol = 50
	aboutHeat     = 52
)

// Health is how well a disk is. What it does not tell is 0 or false.
type Health struct {
	Name    string  `json:"name"`
	Letters string  `json:"letters"`
	Spins   bool    `json:"spins"`
	Heat    float64 `json:"heat"`
	// Worn is how much of its life is used, in percent, and only good when Tells is true.
	Worn  float64 `json:"worn"`
	Tells bool    `json:"tells"`
	// Failing is true when the disk itself says so.
	Failing bool `json:"failing"`
}

var devicePower = kernel.NewProc("GetDevicePowerState")

// sleeps is true for a disk that stands still. Any question would start it again.
func sleeps(path string) bool {
	handle, err := windows.CreateFile(windows.StringToUTF16Ptr(path), 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	on := int32(1)
	ok, _, _ := devicePower.Call(uintptr(handle), uintptr(unsafe.Pointer(&on)))
	return ok != 0 && on == 0
}

func property(kind uint32) []byte {
	return binary.LittleEndian.AppendUint64(binary.LittleEndian.AppendUint32(nil, kind), 0)
}

// Healths asks every disk. It works without administrator rights, but not every disk answers.
func Healths() []Health {
	list := []Health{}
	for _, one := range findDisks() {
		list = append(list, health(one))
	}
	return list
}

func health(one known) Health {
	path := physical(one.number)
	h := Health{Name: one.name, Letters: one.letters}
	out := make([]byte, 12)
	h.Spins = ask(path, askProperty, property(aboutSeeking), out) && out[8] != 0
	if h.Spins && sleeps(path) {
		return h
	}
	h.Heat = diskHeat(path)
	out = make([]byte, 4+512)
	if ask(path, askFailure, nil, out) {
		h.Failing = binary.LittleEndian.Uint32(out) != 0
	}
	if log := nvme(path); log != nil {
		readLog(&h, log)
	}
	return h
}

// readLog takes the health page that every NVMe disk has.
func readLog(h *Health, log []byte) {
	const broken = 1<<2 | 1<<3
	warning, spare, enough := log[0], log[3], log[4]
	h.Tells, h.Worn = true, float64(log[5])
	h.Failing = h.Failing || warning&broken != 0 || spare < enough
	if h.Heat == 0 {
		h.Heat = sane(float64(binary.LittleEndian.Uint16(log[1:])) - 273)
	}
}

func diskHeat(path string) float64 {
	const first, sensor = 24, 2
	out := make([]byte, 512)
	if !ask(path, askProperty, property(aboutHeat), out) || binary.LittleEndian.Uint16(out[12:]) == 0 {
		return 0
	}
	return sane(float64(int16(binary.LittleEndian.Uint16(out[first+sensor:]))))
}

func nvme(path string) []byte {
	const isNVMe, logPage, healthLog, specific, size = 3, 2, 2, 40, 512
	in := property(aboutProtocol)[:8]
	for _, value := range []uint32{isNVMe, logPage, healthLog, 0, specific, size, 0, 0, 0, 0} {
		in = binary.LittleEndian.AppendUint32(in, value)
	}
	in = append(in, make([]byte, size)...)
	out := make([]byte, len(in))
	if !ask(path, askProperty, in, out) {
		return nil
	}
	log := out[8+specific:]
	// A disk that says nothing sends only zeros.
	if binary.LittleEndian.Uint16(log[1:]) == 0 {
		return nil
	}
	return log
}

// diskHeats is the hottest of the disks that are awake.
func diskHeats(list []known) float64 {
	heat := 0.0
	for _, one := range list {
		if path := physical(one.number); !sleeps(path) {
			heat = max(heat, diskHeat(path))
		}
	}
	return heat
}

// Volume is a drive with a letter.
type Volume struct {
	Letter string  `json:"letter"`
	Name   string  `json:"name"`
	Free   float64 `json:"free"`
	Size   float64 `json:"size"`
	// System is true for the one with Windows.
	System bool `json:"system"`
}

// systemDrive is the letter of the one with Windows.
func systemDrive() string {
	path, err := windows.GetSystemWindowsDirectory()
	if err != nil || len(path) < 2 {
		return ""
	}
	return path[:2]
}

func systemRoom() (letter string, free uint64) {
	letter = systemDrive()
	_ = windows.GetDiskFreeSpaceEx(windows.StringToUTF16Ptr(letter+`\`), nil, nil, &free)
	return letter, free
}

// Volumes are the drives that stay in the computer.
func Volumes() []Volume {
	list := []Volume{}
	system := systemDrive()
	drives, _ := windows.GetLogicalDrives()
	for i := range 26 {
		letter := string(rune('A'+i)) + ":"
		root := windows.StringToUTF16Ptr(letter + `\`)
		if drives&(1<<i) == 0 || windows.GetDriveType(root) != windows.DRIVE_FIXED {
			continue
		}
		var free, size uint64
		if windows.GetDiskFreeSpaceEx(root, nil, &size, &free) != nil || size == 0 {
			continue
		}
		name := make([]uint16, 64)
		_ = windows.GetVolumeInformation(root, &name[0], uint32(len(name)), nil, nil, nil, nil, 0)
		list = append(list, Volume{letter, windows.UTF16ToString(name), float64(free), float64(size), letter == system})
	}
	return list
}
