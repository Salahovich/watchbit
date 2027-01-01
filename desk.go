package main

import (
	"sync"

	"github.com/Salahovich/watchbit/internal/app"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/events"
)

// desk is what the person sees of Watchbit: a window, and an icon that stays without it.
type desk struct {
	app     *application.App
	service *app.Service
	mu      sync.Mutex
	window  *application.WebviewWindow
}

// show opens the window. It is made anew each time, because a hidden one would keep the
// memory of a whole browser.
func (d *desk) show() {
	d.mu.Lock()
	defer d.mu.Unlock()
	if d.window != nil {
		d.window.Show()
		d.window.UnMinimise()
		d.window.Focus()
		return
	}
	window := d.app.Window.NewWithOptions(application.WebviewWindowOptions{
		Title:            "Watchbit",
		Width:            1180,
		Height:           780,
		MinWidth:         820,
		MinHeight:        520,
		Frameless:        true,
		BackgroundColour: application.NewRGB(10, 10, 10),
		URL:              "/",
	})
	d.window = window
	d.service.Watched(true)
	window.OnWindowEvent(events.Common.WindowMinimise, func(*application.WindowEvent) { d.service.Watched(false) })
	window.OnWindowEvent(events.Common.WindowUnMinimise, func(*application.WindowEvent) { d.service.Watched(true) })
	window.OnWindowEvent(events.Common.WindowClosing, func(*application.WindowEvent) {
		d.service.Watched(false)
		d.mu.Lock()
		d.window = nil
		d.mu.Unlock()
		if !d.service.StaysOpen() {
			d.app.Quit()
		}
	})
}

func (d *desk) tray() {
	menu := d.app.NewMenu()
	menu.Add("Open Watchbit").OnClick(func(*application.Context) { d.show() })
	menu.AddSeparator()
	menu.Add("Quit").OnClick(func(*application.Context) { d.app.Quit() })
	tray := d.app.SystemTray.New()
	tray.SetIcon(icon)
	tray.SetTooltip("Watchbit")
	tray.SetMenu(menu)
	tray.OnClick(d.show)
}
