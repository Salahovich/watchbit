package app

import (
	"github.com/Salahovich/watchbit/internal/lang"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// say translates a text into the language of the person.
func (s *Service) say(text string) string { return lang.Say(s.settings().Language, text) }

// Tray puts Watchbit beside the clock of Windows.
func Tray(s *Service, watchbit *application.App, icon []byte, show func()) {
	menu := watchbit.NewMenu()
	open := menu.Add(s.say("Open Watchbit")).OnClick(func(*application.Context) { show() })
	menu.AddSeparator()
	quit := menu.Add(s.say("Quit")).OnClick(func(*application.Context) {
		s.MarkUserQuit()
		watchbit.Quit()
	})

	tray := watchbit.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("Watchbit")
	tray.SetMenu(menu)
	tray.OnClick(show)

	s.relabel = func() {
		open.SetLabel(s.say("Open Watchbit"))
		quit.SetLabel(s.say("Quit"))
	}
}
