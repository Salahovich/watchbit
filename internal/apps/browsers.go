package apps

import (
	"path"
	"slices"
	"strings"
)

var browsers = strings.Fields(`chrome.exe msedge.exe msedgewebview2.exe firefox.exe brave.exe opera.exe vivaldi.exe
	zen.exe arc.exe librewolf.exe waterfox.exe thorium.exe chromium.exe`)

// IsBrowser tells whether an app shows web pages. Films in it can keep a graphics card busy, too.
func IsBrowser(id string) bool {
	return slices.Contains(browsers, path.Base(strings.ReplaceAll(id, `\`, "/")))
}
