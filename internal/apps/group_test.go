package apps

import (
	"testing"

	"github.com/Salahovich/watchbit/internal/probe"
)

func TestID(t *testing.T) {
	for path, want := range map[string]string{
		`C:\Users\a\AppData\Local\Discord\app-1.0.9175\Discord.exe`:                              `c:\users\a\appdata\local\discord\discord.exe`,
		`C:\Program Files\WindowsApps\Microsoft.Notes_10.1.2_x64__8wekyb3d8bbwe\Notes\Notes.exe`: `c:\program files\windowsapps\microsoft.notes_8wekyb3d8bbwe\notes\notes.exe`,
		`C:\Tools\7.exe`: `c:\tools\7.exe`,
		"":               "",
	} {
		if got := ID(path); got != want {
			t.Errorf("%s became %s", path, got)
		}
	}
}

func TestGroup(t *testing.T) {
	const chrome = `C:\Program Files\Google\Chrome\Application\chrome.exe`
	list := []probe.Process{
		{PID: 1, Born: 1, Name: "explorer.exe", Path: `C:\Windows\explorer.exe`},
		{PID: 2, Parent: 1, Born: 2, Name: "chrome.exe", Path: chrome},
		{PID: 3, Parent: 2, Born: 3, Name: "chrome.exe", Path: chrome},
		{PID: 4, Parent: 1, Born: 4, Name: "Notes.exe", Path: `C:\Program Files\Notes\Notes.exe`},
		{PID: 5, Parent: 4, Born: 5, Name: "msedgewebview2.exe", Path: `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\120.0.1\msedgewebview2.exe`},
		{PID: 6, Parent: 5, Born: 6, Name: "msedgewebview2.exe", Path: `C:\Program Files (x86)\Microsoft\EdgeWebView\Application\120.0.1\msedgewebview2.exe`},
		{PID: 7, Parent: 4, Born: 7, Name: "sync.exe", Path: `C:\Program Files\Notes\tools\sync.exe`},
		// Its parent has ended, and something younger has the number now.
		{PID: 8, Parent: 9, Born: 8, Name: "conhost.exe", Path: `C:\Windows\System32\conhost.exe`},
		{PID: 9, Parent: 1, Born: 9, Name: "Notes.exe", Path: `C:\Program Files\Notes\Notes.exe`},
		// A game does not belong to the program that has started it from somewhere else.
		{PID: 10, Parent: 4, Born: 10, Name: "game.exe", Path: `D:\Games\Game\game.exe`},
		{PID: 11, Parent: 11, Born: 11, Name: "Registry"},
	}
	const notes = `c:\program files\notes\notes.exe`
	want := map[uint32]string{
		1: `c:\windows\explorer.exe`, 2: `c:\program files\google\chrome\application\chrome.exe`,
		3: `c:\program files\google\chrome\application\chrome.exe`, 4: notes, 5: notes, 6: notes, 7: notes,
		8: `c:\windows\system32\conhost.exe`, 9: notes, 10: `d:\games\game\game.exe`, 11: "registry",
	}
	got := Group(list)
	for pid, id := range want {
		if got[pid] != id {
			t.Errorf("%d belongs to %q, not %q", pid, got[pid], id)
		}
	}
}
