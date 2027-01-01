package apps

import (
	"bytes"
	"encoding/base64"
	"image"
	"image/png"
	"runtime"
	"strings"
	"unsafe"

	"golang.org/x/sys/windows"
)

var (
	user             = windows.NewLazySystemDLL("user32.dll")
	gdi              = windows.NewLazySystemDLL("gdi32.dll")
	shell            = windows.NewLazySystemDLL("shell32.dll")
	parseName        = shell.NewProc("SHParseDisplayName")
	freeList         = shell.NewProc("ILFree")
	fileInfo         = shell.NewProc("SHGetFileInfoW")
	extractIcons     = user.NewProc("PrivateExtractIconsW")
	getIconInfo      = user.NewProc("GetIconInfo")
	destroyIcon      = user.NewProc("DestroyIcon")
	getDC            = user.NewProc("GetDC")
	releaseDC        = user.NewProc("ReleaseDC")
	getDIBits        = gdi.NewProc("GetDIBits")
	deleteObject     = gdi.NewProc("DeleteObject")
	enumWindows      = user.NewProc("EnumWindows")
	isWindowVisible  = user.NewProc("IsWindowVisible")
	windowTextLength = user.NewProc("GetWindowTextLengthW")
	getWindow        = user.NewProc("GetWindow")
	windowAttribute  = windows.NewLazySystemDLL("dwmapi.dll").NewProc("DwmGetWindowAttribute")
)

const iconSize = 32

// StorePlace is in front of the name that Windows has for an app from the Store.
const StorePlace = `shell:AppsFolder\`

func find(path string) (icon uintptr) {
	name, err := windows.UTF16PtrFromString(path)
	if err != nil || path == "" {
		return 0
	}
	if strings.HasPrefix(path, StorePlace) {
		return findStore(name)
	}
	var id uintptr
	extractIcons.Call(uintptr(unsafe.Pointer(name)), 0, iconSize, iconSize, uintptr(unsafe.Pointer(&icon)), uintptr(unsafe.Pointer(&id)), 1, 0)
	return icon
}

// findStore asks the shell, because these apps have no file with an icon.
func findStore(name *uint16) uintptr {
	const byList, wantsIcon = 0x8, 0x100
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if windows.CoInitializeEx(0, windows.COINIT_APARTMENTTHREADED) == nil {
		defer windows.CoUninitialize()
	}
	var list uintptr
	if code, _, _ := parseName.Call(uintptr(unsafe.Pointer(name)), 0, uintptr(unsafe.Pointer(&list)), 0, 0); code != 0 || list == 0 {
		return 0
	}
	defer freeList.Call(list)
	var info struct {
		icon       uintptr
		index      int32
		attributes uint32
		name       [260]uint16
		kind       [80]uint16
	}
	if ok, _, _ := fileInfo.Call(list, 0, uintptr(unsafe.Pointer(&info)), unsafe.Sizeof(info), byList|wantsIcon); ok == 0 {
		return 0
	}
	return info.icon
}

// Icon returns the icon of a program for the interface, or nothing.
func Icon(path string) string {
	icon := find(path)
	if icon == 0 {
		return ""
	}
	defer destroyIcon.Call(icon)
	var info struct {
		isIcon, x, y uint32
		mask, colour uintptr
	}
	if ok, _, _ := getIconInfo.Call(icon, uintptr(unsafe.Pointer(&info))); ok == 0 {
		return ""
	}
	defer deleteObject.Call(info.mask)
	if info.colour == 0 {
		return ""
	}
	defer deleteObject.Call(info.colour)

	header := struct {
		size                   uint32
		width, height          int32
		planes, bits           uint16
		compression, imageSize uint32
		x, y                   int32
		used, important        uint32
		_                      [4]uint32
	}{size: 40, width: iconSize, height: -iconSize, planes: 1, bits: 32}
	picture := image.NewNRGBA(image.Rect(0, 0, iconSize, iconSize))
	screen, _, _ := getDC.Call(0)
	defer releaseDC.Call(0, screen)
	read := func(bitmap uintptr, into []byte) bool {
		lines, _, _ := getDIBits.Call(screen, bitmap, 0, iconSize, uintptr(unsafe.Pointer(&into[0])), uintptr(unsafe.Pointer(&header)), 0)
		return lines != 0
	}
	if !read(info.colour, picture.Pix) {
		return ""
	}
	seen := false
	for i := 0; i < len(picture.Pix); i += 4 {
		picture.Pix[i], picture.Pix[i+2] = picture.Pix[i+2], picture.Pix[i]
		seen = seen || picture.Pix[i+3] != 0
	}
	if !seen {
		// Old icons say in a second picture where they are see-through.
		mask := make([]byte, len(picture.Pix))
		read(info.mask, mask)
		for i := 0; i < len(mask); i += 4 {
			if mask[i] == 0 {
				picture.Pix[i+3] = 255
			}
		}
	}
	var text bytes.Buffer
	if png.Encode(&text, picture) != nil {
		return ""
	}
	return "data:image/png;base64," + base64.StdEncoding.EncodeToString(text.Bytes())
}

// found is only used while EnumWindows runs, and that is only called by the collector.
var found map[uint32][]uintptr

var eachWindow = windows.NewCallback(func(window, _ uintptr) uintptr {
	const owner, cloaked = 4, 14
	visible, _, _ := isWindowVisible.Call(window)
	above, _, _ := getWindow.Call(window, owner)
	if visible == 0 || above != 0 {
		return 1
	}
	if length, _, _ := windowTextLength.Call(window); length == 0 {
		return 1
	}
	// Apps from the Store that sleep have a window that nobody can see.
	var hidden uint32
	windowAttribute.Call(window, cloaked, uintptr(unsafe.Pointer(&hidden)), 4)
	if hidden != 0 {
		return 1
	}
	var pid uint32
	if _, err := windows.GetWindowThreadProcessId(windows.HWND(window), &pid); err == nil && pid != 0 {
		found[pid] = append(found[pid], window)
	}
	return 1
})

// Windows returns the windows on the screen by process. It must not run twice at the same time.
func Windows() map[uint32][]uintptr {
	found = map[uint32][]uintptr{}
	enumWindows.Call(eachWindow, 0)
	return found
}
