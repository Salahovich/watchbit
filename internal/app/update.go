package app

import (
	"fmt"
	"log"
	"path/filepath"

	"github.com/Salahovich/watchbit/internal/update"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

func (s *Service) initUpdater(cache string) {
	s.updater = update.New(update.Config{
		Current:    s.version,
		Program:    s.program,
		Dir:        filepath.Join(cache, "update"),
		AutoUpdate: func() bool { return s.settings().AutoUpdate },
		OnChange: func(status update.Status) {
			if app := application.Get(); app != nil {
				app.Event.Emit("update", status)
			}
		},
		OnReady: func(version string) {
			if s.watching.Load() || s.notifier == nil {
				return
			}
			err := s.notifier.SendNotification(notifications.NotificationOptions{
				ID:    "update-" + version,
				Title: s.say(fmt.Sprintf("Watchbit %s is ready.", version)),
				Body:  s.say("Installed when you quit."),
			})
			if err != nil {
				log.Println("could not show update notification:", err)
			}
		},
	})
}

// Update returns the current update status.
func (s *Service) Update() update.Status { return s.updater.Status() }

// CheckUpdate checks the signed feed and downloads a newer installer if available.
func (s *Service) CheckUpdate() { go s.updater.Check(s.life, true) }

// RestartToUpdate re-verifies the downloaded installer, runs it silently with relaunch, and quits.
func (s *Service) RestartToUpdate() error {
	if err := s.updater.Install(true); err != nil {
		return err
	}
	s.userQuit.Store(false)
	if app := application.Get(); app != nil {
		app.Quit()
	}
	return nil
}

// MarkUserQuit records that the person asked to quit, so OS shutdown does not install an update.
func (s *Service) MarkUserQuit() { s.userQuit.Store(true) }
