package probe

import (
	"fmt"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

const (
	askPerformance = 0x70020
	askNumber      = 0x2d1080
	askProperty    = 0x2d1400
	mostDisks      = 16
)

type known struct {
	number        int
	name, letters string
}

// ask opens without any access, which is enough for counters, and does not keep a stick from being removed.
func ask(path string, code uint32, in, out []byte) bool {
	handle, err := windows.CreateFile(windows.StringToUTF16Ptr(path), 0,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return false
	}
	defer windows.CloseHandle(handle)
	var from *byte
	if len(in) > 0 {
		from = &in[0]
	}
	var got uint32
	return windows.DeviceIoControl(handle, code, from, uint32(len(in)), &out[0], uint32(len(out)), &got, nil) == nil
}

func findDisks() []known {
	letters := map[int][]string{}
	drives, _ := windows.GetLogicalDrives()
	for i := range 26 {
		letter := string(rune('A'+i)) + ":"
		// A drive on the network has no disk here, and asking it could take long.
		if drives&(1<<i) == 0 || windows.GetDriveType(windows.StringToUTF16Ptr(letter+`\`)) == windows.DRIVE_REMOTE {
			continue
		}
		out := make([]byte, 12)
		if ask(`\\.\`+letter, askNumber, nil, out) {
			number := int(*(*uint32)(unsafe.Pointer(&out[4])))
			letters[number] = append(letters[number], letter)
		}
	}
	var list []known
	for number := range mostDisks {
		if len(letters[number]) > 0 {
			list = append(list, known{number, model(number), strings.Join(letters[number], " ")})
		}
	}
	return list
}

func model(number int) string {
	out := make([]byte, 1024)
	if ask(physical(number), askProperty, make([]byte, 12), out) {
		at := *(*uint32)(unsafe.Pointer(&out[16]))
		if at > 0 && int(at) < len(out) {
			if name := strings.TrimSpace(windows.ByteSliceToString(out[at:])); name != "" {
				return name
			}
		}
	}
	return fmt.Sprintf("Disk %d", number)
}

func physical(number int) string { return fmt.Sprintf(`\\.\PhysicalDrive%d`, number) }

func readDisks(list []known) []Disk {
	var disks []Disk
	for _, one := range list {
		out := make([]byte, 96)
		if !ask(physical(one.number), askPerformance, nil, out) {
			continue
		}
		at := func(offset int) int64 { return *(*int64)(unsafe.Pointer(&out[offset])) }
		disks = append(disks, Disk{
			Number: one.number, Name: one.name, Letters: one.letters,
			Read: uint64(at(0)), Wrote: uint64(at(8)), Idle: at(32), Asked: at(56),
		})
	}
	return disks
}
