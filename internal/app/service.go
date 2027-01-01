// Package app connects the watcher to the window. It decides nothing itself.
package app

import (
	"context"
	"errors"
	"fmt"
	"hash/crc32"
	"log"
	"os"
	"os/exec"
	"path/filepath"
	"sync"
	"sync/atomic"
	"syscall"
	"time"

	"github.com/Salahovich/watchbit/internal/probe"
	"github.com/Salahovich/watchbit/internal/startup"
	"github.com/Salahovich/watchbit/internal/store"
	"github.com/Salahovich/watchbit/internal/timeline"
	"github.com/Salahovich/watchbit/internal/update"
	"github.com/Salahovich/watchbit/internal/usage"
	"github.com/Salahovich/watchbit/internal/watch"
	"github.com/wailsapp/wails/v3/pkg/application"
	"github.com/wailsapp/wails/v3/pkg/services/notifications"
)

// Service has the calls that the interface can make. The TypeScript side is
// frontend/src/backend/engine.ts.
type Service struct {
	watcher  *watch.Watcher
	times    *timeline.Store
	store    *store.Store
	notifier *notifications.NotificationService
	traffics usage.History
	updater  *update.Updater
	watching atomic.Bool
	userQuit atomic.Bool
	program  string
	version  string
	machine  probe.Machine
	life     context.Context
	stop     context.CancelFunc
	done     sync.WaitGroup
	// seen wakes those who only work while somebody looks.
	seen [2]chan bool
	// relabel gives the menu beside the clock the words of the language.
	relabel func()
	// session is what Windows calls the counter of pictures.
	session string

	mu     sync.Mutex
	chosen store.Settings
	alerts []Alert
	// quiet are the alerts that the person has closed.
	quiet map[string]bool
	// sensors is what the other Watchbit reads, and frames whether this one may count by itself.
	sensors Sensors
}

// State is everything the window needs at the start, and after something was changed.
type State struct {
	Live     watch.Live     `json:"live"`
	Points   []watch.Point  `json:"points"`
	Machine  probe.Machine  `json:"machine"`
	Settings store.Settings `json:"settings"`
	Alerts   []Alert        `json:"alerts"`
	// Starts is true when Watchbit starts with Windows.
	Starts  bool   `json:"starts"`
	Self    string `json:"self"`
	Version string `json:"version"`
}

// New keeps the settings in one folder and the timeline in another one, which is not worth a backup.
func New(settings, cache, program, version string, notifier *notifications.NotificationService) (*Service, error) {
	kept, err := store.Open(settings)
	if err != nil {
		return nil, err
	}
	times, err := timeline.Open(filepath.Join(cache, "timeline"))
	if err != nil {
		return nil, err
	}
	s := &Service{
		times: times, store: kept, notifier: notifier, program: program, version: version,
		machine: probe.Here(), chosen: kept.Settings(), quiet: map[string]bool{}, relabel: func() {},
		seen: [2]chan bool{make(chan bool, 1), make(chan bool, 1)}, session: fmt.Sprintf("Watchbit %08x", crc32.ChecksumIEEE([]byte(settings))),
		sensors: atFirst(),
	}
	s.life, s.stop = context.WithCancel(context.Background())
	s.watcher = watch.New(times, s.chosen.Calm, func(live watch.Live) { application.Get().Event.Emit("live", live) })
	s.initUpdater(cache)
	return s, nil
}

// ServiceStartup is called by Wails, and only in the Watchbit that stays.
func (s *Service) ServiceStartup(context.Context, application.ServiceOptions) error {
	s.done.Go(func() { s.watcher.Run(s.life) })
	s.done.Go(func() { s.care() })
	s.done.Go(func() { s.follow() })
	s.done.Go(func() { s.play() })
	s.done.Go(func() { s.ping() })
	s.done.Go(func() { s.updater.Run(s.life) })
	return nil
}

// ServiceShutdown is called by Wails when the app quits. The last seconds still get written.
func (s *Service) ServiceShutdown() error {
	s.stop()
	s.done.Wait()
	err := s.times.Close()
	if s.userQuit.Load() && s.settings().AutoUpdate && s.updater.Ready() {
		if installErr := s.updater.Install(false); installErr != nil {
			log.Println("could not install update on quit:", installErr)
		}
	}
	return err
}

