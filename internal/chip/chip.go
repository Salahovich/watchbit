// Package chip reads how hot the processor is. Windows gives that only to a driver, and Watchbit
// does not bring one of its own. It uses PawnIO, which only runs small modules that its maker has
// signed, so nobody can use it to get at the whole computer. It only answers an administrator.
package chip

import (
	_ "embed"
	"encoding/binary"
	"errors"
	"strconv"
	"strings"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

//go:embed modules/IntelMSR.bin
var intelModule []byte

//go:embed modules/AMDFamily17.bin
var amdModule []byte

// Errors of Open.
var (
	ErrNoDriver = errors.New("The driver PawnIO is not installed.")
	ErrDenied   = errors.New("PawnIO only answers an administrator.")
	ErrUnknown  = errors.New("Watchbit does not know this processor.")
)

type maker int

const (
	nobody maker = iota
	intel
	amd
)

// Chip is the processor, with its module loaded.
type Chip struct {
	handle windows.Handle
	maker  maker
	// limit is the temperature that Intel processors count down from.
	limit uint64
	// shift is what some AMD processors say too much.
	shift float64
}

// Supported tells whether Watchbit can read this processor.
func Supported() bool {
	kind, _ := here()
	return kind != nobody
}

// Installed tells whether the driver is there.
func Installed() bool {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `SYSTEM\CurrentControlSet\Services\PawnIO`, registry.QUERY_VALUE)
	if err != nil {
		return false
	}
	key.Close()
	return true
}

func here() (maker, string) {
	key, err := registry.OpenKey(registry.LOCAL_MACHINE, `HARDWARE\DESCRIPTION\System\CentralProcessor\0`, registry.QUERY_VALUE)
	if err != nil {
		return nobody, ""
	}
	defer key.Close()
	vendor, _, _ := key.GetStringValue("VendorIdentifier")
	about, _, _ := key.GetStringValue("Identifier")
	name, _, _ := key.GetStringValue("ProcessorNameString")
	return makerOf(vendor, about), name
}

// makerOf reads a text such as Intel64 Family 6 Model 151 Stepping 5. Older families have other sensors.
func makerOf(vendor, about string) maker {
	const core, zen = 6, 0x17
	_, rest, _ := strings.Cut(about, "Family ")
	number, _, _ := strings.Cut(rest, " ")
	family, _ := strconv.Atoi(number)
	switch {
	case vendor == "GenuineIntel" && family == core:
		return intel
	case vendor == "AuthenticAMD" && family >= zen:
		return amd
	}
	return nobody
}

// shiftOf is known for these. Their makers wanted the fans to start earlier.
func shiftOf(name string) float64 {
	for _, one := range []struct {
		part  string
		shift float64
	}{{"1600X", -20}, {"1700X", -20}, {"1800X", -20}, {"2700X", -10}, {"Threadripper 19", -27}, {"Threadripper 29", -27}} {
		if strings.Contains(name, one.part) {
			return one.shift
		}
	}
	return 0
}

// Open loads the module for this processor.
func Open() (*Chip, error) {
	kind, name := here()
	module := intelModule
	switch kind {
	case nobody:
		return nil, ErrUnknown
	case amd:
		module = amdModule
	}
	handle, err := windows.CreateFile(windows.StringToUTF16Ptr(`\\?\GLOBALROOT\Device\PawnIO`), windows.GENERIC_READ|windows.GENERIC_WRITE,
		windows.FILE_SHARE_READ|windows.FILE_SHARE_WRITE|windows.FILE_SHARE_DELETE, nil, windows.OPEN_EXISTING, 0, 0)
	if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
		return nil, ErrDenied
	}
	if err != nil {
		return nil, ErrNoDriver
	}
	c := &Chip{handle: handle, maker: kind, shift: shiftOf(name)}
	var got uint32
	if err := windows.DeviceIoControl(handle, loadModule, &module[0], uint32(len(module)), nil, 0, &got, nil); err != nil {
		c.Close()
		return nil, err
	}
	return c, nil
}

// Close lets go of the driver.
func (c *Chip) Close() { windows.CloseHandle(c.handle) }

const (
	device     = 41394 << 16
	loadModule = device | 0x821<<2
	runModule  = device | 0x841<<2
	nameSize   = 32
)

// call runs a function of the module that takes one number and returns one.
func (c *Chip) call(function string, value uint64) (uint64, error) {
	in, out := make([]byte, nameSize+8), make([]byte, 8)
	copy(in[:nameSize-1], function)
	binary.LittleEndian.PutUint64(in[nameSize:], value)
	var got uint32
	err := windows.DeviceIoControl(c.handle, runModule, &in[0], uint32(len(in)), &out[0], uint32(len(out)), &got, nil)
	return binary.LittleEndian.Uint64(out), err
}

// Heat is in degrees Celsius.
func (c *Chip) Heat() (float64, error) {
	const limits, whole, sensor = 0x1a2, 0x1b1, 0x59800
	if c.maker == amd {
		value, err := c.call("ioctl_read_smn", sensor)
		return amdHeat(value) + c.shift, err
	}
	if c.limit == 0 {
		value, err := c.call("ioctl_read_msr", limits)
		if err != nil {
			return 0, err
		}
		c.limit = limitOf(value)
	}
	value, err := c.call("ioctl_read_msr", whole)
	return intelHeat(value, c.limit), err
}

func limitOf(value uint64) uint64 {
	const usual = 100
	if limit := value >> 16 & 0xff; limit != 0 {
		return limit
	}
	return usual
}

// intelHeat: the processor says how far it is below its limit.
func intelHeat(value, limit uint64) float64 { return float64(limit) - float64(value>>16&0x7f) }

// amdHeat is counted in eighths. Some count from 49 degrees below zero.
func amdHeat(value uint64) float64 {
	const low, other = 1 << 19, 3 << 16
	heat := float64(value>>21&0x7ff) / 8
	if value&low != 0 || value&other == other {
		heat -= 49
	}
	return heat
}
