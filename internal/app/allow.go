package app

import (
	"errors"

	"github.com/Salahovich/watchbit/internal/act"
	"github.com/Salahovich/watchbit/internal/duty"
	"github.com/Salahovich/watchbit/internal/startup"
	"github.com/Salahovich/watchbit/internal/store"
)

// Permission is the error for what only an administrator can do. The interface then explains why,
// and asks again with admin set, which lets Windows ask, too.
type Permission struct {
	Administrator bool `json:"administrator"`
}

func (Permission) Error() string { return "This needs the permission of an administrator." }

// allowed turns the errors about rights into that one.
func allowed(err error) error {
	if errors.Is(err, act.ErrDenied) || errors.Is(err, startup.ErrAdministrator) {
		return Permission{true}
	}
	return err
}

var errEnded = errors.New("It has already ended.")

// End ends all of an app at once.
func (s *Service) End(app string, admin bool) error { return s.EndProcess(app, 0, admin) }

// EndProcess ends one process of an app. With 0, it ends all of them.
func (s *Service) EndProcess(app string, process uint32, admin bool) error {
	if !admin {
		return allowed(s.watcher.EndProcess(app, process))
	}
	// Some may have ended the first time.
	targets := s.watcher.Targets(app, process)
	if len(targets) == 0 {
		return errEnded
	}
	defer s.watcher.Changed()
	return duty.End(targets)
}

// CloseWindows does what a click on the X of each window does.
func (s *Service) CloseWindows(app string, admin bool) error {
	if admin {
		return duty.Close(s.watcher.Targets(app, 0))
	}
	return allowed(s.watcher.Ask(app))
}

// Calm switches the efficiency mode of an app, also for the next time that it runs.
func (s *Service) Calm(app string, on, admin bool) error {
	var list []string
	var err error
	if admin {
		targets := s.watcher.Targets(app, 0)
		if err = duty.Calm(targets, on); err == nil {
			list = s.watcher.Calmed(app, on, targets)
		}
	} else {
		list, err = s.watcher.Calm(app, on)
	}
	if err != nil {
		return allowed(err)
	}
	return s.save(func(settings *store.Settings) { settings.Calm = list })
}
