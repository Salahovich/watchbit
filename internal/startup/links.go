package startup

import (
	"runtime"
	"strings"

	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

// withShell gives do an object of the shell of Windows. They only work on the thread that made them.
func withShell(name string, do func(*ole.IDispatch)) {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()
	if err := ole.CoInitializeEx(0, ole.COINIT_APARTMENTTHREADED); err == nil {
		defer ole.CoUninitialize()
	}
	object, err := oleutil.CreateObject(name)
	if err != nil {
		return
	}
	defer object.Release()
	dispatch, err := object.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return
	}
	defer dispatch.Release()
	do(dispatch)
}

func textOf(object *ole.IDispatch, property string) string {
	value, err := oleutil.GetProperty(object, property)
	if err != nil {
		return ""
	}
	defer value.Clear()
	text, _ := value.Value().(string)
	return text
}

// readLinks tells the program behind each shortcut, and what it is started with.
func readLinks(paths []string, do func(path, target, arguments string)) {
	withShell("WScript.Shell", func(shell *ole.IDispatch) {
		for _, path := range paths {
			link, err := oleutil.CallMethod(shell, "CreateShortcut", path)
			if err != nil {
				continue
			}
			do(path, textOf(link.ToIDispatch(), "TargetPath"), textOf(link.ToIDispatch(), "Arguments"))
			link.Clear()
		}
	})
}

func shortcut(path string) (target, arguments string) {
	readLinks([]string{path}, func(_, t, a string) { target, arguments = t, a })
	return target, arguments
}

// partOfWindows is in the name of apps that Windows brings and starts by itself.
const partOfWindows = "_cw5n1h2txyewy!"

// storeApps lists the apps from the Store, by the name that Windows starts them with.
func storeApps() map[string]string {
	list := map[string]string{}
	withShell("Shell.Application", func(shell *ole.IDispatch) {
		folder, err := oleutil.CallMethod(shell, "NameSpace", "shell:AppsFolder")
		if err != nil || folder.ToIDispatch() == nil {
			return
		}
		defer folder.Clear()
		items, err := oleutil.CallMethod(folder.ToIDispatch(), "Items")
		if err != nil {
			return
		}
		defer items.Clear()
		count, err := oleutil.GetProperty(items.ToIDispatch(), "Count")
		if err != nil {
			return
		}
		// This folder does not let anybody go through it in another way.
		for i := range int(count.Val) {
			item, err := oleutil.CallMethod(items.ToIDispatch(), "Item", i)
			if err != nil || item.ToIDispatch() == nil {
				continue
			}
			id := textOf(item.ToIDispatch(), "Path")
			if isStore(id) && !strings.Contains(id, partOfWindows) {
				list[id] = textOf(item.ToIDispatch(), "Name")
			}
			item.Clear()
		}
	})
	return list
}
