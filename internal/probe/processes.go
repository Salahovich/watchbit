package probe

import (
	"errors"
	"strings"
	"time"
	"unsafe"

	"golang.org/x/sys/windows"
)

// tick is the unit of times in Windows.
const tick = 100 * time.Nanosecond

// processes asks Windows for all of them in one call, which is far cheaper than opening each one.
func (p *Probe) processes() ([]Process, error) {
	if p.buffer == nil {
		p.buffer = make([]byte, 1<<20)
	}
	for {
		var needed uint32
		err := windows.NtQuerySystemInformation(windows.SystemProcessInformation,
			unsafe.Pointer(&p.buffer[0]), uint32(len(p.buffer)), &needed)
		if err == nil {
			break
		}
		if !errors.Is(err, windows.STATUS_INFO_LENGTH_MISMATCH) {
			return nil, err
		}
		p.buffer = make([]byte, int(needed)+1<<18)
	}
	list := make([]Process, 0, 512)
	alive := make(map[identity]string, len(p.paths))
	for at := 0; ; {
		info := (*windows.SYSTEM_PROCESS_INFORMATION)(unsafe.Pointer(&p.buffer[at]))
		// The one without a number stands for doing nothing.
		if pid := uint32(info.UniqueProcessID); pid != 0 {
			who := identity{pid, info.CreateTime}
			path, seen := p.paths[who]
			if !seen {
				path = p.pathOf(pid)
			}
			alive[who] = path
			name := info.ImageName.String()
			if path != "" {
				// The name of Windows is cut or only half of it for some.
				name = path[strings.LastIndexByte(path, '\\')+1:]
			}
			// Some versions of Windows write it in two words.
			if name == "Memory Compression" {
				name = "MemCompression"
			}
			list = append(list, Process{
				PID: pid, Parent: uint32(info.InheritedFromUniqueProcessID), Born: info.CreateTime,
				Name: name, Path: path,
				Busy:   p.busy(info),
				Memory: uint64(info.WorkingSetPrivateSize),
				Read:   uint64(info.ReadTransferCount), Wrote: uint64(info.WriteTransferCount),
			})
		}
		if info.NextEntryOffset == 0 {
			break
		}
		at += int(info.NextEntryOffset)
	}
	p.paths = alive
	return list, nil
}

func (p *Probe) busy(info *windows.SYSTEM_PROCESS_INFORMATION) time.Duration {
	if p.clock == 0 || info.CycleTime == 0 {
		return time.Duration(info.UserTime+info.KernelTime) * tick
	}
	return time.Duration(uint64(info.CycleTime)/p.clock) * time.Microsecond
}

// pathOf works for every process, also for those of the system, because it does not open them.
func (p *Probe) pathOf(pid uint32) string {
	const processIDInformation = 88
	var text [1024]uint16
	ask := struct {
		pid  uintptr
		name windows.NTUnicodeString
	}{pid: uintptr(pid), name: windows.NTUnicodeString{MaximumLength: uint16(len(text) * 2), Buffer: &text[0]}}
	if windows.NtQuerySystemInformation(processIDInformation, unsafe.Pointer(&ask), uint32(unsafe.Sizeof(ask)), nil) != nil {
		return ""
	}
	path := ask.name.String()
	if !strings.Contains(path, `\`) {
		return ""
	}
	return withLetter(p.devices, path)
}

// device is a drive with a letter, and the name that Windows itself uses for it.
type device struct{ letter, name string }

func devices() []device {
	var list []device
	drives, _ := windows.GetLogicalDrives()
	for i := range 26 {
		if drives&(1<<i) == 0 {
			continue
		}
		letter := string(rune('A'+i)) + ":"
		var text [512]uint16
		if n, err := windows.QueryDosDevice(windows.StringToUTF16Ptr(letter), &text[0], uint32(len(text))); err == nil && n > 0 {
			list = append(list, device{letter, windows.UTF16ToString(text[:])})
		}
	}
	return list
}

// WithLetter turns \Device\HarddiskVolume3\a.exe into C:\a.exe.
func WithLetter(path string) string { return withLetter(devices(), path) }

func withLetter(list []device, path string) string {
	for _, one := range list {
		if len(path) > len(one.name) && path[len(one.name)] == '\\' && strings.EqualFold(path[:len(one.name)], one.name) {
			return one.letter + path[len(one.name):]
		}
	}
	if rest, ok := strings.CutPrefix(path, `\SystemRoot\`); ok {
		if folder, err := windows.GetSystemWindowsDirectory(); err == nil {
			return folder + `\` + rest
		}
	}
	return path
}