// Watched tells whether the window can be seen. Without it, Watchbit looks less often.
func (s *Service) Watched(open bool) {
	s.watching.Store(open)
	s.watcher.Open(open)
	// Only the last word counts.
	for _, one := range s.seen {
		select {
		case <-one:
		default:
		}
		one <- open
	}
}

// StaysOpen tells whether closing the window leaves Watchbit running.
func (s *Service) StaysOpen() bool { return s.settings().StayOpen }

func (s *Service) settings() store.Settings {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.chosen
}

// State is asked for when the window opens.
func (s *Service) State() State {
	live, points := s.watcher.Now()
	s.mu.Lock()
	defer s.mu.Unlock()
	return State{
		Live: live, Points: points, Machine: s.machine, Settings: s.chosen, Alerts: append([]Alert{}, s.alerts...),
		Starts: startup.Own(), Self: s.watcher.Own(), Version: s.version,
	}
}

func (s *Service) changed() { application.Get().Event.Emit("state", s.State()) }

// SaveSettings replaces what the person can choose. The rest of the file belongs to Watchbit.
func (s *Service) SaveSettings(settings store.Settings) error {
	err := s.save(func(kept *store.Settings) {
		settings.Calm, settings.Told, settings.Added = kept.Calm, kept.Told, kept.Added
		*kept = settings
	})
	if err == nil {
		s.relabel()
		s.updater.Wake()
		// A new plan may have other alerts.
		go s.check()
		err = s.times.Forget(s.settings().KeepDays, time.Now())
	}
	return err
}

func (s *Service) save(change func(*store.Settings)) error {
	s.mu.Lock()
	next := s.chosen
	change(&next)
	next = store.Sound(next)
	err := s.store.Save(next)
	if err == nil {
		s.chosen = next
	}
	s.mu.Unlock()
	if err == nil {
		s.changed()
	}
	return err
}

// StartWithWindows adds Watchbit to the programs that Windows starts, or takes it out.
func (s *Service) StartWithWindows(on bool) error {
	if err := startup.SetOwn(s.program, on); err != nil {
		return err
	}
	s.changed()
	return nil
}

// Details and Icon are explained in the watcher.
func (s *Service) Details(app string) watch.Details { return s.watcher.Details(app) }
func (s *Service) Icon(app string) string           { return s.watcher.Icon(app) }

// Show opens the folder of an app, with its program selected.
func (s *Service) Show(app string) error {
	path := s.watcher.Path(app)
	if _, err := os.Stat(path); path == "" || err != nil {
		return errors.New("Its file cannot be found.")
	}
	// Explorer wants the quotes only around the path, which Go would not do.
	command := exec.Command("explorer.exe")
	command.SysProcAttr = &syscall.SysProcAttr{CmdLine: `explorer.exe /select,"` + path + `"`}
	return command.Start()
}

// Timeline returns a part of it. The times are in seconds.
func (s *Service) Timeline(from, to int64, points int) (timeline.View, error) {
	const longest = 366 * 24 * 3600
	if to <= from || to-from > longest || points < 1 || points > 2000 {
		return timeline.View{}, errors.New("The timeline does not go there.")
	}
	return s.times.See(from, to, points)
}

// Moment returns what the apps did in some time.
func (s *Service) Moment(from, to int64) ([]timeline.Usage, error) { return s.times.Moment(from, to) }

// Kept is how much of the timeline there is.
type Kept struct {
	Bytes int64 `json:"bytes"`
	Since int64 `json:"since"`
}

// TimelineSize is for the settings.
func (s *Service) TimelineSize() Kept {
	bytes, since := s.times.Size()
	return Kept{bytes, since}
}

// ForgetTimeline deletes all of it.
func (s *Service) ForgetTimeline() error { return s.times.Forget(0, time.Now()) }

func (s *Service) notify(a Alert) {
	if s.notifier == nil || !s.settings().Notify {
		return
	}
	if err := s.notifier.SendNotification(notifications.NotificationOptions{ID: a.ID, Title: s.say(a.Title), Body: s.say(a.Detail)}); err != nil {
		log.Println("could not show an alert:", err)
	}
}
