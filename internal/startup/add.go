package startup

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"golang.org/x/sys/windows/registry"
)

// Choice is an app that could start with Windows.
type Choice struct {
	// Key is its program, or for an app from the Store the name that Windows has for it.
	Key   string `json:"key"`
	Name  string `json:"name"`
	Path  string `json:"path"`
	Store bool   `json:"store"`
	// arguments are what its shortcut starts it with.
	arguments string
}

// storeStart is how a command starts an app from the Store. It has no program that one could start.
const storeStart = `explorer.exe shell:AppsFolder\`

// storeID is such as Microsoft.Todos_8wekyb3d8bbwe!App.
var storeID = regexp.MustCompile(`^[\w.\-]+_[a-z0-9]{13}![\w.\-]+$`)

func isStore(id string) bool { return storeID.MatchString(id) }

// noApp are shortcuts that nobody wants to start with Windows.
var noApp = regexp.MustCompile(`(?i)uninstall|\bremove\b|readme|help|manual|documentation|release notes|website|setup|installer|repair`)

func menus() []string {
	const programs = `Microsoft\Windows\Start Menu\Programs`
	return []string{filepath.Join(os.Getenv("APPDATA"), programs), filepath.Join(os.Getenv("ProgramData"), programs)}
}

// Choices are the apps of the start menu that do not start with Windows yet.
func Choices() []Choice {
	var links []string
	for _, folder := range menus() {
		_ = filepath.WalkDir(folder, func(path string, entry fs.DirEntry, err error) error {
			if err == nil && !entry.IsDir() && strings.EqualFold(filepath.Ext(path), ".lnk") && !noApp.MatchString(entry.Name()) {
				links = append(links, path)
			}
			return nil
		})
	}
	taken := map[string]bool{}
	for _, entry := range List() {
		taken[strings.ToLower(entry.Path)] = true
	}
	list := []Choice{}
	add := func(one Choice) {
		if key := strings.ToLower(one.Key); !taken[key] {
			taken[key] = true
			list = append(list, one)
		}
	}
	system := strings.ToLower(os.Getenv("SystemRoot")) + `\`
	readLinks(links, func(path, target, arguments string) {
		name := strings.TrimSuffix(filepath.Base(path), filepath.Ext(path))
		if check(target) == nil && !strings.HasPrefix(strings.ToLower(target), system) {
			add(Choice{Key: target, Name: name, Path: target, arguments: arguments})
		}
	})
	for id, name := range storeApps() {
		add(Choice{Key: id, Name: name, Store: true})
	}
	slices.SortFunc(list, func(a, b Choice) int {
		return cmp.Or(cmp.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name)), cmp.Compare(a.Key, b.Key))
	})
	return list
}

var (
	errNoProgram = errors.New("This is not a program that Windows can start.")
	errThere     = errors.New("It starts with Windows already.")
)

// check makes sure that a path is a program on this computer.
func check(path string) error {
	info, err := os.Stat(path)
	if err != nil || info.IsDir() || !filepath.IsAbs(path) || strings.Contains(path, `"`) || !strings.EqualFold(filepath.Ext(path), ".exe") {
		return errNoProgram
	}
	return nil
}

// Add makes an app start with Windows, for this account only. The key is that of a choice, or the
// path of any program. It returns the new entry, or nothing when one that was only switched off is
// switched on again.
func Add(key, name string) (entry string, err error) {
	one := Choice{Key: key, Name: name, Path: key}
	for _, choice := range Choices() {
		if strings.EqualFold(choice.Key, key) {
			one = choice
		}
	}
	command, path := "", one.Path
	if isStore(one.Key) {
		command, path = storeStart+one.Key, one.Key
	} else {
		if err := check(one.Path); err != nil {
			return "", err
		}
		command = `"` + one.Path + `"`
		if one.arguments != "" {
			command += " " + one.arguments
		}
	}
	for _, other := range List() {
		if strings.EqualFold(other.Path, path) {
			if other.On {
				return "", errThere
			}
			return "", Set(other.ID, true)
		}
	}
	place := places()[0]
	title := free(cmp.Or(strings.TrimSpace(one.Name), strings.TrimSuffix(filepath.Base(one.Path), filepath.Ext(one.Path))), place.commands())
	values, _, err := registry.CreateKey(place.root, place.from, registry.SET_VALUE)
	if err != nil {
		return "", err
	}
	defer values.Close()
	if err := values.SetStringValue(title, command); err != nil {
		return "", err
	}
	// An old mark of an entry with the same name could still say that it is off.
	entry = id(place.key, title)
	return entry, Set(entry, true)
}

// free finds a name that no other entry has, because that one would be lost.
func free(name string, taken map[string]string) string {
	has := func(name string) bool {
		for other := range taken {
			if strings.EqualFold(other, name) {
				return true
			}
		}
		return false
	}
	next := name
	for number := 2; has(next); number++ {
		next = fmt.Sprintf("%s %d", name, number)
	}
	return next
}

// Remove takes an entry out of the list of this account. The program itself stays.
func Remove(entry string) error {
	place := places()[0]
	for name := range place.commands() {
		if id(place.key, name) != entry {
			continue
		}
		key, err := registry.OpenKey(place.root, place.from, registry.SET_VALUE)
		if err != nil {
			return err
		}
		defer key.Close()
		if err := key.DeleteValue(name); err != nil {
			return err
		}
		if marks, err := registry.OpenKey(place.root, place.marks, registry.SET_VALUE); err == nil {
			_ = marks.DeleteValue(name)
			marks.Close()
		}
		return nil
	}
	return errors.New("It is not in the list any more.")
}
