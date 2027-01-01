// Package startup lists what starts with Windows, and switches it on and off the way the Task
// Manager does: the entry stays, and a mark beside it says whether Windows should use it.
package startup

import (
	"cmp"
	"encoding/base64"
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"time"

	"golang.org/x/sys/windows"
	"golang.org/x/sys/windows/registry"
)

// Entry is one program that starts with Windows.
type Entry struct {
	// ID stands for the place and the name, never for a path.
	ID   string `json:"id"`
	Name string `json:"name"`
	Path string `json:"path"`
	On   bool   `json:"on"`
	// Everyone is true when it starts for all accounts. Changing that needs an administrator.
	Everyone bool `json:"everyone"`
	// Missing is true when the program is not there any more.
	Missing bool `json:"missing"`
	// Store is true for an app from the Store. Its path is then the name that Windows has for it.
	Store bool `json:"store"`
}

// place is where Windows looks for programs to start, and where it keeps the marks for them.
type place struct {
	key      string
	root     registry.Key
	from     string
	folder   string
	marks    string
	everyone bool
}

const (
	userKey  = "user"
	run      = `Software\Microsoft\Windows\CurrentVersion\Run`
	run32    = `Software\WOW6432Node\Microsoft\Windows\CurrentVersion\Run`
	approved = `Software\Microsoft\Windows\CurrentVersion\Explorer\StartupApproved\`
	inMenu   = `Microsoft\Windows\Start Menu\Programs\Startup`
)

func places() []place {
	return []place{
		{key: userKey, root: registry.CURRENT_USER, from: run, marks: approved + "Run"},
		{key: "all", root: registry.LOCAL_MACHINE, from: run, marks: approved + "Run", everyone: true},
		{key: "all32", root: registry.LOCAL_MACHINE, from: run32, marks: approved + "Run32", everyone: true},
		{key: "menu", root: registry.CURRENT_USER, folder: filepath.Join(os.Getenv("APPDATA"), inMenu), marks: approved + "StartupFolder"},
		{key: "allmenu", root: registry.LOCAL_MACHINE, folder: filepath.Join(os.Getenv("ProgramData"), inMenu), marks: approved + "StartupFolder", everyone: true},
	}
}

// List returns all entries by name.
func List() []Entry {
	list := []Entry{}
	for _, p := range places() {
		for name, command := range p.commands() {
			path := program(command)
			_, err := os.Stat(path)
			list = append(list, Entry{
				ID: id(p.key, name), Name: strings.TrimSuffix(name, ".lnk"), Path: path, On: p.on(name),
				Everyone: p.everyone, Missing: path != "" && !isStore(path) && errors.Is(err, os.ErrNotExist), Store: isStore(path),
			})
		}
	}
	slices.SortFunc(list, func(a, b Entry) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.ID, b.ID))
	})
	return list
}

func id(place, name string) string {
	return place + "." + base64.RawURLEncoding.EncodeToString([]byte(name))
}

// commands are the entries of a place by name.
func (p place) commands() map[string]string {
	list := map[string]string{}
	if p.folder != "" {
		items, _ := os.ReadDir(p.folder)
		for _, item := range items {
			path := filepath.Join(p.folder, item.Name())
			if item.IsDir() || strings.EqualFold(item.Name(), "desktop.ini") {
				continue
			}
			if strings.EqualFold(filepath.Ext(path), ".lnk") {
				if target, _ := shortcut(path); target != "" {
					path = target
				}
			}
			list[item.Name()] = `"` + path + `"`
		}
		return list
	}
	key, err := registry.OpenKey(p.root, p.from, registry.QUERY_VALUE)
	if err != nil {
		return list
	}
	defer key.Close()
	names, _ := key.ReadValueNames(0)
	for _, name := range names {
		if command, _, err := key.GetStringValue(name); err == nil && name != "" && command != "" {
			list[name] = command
		}
	}
	return list
}

// on reads the mark. An even number is on, and so is an entry without a mark.
func (p place) on(name string) bool {
	key, err := registry.OpenKey(p.root, p.marks, registry.QUERY_VALUE)
	if err != nil {
		return true
	}
	defer key.Close()
	mark, _, err := key.GetBinaryValue(name)
	return err != nil || len(mark) == 0 || mark[0]&1 == 0
}

// ErrAdministrator means that Windows has to ask the person first.
var ErrAdministrator = errors.New("Windows only lets an administrator change this.")

// Set switches an entry on or off.
func Set(entry string, on bool) error {
	kind, code, _ := strings.Cut(entry, ".")
	text, err := base64.RawURLEncoding.DecodeString(code)
	if err != nil {
		return err
	}
	name := string(text)
	for _, p := range places() {
		if p.key != kind {
			continue
		}
		if _, there := p.commands()[name]; !there {
			break
		}
		key, _, err := registry.CreateKey(p.root, p.marks, registry.SET_VALUE)
		if errors.Is(err, windows.ERROR_ACCESS_DENIED) {
			return ErrAdministrator
		}
		if err != nil {
			return err
		}
		defer key.Close()
		return key.SetBinaryValue(name, mark(on, time.Now()))
	}
	return errors.New("It is not in the list any more.")
}

// mark is what the Task Manager writes: whether it is on, and since when it is off.
func mark(on bool, now time.Time) []byte {
	value := make([]byte, 12)
	if on {
		value[0] = 2
		return value
	}
	value[0] = 3
	since := windows.NsecToFiletime(now.UnixNano())
	for i := range 4 {
		value[4+i] = byte(since.LowDateTime >> (8 * i))
		value[8+i] = byte(since.HighDateTime >> (8 * i))
	}
	return value
}

var bare = regexp.MustCompile(`(?i)^(.+?\.(?:exe|com|bat|cmd|vbs|ps1))(?:\s|$)`)

// program takes the path out of a command.
func program(command string) string {
	if app, ok := strings.CutPrefix(command, storeStart); ok && isStore(app) {
		return app
	}
	if full, err := registry.ExpandString(command); err == nil {
		command = full
	}
	// Some programs write their quotes in a way that only a shell would know.
	command = strings.ReplaceAll(strings.TrimSpace(command), `\"`, `"`)
	if rest, quoted := strings.CutPrefix(command, `"`); quoted {
		path, _, _ := strings.Cut(rest, `"`)
		return path
	}
	if match := bare.FindStringSubmatch(command); match != nil {
		return match[1]
	}
	return command
}
