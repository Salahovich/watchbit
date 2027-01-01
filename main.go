// Watchbit shows what the computer is busy with, now and at any time before. This file opens
// the window and the icon beside the clock; the interface lives in frontend, and the engine in internal.
package main

import (
	"embed"
	"encoding/json"
	"log"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/Salahovich/watchbit/internal/app"
	"github.com/Salahovich/watchbit/internal/duty"
	"github.com/Salahovich/watchbit/internal/elevate"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// id is the name of Watchbit for other programs.
const id = "com.salahovich.watchbit"

//go:embed all:frontend/dist
var assets embed.FS

// The version is only written there.
//
//go:embed frontend/package.json
var details []byte

//go:embed build/tray.png
var icon []byte

func main() {
	if len(os.Args) > 1 && os.Args[1] == elevate.Flag {
		os.Exit(duty.Do(os.Args[2:]))
	}
	cache, err := os.UserCacheDir()
	check(err)
	settings, err := os.UserConfigDir()
	check(err)
	// A second copy for tests has its own folder.
	if folder := os.Getenv("WATCHBIT_DATA_DIR"); folder != "" {
		cache, settings = filepath.Join(folder, "cache"), filepath.Join(folder, "settings")
	}
	program, err := os.Executable()
	check(err)
	var project struct{ Version string }
	check(json.Unmarshal(details, &project))
	notifier := notifications.New()
	service, err := app.New(filepath.Join(settings, "Watchbit"), filepath.Join(cache, "Watchbit"), program, project.Version, notifier)
	check(err)

	desk := &desk{service: service}
	desk.app = application.New(application.Options{
		Name:        "Watchbit",
		Description: "Resource monitor",
		Assets:      application.AssetOptions{Handler: application.AssetFileServerFS(assets)},
		Services:    []application.Service{application.NewService(notifier), application.NewService(service)},
		Windows: application.WindowsOptions{
			AdditionalBrowserArgs: browserArguments(),
			// Copies that share a browser folder but not its arguments cannot open a window.
			WebviewUserDataPath: filepath.Join(cache, "Watchbit", "browser"),
			// The timeline goes on without a window.
			DisableQuitOnLastWindowClosed: true,
		},
		SingleInstance: &application.SingleInstanceOptions{
			// Windows does not take a path as a name.
			UniqueID:               id + strings.NewReplacer(`\`, "_", "/", "_", ":", "_").Replace(os.Getenv("WATCHBIT_DATA_DIR")),
			OnSecondInstanceLaunch: func(application.SecondInstanceData) { desk.show() },
		},
	})
	notifier.OnNotificationResponse(func(notifications.NotificationResult) { desk.show() })
	app.Tray(service, desk.app, icon, desk.show)
	if !slices.Contains(os.Args[1:], "--hidden") {
		desk.show()
	}
	check(desk.app.Run())
}

func check(err error) {
	if err != nil {
		log.Fatal(err)
	}
}
