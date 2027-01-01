package apps

import (
	"path/filepath"
	"strings"
	"sync"
	"unsafe"

	"golang.org/x/sys/windows"
)

// About is what the file of a program says about itself.
type About struct {
	Name  string
	Maker string
	// Known is a sentence about programs that belong to Windows or that many people wonder about.
	Known string
}

// Names keeps what was read, because it never changes while a program runs.
type Names struct {
	mu   sync.Mutex
	seen map[string]About
}

// NewNames knows nothing yet.
func NewNames() *Names { return &Names{seen: map[string]About{}} }

// Of returns the name of an app. The path is one of its programs, and may be empty.
func (n *Names) Of(id, path string) About {
	n.mu.Lock()
	defer n.mu.Unlock()
	if known, ok := n.seen[id]; ok {
		return known
	}
	about := describe(id, path)
	n.seen[id] = about
	return about
}

func describe(id, path string) About {
	file := id[strings.LastIndexByte(id, '\\')+1:]
	about := About{Name: plain(id, path)}
	if path != "" {
		about.Maker = detail(path, "CompanyName")
		for _, field := range []string{"FileDescription", "ProductName"} {
			if name := detail(path, field); tells(name) {
				about.Name = strings.Join(strings.Fields(marks.Replace(name)), " ")
				break
			}
		}
	}
	if entry, ok := wellKnown[file]; ok && (path == "" || IsWindows(id) || entry.anywhere) {
		about.Known = entry.what
		if entry.name != "" {
			about.Name = entry.name
		}
	}
	return about
}

// marks are for lawyers.
var marks = strings.NewReplacer("(R)", "", "(TM)", "", "(C)", "", "®", "", "™", "")

// tells is false for names that say less than the one of the file.
func tells(name string) bool {
	return len(name) > 1 && len(name) < 60 && !strings.EqualFold(name, "application") && !strings.ContainsAny(name, "\r\n")
}

// plain makes a name out of the file, or out of the package when there is no file.
func plain(id, path string) string {
	name := id
	if path != "" {
		name = path
	}
	name = filepath.Base(name)
	if before, _, ok := strings.Cut(name, "_"); ok && !strings.Contains(strings.ToLower(name), ".exe") {
		name = before[strings.LastIndexByte(before, '.')+1:]
	}
	if strings.EqualFold(filepath.Ext(name), ".exe") {
		name = name[:len(name)-4]
	}
	if name == strings.ToLower(name) && name != "" {
		name = strings.ToUpper(name[:1]) + name[1:]
	}
	return name
}

// IsWindows tells whether a program is a part of Windows.
func IsWindows(id string) bool {
	return !strings.Contains(id, `\`) || strings.Contains(id, `:\windows\`)
}

// detail reads one field of the version of a file.
func detail(path, field string) string {
	size, err := windows.GetFileVersionInfoSize(path, nil)
	if err != nil || size == 0 {
		return ""
	}
	block := make([]byte, size)
	if windows.GetFileVersionInfo(path, 0, size, unsafe.Pointer(&block[0])) != nil {
		return ""
	}
	var languages *[2]uint16
	var length uint32
	codes := []string{"040904b0", "040904e4", "000004b0"}
	if windows.VerQueryValue(unsafe.Pointer(&block[0]), `\VarFileInfo\Translation`, unsafe.Pointer(&languages), &length) == nil && length >= 4 {
		codes = append([]string{hex(languages[0]) + hex(languages[1])}, codes...)
	}
	for _, code := range codes {
		var text *uint16
		if windows.VerQueryValue(unsafe.Pointer(&block[0]), `\StringFileInfo\`+code+`\`+field, unsafe.Pointer(&text), &length) == nil && length > 0 {
			if value := strings.TrimSpace(windows.UTF16PtrToString(text)); value != "" {
				return value
			}
		}
	}
	return ""
}

func hex(number uint16) string {
	const digits = "0123456789abcdef"
	return string([]byte{digits[number>>12], digits[number>>8&15], digits[number>>4&15], digits[number&15]})
}
