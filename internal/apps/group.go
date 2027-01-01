// Package apps turns processes into apps that a person knows. One app often has dozens of processes.
package apps

import (
	"regexp"
	"slices"
	"strings"

	"github.com/Salahovich/watchbit/internal/probe"
)

// helpers do their work for the program that has started them. By themselves they say nothing.
var helpers = []string{
	"msedgewebview2.exe", "conhost.exe", "openconsole.exe", "crashpad_handler.exe", "crashpad-handler.exe",
	"cefsharp.browsersubprocess.exe", "qtwebengineprocess.exe", "werfault.exe",
}

var (
	version = regexp.MustCompile(`^(app-|v)?\d+(\.\d+)+([-_].*)?$`)
	// Such as Microsoft.WindowsCalculator_11.2_x64__8wekyb3d8bbwe.
	pack = regexp.MustCompile(`^([^_]+)_[\d.]+_[^_]*_[^_]*_([a-z0-9]{13})$`)
)

// ID is the same for an app after an update, so its history goes on.
func ID(path string) string {
	parts := strings.Split(strings.ToLower(path), `\`)
	kept := parts[:0]
	for i, part := range parts {
		if i > 0 && i < len(parts)-1 && version.MatchString(part) {
			continue
		}
		kept = append(kept, pack.ReplaceAllString(part, "${1}_$2"))
	}
	return strings.Join(kept, `\`)
}

// home is the folder of a program, or nothing when many programs share it.
func home(id string) string {
	at := strings.LastIndexByte(id, '\\')
	if at < 0 {
		return ""
	}
	folder := id[:at]
	if strings.Contains(folder, `\windows\`) || strings.HasSuffix(folder, `\windows`) {
		return ""
	}
	// C:\Program Files and C:\Users\name\AppData\Local are no programs, and neither is a folder with tools.
	parts := strings.Split(folder, `\`)
	if len(parts) < 3 || slices.Contains([]string{"bin", "scripts", "local", "roaming", "programs", "downloads", "desktop", "temp"}, parts[len(parts)-1]) {
		return ""
	}
	return folder
}

// Group finds the app of each process.
func Group(list []probe.Process) map[uint32]string {
	byPID := make(map[uint32]*probe.Process, len(list))
	for i := range list {
		byPID[list[i].PID] = &list[i]
	}
	owners := make(map[uint32]string, len(list))
	var owner func(p *probe.Process, depth int) string
	owner = func(p *probe.Process, depth int) string {
		if known, ok := owners[p.PID]; ok {
			return known
		}
		id := ID(p.Path)
		if id == "" {
			id = strings.ToLower(p.Name)
		}
		// A parent that is younger only has the number of the real one, which is gone.
		parent := byPID[p.Parent]
		if parent != nil && parent != p && parent.Born <= p.Born && depth < 32 {
			above := owner(parent, depth+1)
			if slices.Contains(helpers, strings.ToLower(p.Name)) {
				id = above
			} else if folder := home(above); folder != "" && strings.HasPrefix(id, folder+`\`) {
				id = above
			}
		}
		owners[p.PID] = id
		return id
	}
	for i := range list {
		owner(&list[i], 0)
	}
	return owners
}

// FromUsage finds the app for the name that Windows has written down for the network.
func FromUsage(name string) string {
	if name == "" {
		return "system"
	}
	if strings.Contains(name, `\`) {
		return ID(name)
	}
	return pack.ReplaceAllString(strings.ToLower(name), "${1}_$2")
}
