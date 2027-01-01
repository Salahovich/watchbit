package probe

import (
	"encoding/binary"
	"unsafe"

	"golang.org/x/sys/windows"
)

// Battery is that of a laptop. Health is how much of its first capacity is left, in percent, or 0
// when it does not tell.
type Battery struct {
	There    bool    `json:"there"`
	Level    float64 `json:"level"`
	Charging bool    `json:"charging"`
	Health   float64 `json:"health"`
	Cycles   int     `json:"cycles"`
}

var powerStatus = kernel.NewProc("GetSystemPowerStatus")

// PowerNow reads the battery, if there is one.
func PowerNow() Battery {
	const none, unknown, charging = 128, 255, 8
	status := struct {
		plugged, flag, level, saving uint8
		left, full                   uint32
	}{}
	if ok, _, _ := powerStatus.Call(uintptr(unsafe.Pointer(&status))); ok == 0 || status.flag == unknown || status.flag&none != 0 || status.level == unknown {
		return Battery{}
	}
	b := Battery{There: true, Level: float64(status.level), Charging: status.flag&charging != 0}
	b.Health, b.Cycles = capacity()
	return b
}

func capacity() (health float64, cycles int) {
	class := windows.GUID{Data1: 0x72631e54, Data2: 0x78a4, Data3: 0x11d0, Data4: [8]byte{0xbc, 0xf7, 0x00, 0xaa, 0x00, 0xb7, 0xb3, 0x2a}}
	paths, err := windows.CM_Get_Device_Interface_List("", &class, windows.CM_GET_DEVICE_INTERFACE_LIST_PRESENT)
	if err != nil {
		return 0, 0
	}
	for _, path := range paths {
		if health, cycles = battery(path); health > 0 {
			return health, cycles
		}
	}
	return 0, 0
}

func battery(path string) (health float64, cycles int) {
	const askTag, askInformation = 0x294040, 0x294044
	handle, err := windows.CreateFile(windows.StringToUTF16Ptr(path), windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE, nil, windows.OPEN_EXISTING, 0, 0)
	if err != nil {
		return 0, 0
	}
	defer windows.CloseHandle(handle)
	wait, tag, got := make([]byte, 4), make([]byte, 4), uint32(0)
	if windows.DeviceIoControl(handle, askTag, &wait[0], 4, &tag[0], 4, &got, nil) != nil {
		return 0, 0
	}
	// The tag, the kind of question, which is 0, and a time that it does not need.
	in, out := make([]byte, 12), make([]byte, 36)
	copy(in, tag)
	if windows.DeviceIoControl(handle, askInformation, &in[0], 12, &out[0], 36, &got, nil) != nil {
		return 0, 0
	}
	design, full := binary.LittleEndian.Uint32(out[12:]), binary.LittleEndian.Uint32(out[16:])
	if design == 0 || full == 0 {
		return 0, 0
	}
	return min(100, 100*float64(full)/float64(design)), int(binary.LittleEndian.Uint32(out[32:]))
}
