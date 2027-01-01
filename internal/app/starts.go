package app

import (
	"errors"
	"slices"

	"github.com/Salahovich/watchbit/internal/apps"
	"github.com/Salahovich/watchbit/internal/duty"
	"github.com/Salahovich/watchbit/internal/startup"
	"github.com/Salahovich/watchbit/internal/store"
	"github.com/wailsapp/wails/v3/pkg/application"
)

// StartupEntry is a program that starts with Windows, and the app that it is.
type StartupEntry struct {
	startup.Entry
	App   string `json:"app"`
	Title string `json:"title"`
	Maker string `json:"maker"`
	// Added is true when Watchbit has made the entry. Only those can be removed here, because the
	// others belong to their programs.
	Added bool `json:"added"`
}

// StartupChoice is an app that could start with Windows.
type StartupChoice struct {
	startup.Choice
	App string `json:"app"`
}

var errNotOurs = errors.New("Watchbit has not added this, so it can only be switched off.")

// known makes sure that the icon of an app is found, also when it does not run.
func (s *Service) known(path string, fromStore bool) (app string) {
	if app = apps.ID(path); fromStore {
		app, path = "store:"+path, apps.StorePlace+path
	}
	s.watcher.Remember(app, path)
	return app
}

// Startup lists the programs that start with Windows.
func (s *Service) Startup() []StartupEntry {
	list, added := []StartupEntry{}, s.settings().Added
	for _, entry := range startup.List() {
		one := StartupEntry{Entry: entry, App: apps.ID(entry.Path), Title: entry.Name, Added: slices.Contains(added, entry.ID)}
		if entry.Path != "" && !entry.Missing {
			one.App = s.known(entry.Path, entry.Store)
		}
		if entry.Path != "" && !entry.Missing && !entry.Store {
			about := s.watcher.About(one.App)
			one.Title, one.Maker = about.Name, about.Maker
		}
		list = append(list, one)
	}
	return list
}

// StartupChoices lists the apps that do not start with Windows yet.
func (s *Service) StartupChoices() []StartupChoice {
	list := []StartupChoice{}
	for _, choice := range startup.Choices() {
		list = append(list, StartupChoice{choice, s.known(choice.Key, choice.Store)})
	}
	return list
}

// AddStartup makes an app start with Windows.
func (s *Service) AddStartup(key, name string) error {
	entry, err := startup.Add(key, name)
	if err != nil {
		return err
	}
	return s.save(func(settings *store.Settings) {
		if entry != "" && !slices.Contains(settings.Added, entry) {
			settings.Added = append(slices.Clone(settings.Added), entry)
		}
	})
}

// PickStartup lets the person choose any program. It returns false when they did not.
func (s *Service) PickStartup() (bool, error) {
	dialog := application.Get().Dialog.OpenFile().SetTitle(s.say("Start with Windows")).AddFilter(s.say("Programs"), "*.exe").CanChooseFiles(true)
	if window := application.Get().Window.Current(); window != nil {
		dialog.AttachToWindow(window)
	}
	path, err := dialog.PromptForSingleSelection()
	if err != nil || path == "" {
		// Windows says it as an error when somebody closes the dialog.
		return false, nil
	}
	return true, s.AddStartup(path, "")
}

// RemoveStartup takes out an entry that Watchbit has made.
func (s *Service) RemoveStartup(entry string) error {
	if !slices.Contains(s.settings().Added, entry) {
		return errNotOurs
	}
	if err := startup.Remove(entry); err != nil {
		return err
	}
	return s.save(func(settings *store.Settings) {
		settings.Added = slices.DeleteFunc(slices.Clone(settings.Added), func(one string) bool { return one == entry })
	})
}

// SwitchStartup changes whether a program starts with Windows.
func (s *Service) SwitchStartup(entry string, on, admin bool) error {
	if admin {
		return duty.Startup(entry, on)
	}
	return allowed(startup.Set(entry, on))
}
